use serde::{Serialize, Deserialize};


#[derive(Serialize, Deserialize)]
pub struct Message {
    pub description: String,
    pub country: String,
    pub weather: String,
}