# Changelog

All notable changes to **DockBridge** are documented in this file.

## [0.2.0] - 2026-12-11

### Added
- **PostgreSQL Production Storage (`pgx/v5`)**: Unified dual-engine `SQLStore` supporting PostgreSQL (`DOCKBRIDGE_DSN=postgres://...`) and SQLite fallback, with `docker-compose.yml` PostgreSQL service on port `5439`.
- **Enterprise Control Plane 4-Layer Data Model**: Added `room_groups` (业务分组), `rooms` (群聊资产), `chat_messages` (统一双向聊天流), and `contacts` (联系人档案) with automatic harvesting from inbound messages and `512`/`515`/`239` command ACKs.
- **CorpDock Open Integration API**: Exposed `/api/v1/groups` (+ `/broadcast`), `/api/v1/rooms` (+ `/sync`, `/messages`, `/send`), `/api/v1/contacts`, `/api/v1/integration/overview`, `/api/v1/integration/corpdock/bootstrap`, and `/api/v1/integration/rooms/create`.
- **Upgraded React Control Plane (`web/`)**: Added 3-pane `群聊对话工作台` (bidirectional chat bubbles + quick `@` chips + image upload + room governance inspector), `业务分组与群资产` (group routing + 1-click group broadcast), `联系人档案 CRM`, `PostgreSQL` status badge, and live CorpDock Bootstrap tester.

## [0.1.0] - 2026-12-11

### Added
- **Frontend-Backend Separated React Console (`web/`)**: Built with React 19 + TypeScript + Vite 6 + Tailwind CSS v4 + lucide-react + Recharts, aligned with CorpDock's `#0D9468` emerald-teal enterprise design system.
- **6 Complete Console Modules**:
  - `概览仪表盘`: Live KPIs, Recharts stacked bar chart of command distribution, robot status cards, recent executions.
  - `设备与机器人`: WorkTool-compatible robot config (`openCallback`, `replyAll`, `callbackUrl`, `encryptType`, `secretKey`), online/offline logs, quick hardware/status probes (`513`/`500`), queue clear.
  - `指令调试台 (28)`: Full searchable catalog of all 28 active recommended WorkTool commands with JSON editor, priority (`up`/`priority`) controls, local image-to-Base64 uploader, `cURL` generator, live execution polling, and inline QR preview.
  - `消息与指令审计`: Paginated command & inbound Q&A audit logs with slide-over detail drawer.
  - `回调与 CorpDock`: Webhook bindings (`type=0,1,5,6,7`), `/thirdQa2` test, and CorpDock Agent integration snippet.
  - `控件规则热更`: Live JSON editor for `rules/wecom-5.0.x.json` with validation and one-click hot-broadcast to online Android devices.
- **Go Gateway Enhancements**: Added global CORS middleware, `GET /api/v1/stats` SQLite aggregation, `PUT /api/v1/rules` save & hot-broadcast, and `DOCKBRIDGE_WEB_DIR` SPA static hosting.

## [0.0.18] - 2026-12-11

### Added
- **Real WeCom `@` Mention Picker (`type=203`)**: Pastes `@` to trigger WeCom's native `选择提醒的人` picker, taps each target member in `atList`, and appends the body via `ACTION_PASTE` so WeCom preserves the real `@` mention span and sends true `[有人@我]` alerts.
- **Self-Healing Home Recovery & Watchdog**: Wrapped `executeCommand()` in `try/finally` with package-aware `navigateBackToHome()` (never backs out into the Android launcher; taps bottom `消息` tab when on other tabs; dismisses blocking popups) plus an idle foreground watchdog in `WeComAccessibilityService` that brings WeCom back within ~6s if it ever drops to the phone home screen.

## [0.0.17] - 2026-12-11

### Fixed
- **Group Creation Search Pick (`type=206`)**: Opens the top-right `o8p` search icon on WeCom 5.0.16 `发起群聊` before searching each member in `selectList`, strictly matching requested names only.
- **Page-2 File Picker (`type=218`)**: Automatically swipes left on the `+` panel to reach page 2 `文件` when sending non-image files.
- **Storage Cleanup (`type=237`) & Promo Popup Guard**: Added `空间管理` / `聊天记录和文件` aliases and `"稍后"` to `popup_dismiss_texts`.

