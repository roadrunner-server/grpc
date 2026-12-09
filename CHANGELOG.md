# Changelog

## [6.1.1](https://github.com/roadrunner-server/grpc/compare/v6.1.0...v6.1.1) (2026-12-09)


### Reverts

* **status:** require ready worker in Ready check ([#164](https://github.com/roadrunner-server/grpc/issues/164)) ([b9b8497](https://github.com/roadrunner-server/grpc/commit/b9b8497d434fc67978ab66d1f09db77924052510))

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
