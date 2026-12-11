# Changelog

All notable changes to **DockBridge** are documented in this file.

## [0.0.1] - 2026-12-11

### Added
- **Monorepo & License**: Initialized `corpdock-ai/dockbridge` under Apache License 2.0 with `gateway/`, `android/`, `rules/`, and `scripts/`.
- **Go Self-Hosted Gateway (`gateway/`)**:
  - WebSocket device hub (`/ws/device`) with multi-device `robotId` routing, heartbeat, and automatic rule push (`sync_rules`).
  - WorkTool-compatible REST API (`POST /wework/sendRawMessage` & `POST /api/v1/send`) with Bearer/query token authentication.
  - Live rule hot-reload broadcast (`POST /api/v1/rules/reload`), device listing (`GET /api/v1/devices`), and health probe (`GET /healthz`).
  - Multimodal bridge dispatcher supporting external webhooks, 5-minute TTL message deduplication, and OpenAI / CorpDock `/v1/chat/completions` (`image_url` Base64 + Markdown stripping).
- **Native Kotlin Android App (`android/`, minSdk 30 / Android 11+)**:
  - `WeComAccessibilityService` with `WeComExecutor`, `TaskQueueEngine` (single-threaded priority queue), `ScreenCaptureHelper` (`takeScreenshot()`), `GatewayClient` (OkHttp WebSocket with backoff reconnect), `KeepAliveService`, and `MainActivity` console.
- **External Rules & Tooling**:
  - Added `rules/wecom-5.0.x.json` external selector schema and `scripts/dump_wecom_ui.sh` ADB hierarchy capture helper.
