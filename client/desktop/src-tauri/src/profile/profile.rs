use serde::{Deserialize, Serialize};
use uuid::Uuid;

#[derive(Serialize, Deserialize, Debug, Default, Clone)]
pub struct Profile {
    pub id: Uuid,
    pub base_url: String,
    pub token: String,
}
