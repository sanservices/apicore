# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Overview

`github.com/sanservices/apicore/v2` is a small Go library (not a service) of shared building blocks for SanServices REST microservices built on **Echo v5** (`github.com/labstack/echo/v5`, handlers take `*echo.Context`) and `github.com/sanservices/apilogger/v2`. Consumers import the packages directly; there is no `main`.

## Commands

- Build/vet: `go build ./...` and `go vet ./...`
- Tests: `go test ./...` (single test: `go test ./validator -run TestName`). Tests exist for `validator`, `helper`, `middleware`, `interceptor` and `internal/reqctx` (`errs` has none); CI (`.github/workflows/ci.yml`) runs build, vet and `go test -race` on every PR.
- Releases: pushing a `v*` tag triggers `.github/workflows` to create a draft GitHub release. Versioning is by git tag (consumers `go get` the module), so breaking API changes need a new major/version tag. **The module path must carry the major version suffix (`/v2` today):** Go rejects a v2+ tag whose `go.mod` says otherwise (v2.0.0 was tagged with the unsuffixed path and could not be fetched, hence v2.0.1+). When cutting a new major, change the `module` line and every internal import together; the release workflow fails the tag if they disagree.

## Architecture

Five packages that work together around one response contract:

- `errs` — `ServiceError{Message, Code, Properties}` is the single error type serialized to clients. Codes are `category/detail` strings (`input/malformed`, `internal/datastore`, ...). Add new errors as a `Code*` constant plus a `New*Err` constructor in `errs/errors.go`.
- `helper` — `RespondOk` wraps data as `{"data": ...}`; `RespondError` wraps errors as `{"errors": [ServiceError]}`. If the error passed is already an `errs.ServiceError` it is used as-is; otherwise it is converted based on the HTTP status (400 → `NewInputMalformedErr` with the error text, anything else → a generic internal `ServiceError` **without** the error text, so the raw driver/upstream message never reaches the client; callers must log the error themselves). Also holds `DecodeQueryParams`/`DecodePathParams` (both just use `echo.DefaultBinder.Bind`) and `DecodeBody` (plain JSON decode).
- `validator` — wraps go-playground/validator with English translations; field names in errors come from the `json` struct tag. `Struct`/`Var` return `errs.ServiceError` with code `input/property_errors` and per-property messages, so results can be passed straight to `helper.RespondError`. Errors for failing fields that share a json name (leaf name, not full path, e.g. `name` and `child.name`) are merged into one `PropertyError`.
- `middleware` — Echo middlewares meant to be registered in this order by each service: `EnrichContext`, `RequestLogger` (see README example). `SetCustomHeaders` is a deprecated no-op (EnrichContext sets the header) slated for removal in the next major version. `EnrichContext` puts request id, api key, session id, remote addr and start time into the request context under `apilogger` keys (generating a request id if absent) and sets the `X-Request-Id` response header (it must be set before the handler runs, since headers can't change once the response is committed). `RequestLogger` resolves the status with `echo.ResolveResponseStatus(c.Response(), err)` (a returned error is only written by Echo's error handler after the middleware unwinds, so the response is still uncommitted: plain error → 500, `*echo.HTTPError` → its code) and adds an `error` field when the handler returned one.
- `internal/reqctx` — shared `Enrich` used by both `middleware.EnrichContext` and `interceptor.enrich` (request id generation, `x-real-ip`/peer address fallback, and the 5 context values); keep the transport packages thin and put new enrichment rules here.
- `interceptor` — gRPC server interceptors mirroring `middleware` (`EnrichContext*`, `RequestLogger*`, each with `Unary`/`Stream` variants; there is no `SetCustomHeaders*` here since `EnrichContext*` sets the `x-request-id` header itself), reading incoming metadata instead of HTTP headers. Stream variants wrap the stream to override `Context()`. The logger logs the gRPC status code via `status.Code(err)`.

## Gotchas

- Go is pinned to **1.26.6** in `go.mod` (CI and the release job use `go-version-file: go.mod`). Scan with `GOTOOLCHAIN=go1.26.6 govulncheck ./...`; there is no Snyk CLI in the repo.
- `ServiceError` is sent to clients as is, so a constructor must never put the underlying error in `Message` (`NewInternalErr`/`NewDatastoreErr` ignore their argument on purpose). Client-supplied `x-request-id` / `x-real-ip` are validated in `internal/reqctx`; keep new client-controlled values out of logs unless validated.
- `interceptor/recovery.go` and `errs/grpc.go` are the gRPC-facing pieces (panic recovery, `ServiceError.GRPCStatus()`).
- Context keys are plain strings from `apilogger` (e.g. `logger.RequestIDKey == "x-request-id"`); always use the `logger.*` constants rather than literals.
- Use `errors.As` (not type assertions) when inspecting errors, so wrapped `ServiceError`/`HTTPError` values are recognized.
- `RequestLogger` calls `logger.InfoWF`; the logger may need initializing before exercising it in tests.
- README examples are the only documentation; update them when changing public function names (e.g. `DecodeParams` was renamed to `DecodeQueryParams`, a breaking change).
