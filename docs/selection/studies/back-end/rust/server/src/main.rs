use aide::{
    axum::{ApiRouter, routing::get_with},
    openapi::{Info, OpenApi},
    swagger::Swagger,
};
use axum::{Extension, Json, Router, routing::get};
use schemars::JsonSchema;
use serde::Serialize;
use std::time::Duration;
use tokio::signal::unix::{SignalKind, signal};

/// Health of the server.
#[derive(Serialize, JsonSchema)]
struct Ping {
    /// Always "ok" while the server is running.
    status: &'static str,
}

async fn ping() -> Json<Ping> {
    Json(Ping { status: "ok" })
}

async fn serve_spec(Extension(api): Extension<OpenApi>) -> Json<OpenApi> {
    Json(api)
}

fn app() -> Router {
    let mut api = OpenApi {
        info: Info {
            title: "AREA spike".to_string(),
            version: "0.1.0".to_string(),
            ..Info::default()
        },
        ..OpenApi::default()
    };

    let router: ApiRouter = ApiRouter::new()
        // documented: appears in the spec
        .api_route(
            "/ping",
            get_with(ping, |op| op.id("ping").summary("Check the server is up")),
        )
        // not documented: the spec and the UI themselves
        .route("/openapi.json", get(serve_spec))
        .route("/docs", Swagger::new("/openapi.json").axum_route());

    router.finish_api(&mut api).layer(Extension(api))
}

/// Stands in for a hook: work that runs with no client open.
async fn background_task(period: Duration) {
    let mut ticker = tokio::time::interval(period);
    loop {
        ticker.tick().await;
        println!("background: tick");
    }
}

async fn shutdown_signal() {
    let mut terminate = signal(SignalKind::terminate()).expect("cannot listen to SIGTERM");
    tokio::select! {
        _ = tokio::signal::ctrl_c() => {}
        _ = terminate.recv() => {}
    }
    println!("shutting down");
}

#[tokio::main]
async fn main() {
    let port: u16 = match std::env::var("PORT") {
        Ok(value) => value
            .parse()
            .expect("PORT must be a number from 0 to 65535"),
        Err(_) => 8080,
    };

    let listener = tokio::net::TcpListener::bind(("0.0.0.0", port))
        .await
        .expect("cannot bind port");

    let background_task_handle = tokio::spawn(background_task(Duration::from_secs(5)));

    println!("listening on {port}");
    axum::serve(listener, app())
        .with_graceful_shutdown(shutdown_signal())
        .await
        .expect("server error");

    background_task_handle.abort();
    println!("server stopped");
}

#[cfg(test)]
mod tests {
    use super::*;
    use axum::{
        body::{Body, to_bytes},
        http::{Request, StatusCode},
    };
    use tower::ServiceExt;

    #[tokio::test]
    async fn ping_returns_ok() {
        let request = Request::get("/ping").body(Body::empty()).unwrap();
        let response = app().oneshot(request).await.unwrap();
        assert_eq!(response.status(), StatusCode::OK);

        let body = to_bytes(response.into_body(), usize::MAX).await.unwrap();
        assert_eq!(&body[..], br#"{"status":"ok"}"#);
    }

    #[tokio::test]
    async fn openapi_json_returns_spec() {
        let request = Request::get("/openapi.json").body(Body::empty()).unwrap();
        let response = app().oneshot(request).await.unwrap();
        assert_eq!(response.status(), StatusCode::OK);

        let body = response.into_body();
        let spec: OpenApi =
            serde_json::from_slice(&to_bytes(body, usize::MAX).await.unwrap()).unwrap();
        assert!(spec.paths.unwrap().paths.contains_key("/ping"));
    }
}
