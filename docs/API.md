# DockBridge API 参考文档

所有业务接口均由 Go 自托管网关提供（默认监听 `:8787`）。若设置了环境变量 `DOCKBRIDGE_AUTH_TOKEN`，调用 REST API 时需携带：

```http
Authorization: Bearer <DOCKBRIDGE_AUTH_TOKEN>
```

（或通过 Query 参数 `?token=<DOCKBRIDGE_AUTH_TOKEN>` 传入）。

## 1. 控制台与健康检查

- `GET /`：打开内置单页 Web 控制台（查看在线设备、指令回执、热重载规则、快速发测试消息）。
- `GET /healthz`：无需鉴权，返回网关健康状态及当前在线设备数。

## 2. 兼容 WorkTool 主动发消息

- `POST /wework/sendRawMessage?robotId=<robotId>`（别名：`POST /api/v1/send`）

```json
{
  "socketType": 2,
  "list": [
    {
      "type": 203,
      "titleList": ["华理内部工作群"],
      "receivedContent": "你好，这是通过 DockBridge 发送的回复。",
      "atList": ["方超软件2号"],
      "up": true
    }
  ]
}
```

| `type` 值 | 能力说明 | 当前状态 |
| :--- | :--- | :--- |
| `203` | 发送文本消息（支持 `atList` 群内 `@` 成员、`up: true` 优先插队） | **v0.0.1+ 已支持** |
| `500` | 查询设备在线状态、当前规则版本与已注册指令列表 | **v0.0.2+ 已支持** |
| `204` | 发送图片/文件（剪贴板或相册） | 规划中（V2 插件） |

## 3. 远程清空队列与回执追踪

- `POST /wework/clearQueue?robotId=<robotId>`：清空指定安卓机上积压的待执行队列。
- `GET /api/v1/commands`：查询最近 50 条指令执行记录（按更新时间倒序）。
- `GET /api/v1/commands/{reqId}`：查询单条指令状态（`queued` / `succeeded` / `failed`）与手机端执行耗时。

## 4. 设备与外置规则热更新

- `GET /api/v1/devices`：列出所有在线安卓手机及其最近心跳时间。
- `GET /api/v1/rules`：查看网关当前加载的外置控件规则 JSON。
- `POST /api/v1/rules/reload`：重新读取磁盘上的 `rules/*.json` 并通过 WebSocket 实时广播给所有在线手机（免重启网关、免重装 APK）。

## 5. 手机端 WebSocket 协议（`/ws/device`）

连接地址：`ws://<gateway-host>:8787/ws/device?robotId=<id>&token=<token>`

| 方向 | `cmd` | 用途 |
| :--- | :--- | :--- |
| 网关 → 手机 | `sync_rules` | 连接成功或触发 `/api/v1/rules/reload` 时热下发 JSON 规则 |
| 网关 → 手机 | `exec_command` | 下发指令列表，手机进入单线程协程队列执行 |
| 网关 → 手机 | `clear_queue` | 远程清空手机待执行队列 |
| 手机 → 网关 | `inbound_message` | 上报捕获的群聊/单聊文字及按需截取的 `images_base64` |
| 手机 → 网关 | `command_ack` | 上报某条 `req_id` 的执行成败与耗时 |
| 双向 | `ping` / `pong` | 30 秒心跳保活 |
