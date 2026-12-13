<div align="center">

# DockBridge（坞桥）

**100% 彻底开源、零云端中转、基于 Android 官方无障碍服务的原生 Kotlin + Go 企业微信协作网关**

*Apache-2.0 真开源 · 无 Hook / 无内存修改 / 免 Root · Android 11+ 按需无感截屏看图 · 外置 JSON 规则热更新 · 标准 REST / Webhook 接口与 CorpDock / OpenAI 生态*

**简体中文** · [English](./README_EN.md)

[![License](https://img.shields.io/badge/License-Apache%202.0-047857.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Gateway-Go%201.26-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Kotlin](https://img.shields.io/badge/Android-Kotlin%20%28API%2030%2B%29-7F52FF?logo=kotlin&logoColor=white)](https://kotlinlang.org)

</div>

---

## 合规与开源声明（请务必阅读）

> **本工具所有技术实现均基于 Google Android 官方原生无障碍服务（`AccessibilityService`）与标准网络通信协议，无 Hook 函数、无代码注入、无内存修改、无需 Root 权限，从原理上保持对目标客户端的零侵入。**
>
> **我们坚持 100% 真开源（Apache License 2.0）**：完整开放 **原生 Kotlin 安卓端源码 + Go 自托管网关源码 + 外置控件规则库**，**不设云端授权码、不收年费、不经任何第三方服务器中转你的聊天数据**。
>
> **严禁违规与黑产用途**：本项目仅面向个人效率辅助、企业内部项目群协作通知、AI 智能客服问答与无障碍技术研究。**请严格遵守腾讯《企业微信软件许可及服务协议》与国家相关法律法规**，请勿使用有封禁/禁言记录的账号，切勿用于批量加好友、垃圾营销群发或任何骚扰用户的行为；因违规使用导致的账号限制或法律责任由使用者自行承担。

---

## 核心特性（对比传统商业/套壳方案）

| 维度 | DockBridge（本项目） | 传统商业方案 / 伪开源套壳 |
| :--- | :--- | :--- |
| 开源真实度 | **100% 真开源（Apache-2.0），全栈代码透明** | 源码停更或搬运 Auto.js 空壳引流 |
| 数据隐私 | **全链路私有化直连你自己的 Go 网关** | 消息与图片需经过第三方 SaaS 云端中转 |
| 客户端形态 | **纯原生 Kotlin App（无脚本引擎套壳）** | Auto.js 脚本套壳或闭源收费 APK |
| 文字与看图 | 无障碍直读 `TextView`（0 OCR）+ Android 11+ 按需截屏 | 纯 OCR 费电或付费才开图片回调 |
| 版本适配 | **外置 `rules/*.json` 热下发，改配置即适配新版** | 硬编码控件 ID，企微一更新就瘫痪 |

---

## 系统架构

```mermaid
flowchart LR
    subgraph Phone["闲置安卓机（Android 11+ · 原生 Kotlin App）"]
        A1["WeComAccessibilityService<br/>直读 TextView + 搜群发送"]
        A2["ScreenCaptureHelper<br/>Android 11+ 按需无感截屏"]
        A3["RuleConfig<br/>外置 JSON 规则热更新"]
        A4["TaskQueueEngine<br/>单线程协程互斥队列"]
        A5["GatewayClient<br/>OkHttp WebSocket + 心跳重连"]
        A3 --> A1
        A1 <--> A4
        A2 --> A4
        A4 <--> A5
    end

    A5 <-->|"WebSocket 私有长连接"| GW["DockBridge Gateway（Go 单二进制）"]
    GW -->|"POST Webhook（文字 + 按需截图 Base64）"| Hook["任意业务系统 / Dify / FastGPT"]
    GW <-->|"内置多模态桥（/v1/chat/completions）"| CD["CorpDock 企坞 / OpenAI 兼容 Agent"]
    Hook -->|"POST /wework/sendRawMessage"| GW
```

---

## 功能路线图

- **V1 MVP（当前重点 · 极致稳定）**
  - [x] Go 自托管轻量网关：多设备 WebSocket Hub、心跳保活、Token 鉴权、外置规则热下发
  - [x] 标准 HTTP 主动发消息接口 `POST /wework/sendRawMessage`（`type=203` 发文本/`@`成员、`up=true` 优先插队）
  - [x] 内置多模态桥接器：直连 [CorpDock（企坞）](https://github.com/corpdock-ai/corpdock) 或任意 OpenAI 兼容 `/v1/chat/completions` 接口（自动清洗 Markdown 符号）
  - [x] 原生 Kotlin 安卓端（minSdk 30）：无障碍首页巡检 `[有人@我]`、防语音/视频来电自动挂断、单线程协程队列、按需无感截屏、实时日志控制台
  - [ ] 真机实测校准 `rules/wecom-5.0.x.json` 精确控件 ID 并完成 24 小时连续稳定性压测
- **V2 扩展（按需插件化）**
  - [ ] 支持发送图片/文件（`type=204`）、全群未读消息监听、多群并发冷却限流
  - [ ] 扩展更多合规查询与管理指令（群信息查询、会话列表同步等）

---

## 快速开始

### 1. 启动 Go 自托管网关（默认端口 `8787`）

```bash
cd gateway
DOCKBRIDGE_AUTH_TOKEN="change-me" \
DOCKBRIDGE_RULES_PATH="../rules/wecom-5.0.x.json" \
go run ./cmd/dockbridge-gateway
```

如需直连你本地的 **CorpDock（企坞）** 实现自动多模态看图回复，只需额外加上：

```bash
DOCKBRIDGE_OPENAI_BASE_URL="http://127.0.0.1:3000/v1" \
DOCKBRIDGE_OPENAI_API_KEY="cd_sk_你的密钥" \
DOCKBRIDGE_OPENAI_MODEL="gpt-4o-mini"
```

### 2. 调用主动发消息 API（`POST /wework/sendRawMessage`）

```bash
curl -X POST "http://127.0.0.1:8787/wework/sendRawMessage?robotId=android-11-bot" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer change-me" \
  -d '{
    "socketType": 2,
    "list": [{
      "type": 203,
      "titleList": ["测试外部群"],
      "receivedContent": "你好，这是通过 DockBridge 开源网关发送的消息。",
      "atList": ["张三"]
    }]
  }'
```

### 3. 编译并运行原生 Kotlin 安卓端（Android 11+）

1. 用 **Android Studio** 打开 `android/` 目录，完成 Gradle 同步。
2. 准备一台闲置 Android 11+ 手机，开启「USB 调试」与「充电时不休眠」，安装运行 App。
3. 填入你的网关 WebSocket 地址（例如 `ws://<局域网IP>:8787/ws/device`）、`Robot ID` 和 `Token`，点击「保存并连接」。
4. 点击「开启无障碍」启用 `DockBridge 无障碍协作桥`，再切回企业微信「消息」首页保持亮屏即可。

---

## corpdock-ai 开源生态

欢迎关注 **[corpdock-ai](https://github.com/corpdock-ai)** 开源组织的全部自托管 AI 基础设施项目：

- **[CorpDock（企坞）](https://github.com/corpdock-ai/corpdock)** — 开源企业级 AI Agent 办公工作台（`Go 1.26` · `React 19` · `pgvector` · 断网容器沙箱 · 飞书/钉钉/企业微信三端融合）
- **[DockBridge（坞桥）](https://github.com/corpdock-ai/dockbridge)** — 100% 开源零 Hook 企业微信自托管无障碍 IM 网关（原生 `Kotlin` · `Go` WebSocket Hub · 多模态 Agent 桥接）
- **[tencent-fde-tccp-prep](https://github.com/corpdock-ai/tencent-fde-tccp-prep)** — 腾讯云人工智能前沿部署工程师（FDE / TCCP）开源刷题与模拟考试系统（800 题全开源 · Docker 一键部署）

## 开源协议

本项目基于 [Apache License 2.0](LICENSE) 彻底开源，属于 [corpdock-ai](https://github.com/corpdock-ai) 开源生态项目。
