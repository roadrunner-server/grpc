# Changelog

## 6.1.2 (2026-12-29)

### 🎯 Core

- 📦 **Dependencies**: Update `github.com/roadrunner-server/endure/v2` to `v2.7.3`, `github.com/roadrunner-server/pool/v2` to `v2.1.1`, `github.com/roadrunner-server/events` to `v1.1.1`, `google.golang.org/grpc` to `v1.86.0`, `github.com/bmatcuk/doublestar/v4` to `v4.10.9`, `google.golang.org/genproto`, `golang.org/x/net`, and `golang.org/x/text`.

## 6.1.1 (2026-12-11)

### 🎯 Core

- 🐛 **Idle-worker readiness**: Restore `Ready()` to require at least one idle worker (`fsm.StateReady`) while preserving `IsActive()` in `Status()` and nil-pool guards. See [PR #164](https://github.com/roadrunner-server/grpc/pull/164).
- 📦 **Dependencies**: Update `github.com/roadrunner-server/goridge/v4` to `v4.0.2`, `google.golang.org/grpc` to `v1.85.1`, OpenTelemetry packages (`otel`, `otel/sdk`, `jaeger` to `v1.48.0`; `otelgrpc` to `v0.73.0`), test dependencies, and the Go toolchain in `go.mod`, `tests/go.mod`, and `go.work` to `go1.27.5`.

## 6.1.0 (2026-12-06)

### 🎯 Core

- ✨ **Multi-address binding**: Accept either a single listen address string or a list of addresses in `grpc.listen`, bind and serve all gRPC listeners concurrently, and guard `Serve()` against starting after `Stop()`. See [PR #162](https://github.com/roadrunner-server/grpc/pull/162) and [roadrunner#2448](https://github.com/roadrunner-server/roadrunner/issues/2448).
- 📦 **Dependencies**: Update `github.com/roadrunner-server/tcplisten` to `v1.7.0`.

## [6.0.2](https://github.com/roadrunner-server/grpc/compare/v6.0.1...v6.0.2) (2026-12-01)


### Bug Fixes

* **grpc:** replace invalid UTF-8 bytes in response metadata JSON ([#160](https://github.com/roadrunner-server/grpc/issues/160)) ([f90eafb](https://github.com/roadrunner-server/grpc/commit/f90eafbbc56c6cc89290d9980f721eacc6d5a5b5))

## 6.0.1 (2026-12-01)

### 🎯 Core

- 🐛 **Worker readiness**: Treat active workers as ready in `Ready()` checks and guard against a nil pool in `Status()` and `Ready()`. See [PR #158](https://github.com/roadrunner-server/grpc/pull/158) and [roadrunner#2403](https://github.com/roadrunner-server/roadrunner/issues/2403).
- ✨ **JSON v2**: Migrate JSON encoding and decoding to `encoding/json/v2` while preserving binary gRPC metadata handling. See [PR #157](https://github.com/roadrunner-server/grpc/pull/157).
- 📦 **Dependencies**: Update `goridge/v4` to `v4.0.1` and `pool/v2` to `v2.0.1`.
