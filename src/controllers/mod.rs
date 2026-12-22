//! HTTP handlers, grouped by request rather than by table.
//! A handler parses the request, calls one or more services and returns the response.

pub mod health;
