//! Errors raised by the business logic layer.

use crate::repositories::error::RepositoryError;

#[derive(Debug, thiserror::Error)]
pub enum ServiceError {
    #[error("{0} not found")]
    NotFound(String),
    #[error("{0}")]
    Validation(String),
    #[error("repository error")]
    Repository(#[from] RepositoryError),
}
