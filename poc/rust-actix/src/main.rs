use actix_web::{get, post, web, App, HttpResponse, HttpServer, Responder};
use serde::{Deserialize, Serialize};
use serde_json::json;
use sqlx::{postgres::PgPoolOptions, FromRow, PgPool};

#[derive(Deserialize)]
struct RowIn {
    name: String,
    value: i32,
}

#[derive(Serialize, FromRow)]
struct RowOut {
    id: i64,
    name: String,
    value: i32,
}

#[post("/rows")]
async fn create_row(pool: web::Data<PgPool>, body: web::Json<RowIn>) -> impl Responder {
    let result = sqlx::query_as::<_, RowOut>(
        "INSERT INTO poc_rows (name, value) VALUES ($1, $2) RETURNING id, name, value",
    )
    .bind(&body.name)
    .bind(body.value)
    .fetch_one(pool.get_ref())
    .await;

    match result {
        Ok(row) => HttpResponse::Created().json(row),
        Err(_) => HttpResponse::InternalServerError().json(json!({ "error": "database" })),
    }
}

#[get("/rows/{id}")]
async fn get_row(pool: web::Data<PgPool>, path: web::Path<i64>) -> impl Responder {
    let result = sqlx::query_as::<_, RowOut>("SELECT id, name, value FROM poc_rows WHERE id = $1")
        .bind(path.into_inner())
        .fetch_optional(pool.get_ref())
        .await;

    match result {
        Ok(Some(row)) => HttpResponse::Ok().json(row),
        Ok(None) => HttpResponse::NotFound().json(json!({ "error": "not found" })),
        Err(_) => HttpResponse::InternalServerError().json(json!({ "error": "database" })),
    }
}

#[actix_web::main]
async fn main() -> std::io::Result<()> {
    let dsn = std::env::var("DATABASE_URL")
        .unwrap_or_else(|_| "postgresql://postgres@127.0.0.1:5433/poc".to_string());

    let pool = PgPoolOptions::new()
        .min_connections(2)
        .max_connections(10)
        .connect(&dsn)
        .await
        .expect("failed to connect to PostgreSQL");

    let data = web::Data::new(pool);

    HttpServer::new(move || {
        App::new()
            .app_data(data.clone())
            .service(create_row)
            .service(get_row)
    })
    .bind(("127.0.0.1", 8003))?
    .run()
    .await
}
