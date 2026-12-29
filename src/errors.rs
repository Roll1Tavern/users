//! Errors returned by the API, rendered as RFC 9457 Problem Details.
//!
//! Each layer has its own error and converts into the one above with `?`:
//! `RepositoryError` → `ServiceError` → `ApiError`. Internal causes are logged, never sent to the client.

use axum::{
    Json,
    http::{StatusCode, header},
    response::{IntoResponse, Response},
};
use serde::Serialize;

use crate::{repositories::error::RepositoryError, services::error::ServiceError};

#[derive(Debug, thiserror::Error)]
pub enum ApiError {
    #[error("{0}")]
    BadRequest(String),
    #[error("{0}")]
    NotFound(String),
    #[error("{0}")]
    Internal(String),
}

#[derive(Serialize)]
struct ProblemDetails {
    #[serde(rename = "type")]
    kind: &'static str,
    title: &'static str,
    status: u16,
    detail: String,
}

impl ApiError {
    fn status(&self) -> StatusCode {
        match self {
            Self::BadRequest(_) => StatusCode::BAD_REQUEST,
            Self::NotFound(_) => StatusCode::NOT_FOUND,
            Self::Internal(_) => StatusCode::INTERNAL_SERVER_ERROR,
        }
    }

    fn detail(&self) -> String {
        match self {
            Self::Internal(_) => "An unexpected error occurred".to_owned(),
            other => other.to_string(),
        }
    }
}

impl IntoResponse for ApiError {
    fn into_response(self) -> Response {
        let status = self.status();
        let problem = ProblemDetails {
            kind: "about:blank",
            title: status.canonical_reason().unwrap_or("Unknown Error"),
            status: status.as_u16(),
            detail: self.detail(),
        };

        (
            status,
            [(header::CONTENT_TYPE, "application/problem+json")],
            Json(problem),
        )
            .into_response()
    }
}

impl From<ServiceError> for ApiError {
    fn from(error: ServiceError) -> Self {
        match error {
            ServiceError::NotFound(_) => Self::NotFound(error.to_string()),
            ServiceError::Validation(message) => Self::BadRequest(message),
            ServiceError::Repository(RepositoryError::NotFound) => {
                Self::NotFound("resource not found".to_owned())
            }
            ServiceError::Repository(_) => {
                tracing::error!(error = ?error, "internal error");
                Self::Internal(error.to_string())
            }
        }
    }
}
