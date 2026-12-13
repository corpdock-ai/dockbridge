<div align="center">

# DockBridge (坞桥)

**100% Open-Source, Zero-Hook, Self-Hosted Android Accessibility IM Gateway (Native Kotlin + Go)**

*Apache-2.0 · Zero Hook / Zero Root / Zero Memory Injection · Android 11+ On-Demand Screen Capture · Hot-Reloadable JSON UI Rules · Standard REST / Webhook & CorpDock / OpenAI Multimodal Bridge*

[简体中文](./README.md) · **English**

[![License](https://img.shields.io/badge/License-Apache%202.0-047857.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Gateway-Go%201.26-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Kotlin](https://img.shields.io/badge/Android-Kotlin%20%28API%2030%2B%29-7F52FF?logo=kotlin&logoColor=white)](https://kotlinlang.org)

</div>

## Compliance & Open Source Statement

> **Built strictly on Google Android's official `AccessibilityService` and standard network protocols — zero Hook, zero code injection, zero memory tampering, and no Root required.**
>
> **100% True Open Source (Apache-2.0)**: Full source code for the **Native Kotlin Android App + Go Self-Hosted Gateway + External JSON UI Rules** is open — no cloud license keys, no annual SaaS fees, and zero third-party relay of your private chat data.

## Key Highlights

- **Pure Native Kotlin Client (`minSdk 30`)**: Directly reads `TextView` nodes via `AccessibilityService` (zero OCR overhead for text) with Android 11+ on-demand screenshot capture for multimodal image understanding.
- **Hot-Reloadable UI Rules**: UI selectors live in external `rules/*.json` pushed dynamically by the Go gateway — adapt to client updates without recompiling the APK.
- **Single-Binary Go Gateway**: Multi-device WebSocket Hub with heartbeat keep-alive, Bearer Token authentication, single-thread coroutine mutual-exclusion task queue, and standard `POST /wework/sendRawMessage` REST API + Webhook callbacks.
- **Native Multimodal AI Agent Bridge**: Built-in `/v1/chat/completions` bridge connects directly to **[CorpDock (企坞)](https://github.com/corpdock-ai/corpdock)**, Dify, FastGPT, or any OpenAI-compatible AI Agent.

## Quick Start

### 1. Run the Go Self-Hosted Gateway (Default Port `8787`)

```bash
cd gateway
DOCKBRIDGE_AUTH_TOKEN="change-me" \
DOCKBRIDGE_RULES_PATH="../rules/wecom-5.0.x.json" \
go run ./cmd/dockbridge-gateway
```

Optional: enable built-in multimodal replies via **CorpDock** or any OpenAI-compatible endpoint:

```bash
DOCKBRIDGE_OPENAI_BASE_URL="http://127.0.0.1:3000/v1" \
DOCKBRIDGE_OPENAI_API_KEY="cd_sk_your_key" \
DOCKBRIDGE_OPENAI_MODEL="gpt-4o-mini"
```

### 2. Send a Message via Standard REST API

```bash
curl -X POST "http://127.0.0.1:8787/wework/sendRawMessage?robotId=android-11-bot" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer change-me" \
  -d '{
    "socketType": 2,
    "list": [{
      "type": 203,
      "titleList": ["Test Group"],
      "receivedContent": "Hello from DockBridge open-source gateway.",
      "atList": ["Alice"]
    }]
  }'
```

### 3. Build & Run the Android Kotlin Client

1. Open `android/` in **Android Studio** and sync Gradle.
2. Deploy to an idle Android 11+ device, configure your gateway WebSocket URL (`ws://<LAN_IP>:8787/ws/device`), `Robot ID`, and `Token`.
3. Enable `DockBridge Accessibility Service` in Android Accessibility settings.

## `corpdock-ai` Open Source Ecosystem

- **[CorpDock (企坞)](https://github.com/corpdock-ai/corpdock)** — Self-hosted enterprise AI Agent workbench (`Go` · `React 19` · `pgvector` · `Docker Sandbox` · `MCP`)
- **[DockBridge (坞桥)](https://github.com/corpdock-ai/dockbridge)** — 100% open-source, zero-hook Android Accessibility IM Gateway (`Native Kotlin` · `Go WebSocket Hub` · `WeCom`)
- **[tencent-fde-tccp-prep](https://github.com/corpdock-ai/tencent-fde-tccp-prep)** — Open-source exam prep & mock testing platform for Tencent Cloud FDE / TCCP AI Certification (`React` · `Node.js 22` · `SQLite`)

## License

Released under the [Apache License 2.0](./LICENSE), part of the [corpdock-ai](https://github.com/corpdock-ai) open-source ecosystem.
