//! GET /health

use axum::Json;

use crate::services::health::{self, HealthStatus};

pub async fn get_health() -> Json<HealthStatus> {
    Json(health::check())
}
