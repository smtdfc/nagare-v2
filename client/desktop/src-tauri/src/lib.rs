use std::{io::ErrorKind, sync::atomic::Ordering, time::Duration};

use tauri::{AppHandle, Emitter, Manager, WebviewUrl, WebviewWindowBuilder, WindowEvent};

use crate::{
    proc::{CoreStartupState, CoreStatus},
    profile::{manager::ProfileManager, profile::Profile},
};

fn set_core_status(app: &AppHandle, status: CoreStatus) {
    if let Ok(mut guard) = app.state::<CoreStartupState>().status.write() {
        *guard = status.clone();
    }
    let _ = app.emit_to("splashscreen", "core-status", &status);
}

fn ensure_splashscreen(app: &AppHandle) {
    if let Some(window) = app.get_webview_window("splashscreen") {
        let _ = window.show();
        let _ = window.set_focus();
        return;
    }

    if let Ok(window) = WebviewWindowBuilder::new(
        app,
        "splashscreen",
        WebviewUrl::App("splashscreen.html".into()),
    )
    .title("Nagare")
    .inner_size(360.0, 210.0)
    .resizable(false)
    .decorations(false)
    .center()
    .build()
    {
        let app_handle = app.clone();
        window.on_window_event(move |event| {
            if let WindowEvent::Destroyed = event {
                let main_visible = app_handle
                    .get_webview_window("main")
                    .and_then(|w| w.is_visible().ok())
                    .unwrap_or(false);
                if !main_visible {
                    app_handle.exit(0);
                }
            }
        });
    }
}

fn show_main_and_close_splash(app: &AppHandle) {
    if let Some(main) = app.get_webview_window("main") {
        let _ = main.show();
        let _ = main.set_focus();
    }
    if let Some(splash) = app.get_webview_window("splashscreen") {
        let _ = splash.close();
    }
}

async fn run_core_startup(app: AppHandle) {
    let state = app.state::<CoreStartupState>();
    if state
        .in_progress
        .compare_exchange(false, true, Ordering::SeqCst, Ordering::SeqCst)
        .is_err()
    {
        return;
    }

    set_core_status(&app, CoreStatus::Checking);
    if proc::is_core_running().await {
        set_core_status(&app, CoreStatus::Ready);
        show_main_and_close_splash(&app);
        state.in_progress.store(false, Ordering::SeqCst);
        return;
    }

    ensure_splashscreen(&app);
    set_core_status(&app, CoreStatus::Starting);

    let mut child = match proc::start_core() {
        Ok(child) => child,
        Err(err) => {
            let message = if err.kind() == ErrorKind::NotFound {
                "Could not find 'nagare-core' binary in PATH or ~/.local/bin.".to_string()
            } else {
                format!("Failed to start Nagare Core: {err}")
            };
            set_core_status(&app, CoreStatus::Error { message });
            state.in_progress.store(false, Ordering::SeqCst);
            return;
        }
    };

    set_core_status(&app, CoreStatus::Waiting);

    const MAX_ATTEMPTS: usize = 60;
    for _ in 0..MAX_ATTEMPTS {
        tokio::time::sleep(Duration::from_millis(250)).await;

        if proc::is_core_running().await {
            set_core_status(&app, CoreStatus::Ready);
            show_main_and_close_splash(&app);
            state.in_progress.store(false, Ordering::SeqCst);
            return;
        }

        if let Ok(Some(exit_status)) = child.try_wait() {
            set_core_status(
                &app,
                CoreStatus::Error {
                    message: format!("Nagare Core exited unexpectedly ({exit_status})."),
                },
            );
            state.in_progress.store(false, Ordering::SeqCst);
            return;
        }
    }

    set_core_status(
        &app,
        CoreStatus::Error {
            message: format!(
                "Timed out waiting for Nagare Core on port {}.",
                proc::core_port()
            ),
        },
    );
    state.in_progress.store(false, Ordering::SeqCst);
}

#[tauri::command]
fn get_core_status(state: tauri::State<CoreStartupState>) -> CoreStatus {
    state
        .status
        .read()
        .map(|s| s.clone())
        .unwrap_or(CoreStatus::Checking)
}

#[tauri::command]
fn retry_start_core(app: AppHandle) {
    tauri::async_runtime::spawn(run_core_startup(app));
}

#[tauri::command]
fn quit_app(app: AppHandle) {
    app.exit(0);
}

#[tauri::command]
fn get_profiles() -> Result<Vec<Profile>, String> {
    let list = ProfileManager::list().map_err(|e| e.to_string())?;
    Ok(list)
}

#[tauri::command]
fn kv_set(name: &str, value: &str) -> Result<(), String> {
    kv::KvStorage::set(name, &value).map_err(|e| e.to_string())?;
    Ok(())
}

#[tauri::command]
fn kv_get(name: &str) -> Result<Option<String>, String> {
    let value: Option<String> = kv::KvStorage::get(name).map_err(|e| e.to_string())?;
    Ok(value)
}

#[cfg_attr(mobile, tauri::mobile_entry_point)]
pub fn run() {
    tauri::Builder::default()
        .manage(CoreStartupState::default())
        .setup(|app| {
            let handle = app.handle().clone();
            tauri::async_runtime::spawn(run_core_startup(handle));
            Ok(())
        })
        .plugin(tauri_plugin_opener::init())
        .invoke_handler(tauri::generate_handler![
            get_profiles,
            kv_set,
            kv_get,
            get_core_status,
            retry_start_core,
            quit_app
        ])
        .run(tauri::generate_context!())
        .expect("error while running application");
}

pub mod kv;
pub mod proc;
pub mod profile;
pub mod utils;
