# Changelog

## [6.1.0](https://github.com/roadrunner-server/grpc/compare/v6.0.2...v6.1.0) (2026-12-06)


### Features

* support multiple listen addresses in grpc plugin ([#162](https://github.com/roadrunner-server/grpc/issues/162)) ([6e1fa41](https://github.com/roadrunner-server/grpc/commit/6e1fa41966b038a0174148349e10704702f4b06f))

## [6.0.2](https://github.com/roadrunner-server/grpc/compare/v6.0.1...v6.0.2) (2026-12-01)


### Bug Fixes

* **grpc:** replace invalid UTF-8 bytes in response metadata JSON ([#160](https://github.com/roadrunner-server/grpc/issues/160)) ([f90eafb](https://github.com/roadrunner-server/grpc/commit/f90eafbbc56c6cc89290d9980f721eacc6d5a5b5))

## 6.0.1 (2026-12-01)

### 🎯 Core

- 🐛 **Worker readiness**: Treat active workers as ready in `Ready()` checks and guard against a nil pool in `Status()` and `Ready()`. See [PR #158](https://github.com/roadrunner-server/grpc/pull/158) and [roadrunner#2403](https://github.com/roadrunner-server/roadrunner/issues/2403).
- ✨ **JSON v2**: Migrate JSON encoding and decoding to `encoding/json/v2` while preserving binary gRPC metadata handling. See [PR #157](https://github.com/roadrunner-server/grpc/pull/157).
- 📦 **Dependencies**: Update `goridge/v4` to `v4.0.1` and `pool/v2` to `v2.0.1`.
