use std::{
    env,
    io::ErrorKind,
    path::PathBuf,
    process::{Child, Command, Stdio},
    sync::{RwLock, atomic::AtomicBool},
    time::Duration,
};

use reqwest::StatusCode;
use serde::{Deserialize, Serialize};

#[derive(Clone, Debug, Serialize, Deserialize)]
#[serde(tag = "state", rename_all = "snake_case")]
pub enum CoreStatus {
    Checking,
    Starting,
    Waiting,
    Ready,
    Error { message: String },
}

pub struct CoreStartupState {
    pub(crate) status: RwLock<CoreStatus>,
    pub(crate) in_progress: AtomicBool,
}

impl Default for CoreStartupState {
    fn default() -> Self {
        Self {
            status: RwLock::new(CoreStatus::Checking),
            in_progress: AtomicBool::new(false),
        }
    }
}

pub fn core_port() -> String {
    env::var("NAGARE_PORT").unwrap_or_else(|_| "9832".to_string())
}

pub async fn is_core_running() -> bool {
    let port = core_port();
    let Ok(client) = reqwest::Client::builder()
        .timeout(Duration::from_millis(800))
        .build()
    else {
        return false;
    };

    let health_url = format!("http://127.0.0.1:{}/health", port);
    match client.get(&health_url).send().await {
        Ok(response) if response.status().is_success() => true,
        Ok(response) if response.status() == StatusCode::NOT_FOUND => {
            let fallback_url = format!("http://127.0.0.1:{}/api/v1/settings/general", port);
            matches!(client.get(&fallback_url).send().await, Ok(r) if r.status().is_success())
        }
        _ => false,
    }
}

fn spawn_core_binary(program: &std::ffi::OsStr) -> std::io::Result<Child> {
    Command::new(program)
        .stdin(Stdio::null())
        .stdout(Stdio::null())
        .stderr(Stdio::null())
        .spawn()
}

pub fn start_core() -> std::io::Result<Child> {
    match spawn_core_binary("nagare-core".as_ref()) {
        Ok(child) => Ok(child),
        Err(err) if err.kind() == ErrorKind::NotFound => {
            if let Some(home) = dirs::home_dir() {
                let local_bin: PathBuf = home.join(".local/bin/nagare-core");
                if local_bin.exists() {
                    return spawn_core_binary(local_bin.as_os_str());
                }
            }
            Err(err)
        }
        Err(err) => Err(err),
    }
}
