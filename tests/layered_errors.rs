use std::error::Error;

use axum::{http::StatusCode, response::IntoResponse};
use http_body_util::BodyExt;
use users::{
    errors::ApiError, repositories::error::RepositoryError, services::error::ServiceError,
};

fn database_failure() -> RepositoryError {
    RepositoryError::Database(Box::new(std::io::Error::other("connection refused")))
}

async fn respond(error: ServiceError) -> (StatusCode, serde_json::Value) {
    let response = ApiError::from(error).into_response();
    let status = response.status();
    let body = response.into_body().collect().await.unwrap().to_bytes();
    (status, serde_json::from_slice(&body).unwrap())
}

fn find_in_repository(fail: bool) -> Result<(), RepositoryError> {
    if fail {
        Err(RepositoryError::NotFound)
    } else {
        Ok(())
    }
}

fn service_using_question_mark() -> Result<(), ServiceError> {
    find_in_repository(true)?;
    Ok(())
}

#[test]
fn repository_errors_convert_into_service_errors_with_question_mark() {
    let error = service_using_question_mark().unwrap_err();

    assert!(matches!(
        error,
        ServiceError::Repository(RepositoryError::NotFound)
    ));
}

#[test]
fn service_error_keeps_the_original_database_cause() {
    let error = ServiceError::from(database_failure());

    let repository = error.source().expect("service error should have a source");
    let database = repository
        .source()
        .expect("repository error should have a source");
    assert_eq!(database.to_string(), "connection refused");
}

#[tokio::test]
async fn service_not_found_maps_to_404() {
    let (status, body) = respond(ServiceError::NotFound("spell 'fire-bolt'".into())).await;

    assert_eq!(status, StatusCode::NOT_FOUND);
    assert_eq!(body["detail"], "spell 'fire-bolt' not found");
}

#[tokio::test]
async fn service_validation_maps_to_400() {
    let (status, body) = respond(ServiceError::Validation(
        "level must be between 0 and 9".into(),
    ))
    .await;

    assert_eq!(status, StatusCode::BAD_REQUEST);
    assert_eq!(body["detail"], "level must be between 0 and 9");
}

#[tokio::test]
async fn repository_not_found_maps_to_404() {
    let (status, _) = respond(ServiceError::Repository(RepositoryError::NotFound)).await;

    assert_eq!(status, StatusCode::NOT_FOUND);
}

#[tokio::test]
async fn database_failure_maps_to_500_without_leaking_the_cause() {
    let (status, body) = respond(ServiceError::from(database_failure())).await;

    assert_eq!(status, StatusCode::INTERNAL_SERVER_ERROR);
    assert_eq!(body["detail"], "An unexpected error occurred");
}
