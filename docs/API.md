# DockBridge HTTP & WorkTool-Compatible API Reference (`v0.0.14`)

Base URL: `http://<gateway-host>:8787`  
Authentication: `Authorization: Bearer <DOCKBRIDGE_AUTH_TOKEN>` (or `?token=<token>`).

---

## 1. WorkTool Recommended REST Endpoints

| Method & Path | Purpose |
| :--- | :--- |
| `POST /wework/sendRawMessage?robotId=...` | Queue 1–100 commands (`socketType: 2`, `list[]`, supports `up` & `priority 0–10000`; rejects deprecated `205`/`211` with HTTP 400) |
| `POST /wework/clearQueue?robotId=...` | Clear pending outbound queue on device |
| `GET /wework/listRawMessage?robotId=...` | List persisted outbound command history |
| `GET /robot/rawMsg/list?robotId=...&page=1&size=20&type=...` | Paginated command execution history with `resultData` |
| `GET /robot/qaLog/list?robotId=...&page=1&size=20` | Paginated inbound Q&A / `@` chat logs |
| `GET /robot/robotInfo/get?robotId=...` | Query robot configuration |
| `GET /robot/robotInfo/online?robotId=...` | Check live online status (`true`/`false`) |
| `GET /robot/robotInfo/onlineInfos?robotId=...` | Query persisted online/offline audit trail |
| `POST /robot/robotInfo/update?robotId=...` | Update `openCallback`, `replyAll`, `callbackUrl`, `encryptType`, `secretKey` |
| `POST /robot/robotInfo/callBack/bind?robotId=...` | Bind async webhook callback (`type`: `0` QR, `1` result, `5` online, `6` offline, `7` event) |
| `GET /robot/robotInfo/callBack/get?robotId=...` | List bound callbacks |
| `POST /robot/robotInfo/callBack/deleteByType?robotId=...&type=...` | Remove callback by type |
| `POST /thirdQa2` / `POST /thirdQa3` | Built-in WorkTool-compatible QA echo / silent test callbacks |

### DockBridge Native Management Endpoints
- `GET /` — Embedded live Web Console
- `GET /healthz` — Health check
- `GET /api/v1/devices` — Connected Android devices
- `GET /api/v1/commands/{reqId}` — Query single command lifecycle & `resultData`
- `GET /api/v1/messages?room=...` — Query persisted inbound `@` messages
- `POST /api/v1/rules/reload` — Hot-reload `rules/wecom-*.json` and push to all online devices

---

## 2. Supported Active WorkTool Command Types (`28` Total)

> Deprecated/not-recommended WorkTool types (`205` 转发消息, `211` 腾讯文档/收集表, `friend.markExtra`, legacy `/robot/wework/group/list`, `/robot/wework/message`, `/callBack/add|del`) are intentionally omitted/rejected.

| Type | Command | Key Payload Fields |
| :---: | :--- | :--- |
| `203` | 发送文本/@消息 | `titleList`, `receivedContent`, `atList` |
| `206` | 创建外部群 | `selectList`, `groupName`, `groupAnnouncement` |
| `207` | 修改群信息 | `groupName`, `newGroupName`, `groupRemark`, `newGroupAnnouncement`, `selectList`, `removeList` |
| `208` | 推送微盘图片 | `titleList`, `objectName` |
| `209` | 推送微盘文件 | `titleList`, `objectName` |
| `213` | 添加/修改好友 | `friend: { phone, name, markName, tagList, leavingMsg }` |
| `218` | 推送图片/音视频/文件 | `titleList`, `fileUrl` or `imageBase64`, `fileType`, `objectName`, `extraText` |
| `219` | 解散群 | `groupName` |
| `220` | 从外部群添加好友 | `groupName`, `friend.name` / `objectName` |
| `221` | 添加待办 | `receivedContent` |
| `223` | 切换企业 | `objectName` |
| `225` | 修改群成员备注 | `groupName`, `friend: { name, markName }` |
| `226` | 消息撤回 | `titleList`, `originalContent` |
| `234` | 删除联系人 | `friend.name` / `objectName` |
| `235` | 点击聊天推荐条 | `titleList`, `objectName` |
| `236` | 删除单向微信客户 | `friend.name` / `objectName` |
| `237` | 清理企微存储空间 | *(none)* |
| `238` | 批量连续文本发送 | `titleList`, `receivedContent` (JSON string array) |
| `239` | 生成客户群永久群活码 | `groupName` (returns Base64 PNG in `resultData`) |
| `243` | 通过二维码URL加入群聊 | `fileUrl` or `imageBase64` |
| `245` | 修改我在外部群中的昵称 | `groupName`, `friend.name` / `objectName` |
| `304` | 清空客户端指令 | *(none)* |
| `305` | 清除指定客户端指令 | `originalContent` (target `messageId`) |
| `500` | 查询设备状态 | *(none)* |
| `511` | 查询会议信息 | *(none)* |
| `512` | 查询群成员信息 | `groupName` |
| `513` | 查询设备资源信息 | *(none)* |
| `515` | 获取群名和群备注 | `groupName` |
