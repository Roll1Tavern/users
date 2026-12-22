//! Service health check.

use serde::Serialize;

#[derive(Debug, Serialize)]
pub struct HealthStatus {
    pub status: &'static str,
}

pub fn check() -> HealthStatus {
    HealthStatus { status: "ok" }
}
