use actix_web::{web, HttpResponse};
use reqwest::Client;

use crate::models::Message;

pub async fn send_message(message: web::Json<Message>) -> HttpResponse {
    println!("Handler 'send_message' ha recibido una solicitud:");
    let client = Client::new();
    let result = client
        .post("http://api-grpc-go:3000/message")
        .json(&*message) 
        .send()
        .await;

        match result {
            Ok(response) => {
                let status = response.status();
                let body = response.text().await.unwrap_or_else(|_| "No se pudo leer el cuerpo".to_string());
    
                if status.is_success() {
                    HttpResponse::Ok().body("SUCCESS")
                } else {
                    HttpResponse::build(status).body(format!("Error del servidor remoto: {}", body))
                }
            }
            Err(e) => HttpResponse::BadGateway().body(format!("Error al enviar solicitud: {}", e)),
        }
}