## [0.0.16] - 2026-12-11

### Fixed
- **Album Picker `扫描文档` Skip (`type=218`)**: Skips WeCom 5.0.16's top-left `扫描文档` tile and taps the top-right checkmark circle of the first real photo tile before tapping `发送`.

## [0.0.15] - 2026-12-11

### Fixed
- **Direct `+` Coordinate Tap (`type=218`/`208`/`209`)**: Tap exact horizontal-aligned rightmost `+` coordinate (`width - 6.8%`, `inputRect.centerY`) beside WeCom 5.0.16 `iv1` input bar.
- **Pure Group Member List (`type=512`)**: Filtered out member count (`3人`) and chat-history tabs (`文件`, `图片/视频`, `链接`, `小程序`).

## [0.0.14] - 2026-12-11

### Fixed
- **WeCom 5.0.16 Bottom `+` Panel Calibration (`type=218`/`208`/`209`)**: Added row-aligned `tapChatPlusButton()` relative to the chat `EditText` (`iv1`) so media/WeDrive commands reliably open the bottom `+` panel instead of matching the top-right `⋮` menu.
- **Cleaner Group Member Extraction (`type=512`)**: Filtered out system captions (`该群由微信用户创建`, `＠微信`) and the group title itself from returned member lists.

## [0.0.13] - 2026-12-11

### Added
- **Complete 28 Recommended WorkTool Command Set on Android**: Implemented `WeComExtendedExecutor` and Android 11+ scoped `MediaStore` `MediaHelper` covering media/file push (`218`), WeDrive assets (`208`/`209`), message recall (`226`), group management (`206`/`207`/`219`/`239`/`243`/`245`), contacts/CRM (`213`/`220`/`225`/`234`/`236`), utilities (`221`/`235`/`237`), and async queries (`511`/`512`).
- **Gateway Query Result Persistence**: Added `result_data` column to SQLite `command_records` so async query outputs (`500`/`511`/`512`/`513`/`515`/`239`) are persisted and returned by `GET /api/v1/commands/{reqId}` and `GET /robot/rawMsg/list`.

## [0.0.12] - 2026-12-11

### Added
- **Android WorkTool Core Commands**: Added `type=238` (batch sequential text send), `type=223` (switch enterprise via WeCom 5.0.16 drawer), `type=304`/`305` (clear all / cancel specific queued command by `messageId`), `type=513` (query live Android device battery/memory/WeCom resources), `type=515` (query group title & external subtitle), and numeric `priority (0–10000)` + `up` queue ordering.

## [0.0.11] - 2026-12-11

### Added
- **Full Recommended WorkTool REST API Parity**: Implemented all non-deprecated WorkTool Apifox endpoints (`/robot/robotInfo/get|online|onlineInfos|update`, `/robot/robotInfo/callBack/bind|get|deleteByType`, `/wework/listRawMessage`, `/robot/rawMsg/list`, `/robot/qaLog/list`, `/thirdQa2`, `/thirdQa3`), with automatic online/offline/result webhook callbacks (`type=1,5,6`) and SQLite persistence.
- **Command Validation & Deprecated Rejection**: Enforced WorkTool 100-item batch cap, priority `0–10000` validation, and explicit rejection of deprecated/not-recommended commands (`type=205`, `type=211`).

## [0.0.10] - 2026-12-11

### Added & Fixed
- **SQLite Persistence Layer (`gateway/internal/store/sqlite_store.go`)**: Pure-Go `modernc.org/sqlite` (zero CGO) persisting `inbound_messages` and `command_records` to `data/dockbridge.db` with WAL mode and `?room=` history filtering; abstracted behind a `Store` interface ready for optional PostgreSQL.
- **Android Inbound Text Cleanup**: Filtered `EditText`/`SearchView` placeholder text (`发消息或按住...`) out of `WeComExecutor.collectTexts()` so `spoken` accurately captures the latest chat message.

## [0.0.9] - 2026-12-11

### Added
- **Inbound Message Inspection (`GET /api/v1/messages`)**: Logs every received `inbound_message` on the Go gateway, retains the latest 50 summaries in memory, and displays them live in the embedded Web console.

