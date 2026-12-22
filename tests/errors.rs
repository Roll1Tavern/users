use axum::{http::StatusCode, response::IntoResponse};
use http_body_util::BodyExt;
use users::errors::ApiError;

async fn into_parts(error: ApiError) -> (StatusCode, String, serde_json::Value) {
    let response = error.into_response();
    let status = response.status();
    let content_type = response.headers()["content-type"]
        .to_str()
        .unwrap()
        .to_owned();
    let body = response.into_body().collect().await.unwrap().to_bytes();
    (status, content_type, serde_json::from_slice(&body).unwrap())
}

#[tokio::test]
async fn not_found_is_a_problem_details_response() {
    let (status, content_type, body) =
        into_parts(ApiError::NotFound("spell 'fire-bolt' not found".into())).await;

    assert_eq!(status, StatusCode::NOT_FOUND);
    assert_eq!(content_type, "application/problem+json");
    assert_eq!(
        body,
        serde_json::json!({
            "type": "about:blank",
            "title": "Not Found",
            "status": 404,
            "detail": "spell 'fire-bolt' not found"
        })
    );
}

#[tokio::test]
async fn bad_request_maps_to_400() {
    let (status, _, body) = into_parts(ApiError::BadRequest("invalid level".into())).await;

    assert_eq!(status, StatusCode::BAD_REQUEST);
    assert_eq!(body["title"], "Bad Request");
    assert_eq!(body["detail"], "invalid level");
}

#[tokio::test]
async fn internal_error_hides_the_cause() {
    let (status, _, body) = into_parts(ApiError::Internal("db password leaked".into())).await;

    assert_eq!(status, StatusCode::INTERNAL_SERVER_ERROR);
    assert_eq!(body["title"], "Internal Server Error");
    assert_eq!(body["detail"], "An unexpected error occurred");
}
