//! Errors raised by the data access layer.

#[derive(Debug, thiserror::Error)]
pub enum RepositoryError {
    #[error("record not found")]
    NotFound,
    #[error("database error")]
    Database(#[source] Box<dyn std::error::Error + Send + Sync>),
}