## [0.0.8] - 2026-12-11

### Added
- **Zero-Touch ADB Deploy Script (`scripts/deploy_android_adb.sh`)**: Automates APK install, debug SharedPreferences injection, USB reverse tunnel, AccessibilityService activation, and WeCom foreground launch in one command.
- **First Real External Group Send Verified**: Confirmed end-to-end delivery to WeCom `5.0.16` external group on Android 11 (`vivo V2054A`) with `command_ack` `succeeded`.

## [0.0.7] - 2026-12-11

### Fixed & Improved
- **WeCom 5.0.16 Search Input Fix**: Added `search_input_ids` (`com.tencent.wework:id/m1t`) and `SearchView` fallback for WeCom 5.0.16 search page.
- **Home Fast-Path & Auto Foreground**: Tap directly when target room is visible on the home chat list, and automatically launch WeCom to foreground if the device returned to home screen.

## [0.0.6] - 2026-12-11

### Changed
- **WeCom 5.0.16 Real Device Calibration**: Calibrated `rules/wecom-5.0.x.json` against live Android 11 (vivo V2054A) WeCom `5.0.16` UI hierarchy (`o7y` room title, `lc6` unread badge, `o7g` back button, `o8p` search entry).
- **Ignore Local Build Artifacts**: Added `dist/` and `tmp_ui_dump/` to `.gitignore`.

## [0.0.5] - 2026-12-11

### Added
- **Automated APK Artifacts & GitHub Releases**: CI now uploads `app-debug.apk` on every build and automatically publishes `dockbridge-vX.Y.Z-debug.apk` to GitHub Releases when pushing version tags.
- **CI Cache Fix**: Configured `cache-dependency-path: gateway/go.sum` for Go gateway builds.

## [0.0.4] - 2026-12-11

### Added
- **Android JVM Unit Tests (`android/app/src/test/`)**: Added unit tests for `MessageTracker` anti-loop fingerprinting, `CommandRegistry` dispatch, and `Envelope`/`RuleConfig` JSON contract parity with the Go gateway.
- **GitHub Actions CI (`.github/workflows/ci.yml`)**: Automated Go 1.26 `-race` tests/build and Android Kotlin unit tests + Debug APK build on push/PR.
- **Full API Reference (`docs/API.md`)**: Documented REST endpoints, WorkTool compatibility matrix, and WebSocket envelope protocol.

## [0.0.3] - 2026-12-11

### Added
- **5-Minute Rolling Multimodal Group Context (`gateway/internal/bridge/context_cache.go`)**: Automatically caches standalone images and text per `(robot_id, room_name)` and merges prior images into the subsequent `@me` multimodal LLM call.
- **Built-in Zero-Dependency Web Console (`GET /`)**: Embedded single-page HTML console (`embed.FS`) for viewing online Android devices, command receipts, live rule reload, and quick test messaging.
- **Remote Queue Clear & Command History**: Added `POST /wework/clearQueue` (wired end-to-end to Android `GatewayClient` -> `TaskQueueEngine.clear()`) and `GET /api/v1/commands`.

## [0.0.2] - 2026-12-11

### Added
- **Android Stable RPA Core (`android/`)**:
  - `HumanGesture`: jittered tap fallback (`dispatchGesture`) for non-clickable wrapper nodes and quadratic Bezier swipe helper.
  - `PopupGuard`: automatic dismissal of incoming voice/video calls and WeCom update/permission popups for 24x7 unattended stability.
  - `MessageTracker`: SHA-256 fingerprint TTL cache preventing duplicate inbound uploads and infinite self-reply loops.
  - `CommandRegistry`: extensible plugin command dispatcher (registered `203` send text/@ and `500` status probe; ready for future WorkTool-compatible handlers).
  - Dual-strategy text input (`ACTION_SET_TEXT` with automatic `ClipboardManager` + `ACTION_PASTE` fallback) and automatic home-tab recovery on failure.
- **Go Gateway Observability (`gateway/`)**:
  - Command execution receipt tracking (`GET /api/v1/commands/{reqId}`) updated live from device `command_ack` frames.
  - End-to-end race tests covering command ack tracking and `POST /api/v1/rules/reload` live broadcast.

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
