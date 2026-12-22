# users

Roll1Tavern microservice that manages users.

## Requirements

- [rustup](https://rustup.rs). The Rust version is pinned in `rust-toolchain.toml`; run `rustup toolchain install` once inside the repo to install it.

## Running

```sh
cp .env.example .env   # optional: defaults are HOST=0.0.0.0 and PORT=8082
cargo run
curl localhost:8082/health   # {"status":"ok"}
```

Environment variables:

| Variable | Default   | Description                          |
| -------- | --------- | ------------------------------------ |
| `HOST`   | `0.0.0.0` | Address the HTTP server binds to     |
| `PORT`   | `8082`    | Port the HTTP server listens on      |

## Checks

The same checks run in CI on every pull request:

```sh
cargo fmt --check
cargo clippy --all-targets -- -D warnings
cargo test
```

## Project structure

```
src/
├── main.rs           # reads config and starts the server
├── router.rs         # registers routes and wires the layers together
├── config.rs         # environment configuration
├── errors.rs         # ApiError, rendered as Problem Details (RFC 9457)
├── controllers/      # HTTP handlers, grouped by request, not by table
├── services/         # business logic, one per domain; services may call each other
├── repositories/     # data access, one per domain
└── models/           # data structures, one per domain
```

A request flows `router → controller → service(s) → repository`. A controller may call several services to build a full response. `GET /health` is the reference example of the flow.

Errors are returned as `ApiError` and rendered as `application/problem+json`:

```json
{ "type": "about:blank", "title": "Not Found", "status": 404, "detail": "spell 'fire-bolt' not found" }
```
