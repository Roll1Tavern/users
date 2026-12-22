use users::{config::Config, router::create_router};

#[tokio::main]
async fn main() {
    let filter = tracing_subscriber::EnvFilter::try_from_default_env()
        .unwrap_or_else(|_| tracing_subscriber::EnvFilter::new("info"));
    tracing_subscriber::fmt().with_env_filter(filter).init();

    let config = Config::from_env().expect("invalid configuration");

    let listener = tokio::net::TcpListener::bind(config.address())
        .await
        .expect("failed to bind address");

    tracing::info!(address = %config.address(), "users listening");

    axum::serve(listener, create_router())
        .await
        .expect("server error");
}
