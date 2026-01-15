mod models;

mod handlers;

use actix_web::{web, App, HttpServer};#[actix_web::main]
async fn main() -> std::io::Result<()> {
    HttpServer::new(|| {
        App::new()
            .service(
                web::scope("/api")
                    .route("/message", web::post().to(handlers::send_message))
            )
    })
    .bind("0.0.0.0:8080")?
    .run()
    .await
}