# Changelog

## 6.0.1 (2026-12-01)

### 🎯 Core

- 🐛 **Worker readiness**: Treat active workers as ready in `Ready()` checks and guard against a nil pool in `Status()` and `Ready()`. See [PR #158](https://github.com/roadrunner-server/grpc/pull/158) and [roadrunner#2403](https://github.com/roadrunner-server/roadrunner/issues/2403).
- ✨ **JSON v2**: Migrate JSON encoding and decoding to `encoding/json/v2` while preserving binary gRPC metadata handling. See [PR #157](https://github.com/roadrunner-server/grpc/pull/157).
- 📦 **Dependencies**: Update `goridge/v4` to `v4.0.1` and `pool/v2` to `v2.0.1`.
