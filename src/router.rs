//! HTTP router: registers every route and wires repositories, services and controllers.

use axum::{Router, routing::get};

use crate::controllers::health;

pub fn create_router() -> Router {
    Router::new().route("/health", get(health::get_health))
}
