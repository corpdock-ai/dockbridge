package protocol

import "encoding/json"

// Envelope is the unified WebSocket frame exchanged between the Go gateway and Android devices.
type Envelope struct {
	Cmd     string          `json:"cmd"`               // ping | pong | sync_rules | exec_command | clear_queue | cancel_command | command_ack | inbound_message
	ReqID   string          `json:"req_id,omitempty"`  // unique request correlation ID (messageId)
	RobotID string          `json:"robot_id,omitempty"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

// InboundMessage is uploaded by the Android Accessibility service when a new chat message is detected.
type InboundMessage struct {
	MessageID       string   `json:"message_id"`
	RobotID         string   `json:"robot_id"`
	RoomName        string   `json:"room_name"`
	RoomType        int      `json:"room_type"` // 1=external_group, 2=internal_group, 3=direct
	SenderName      string   `json:"sender_name"`
	AtMe            bool     `json:"at_me"`
	TextType        int      `json:"text_type"` // 1=text, 2=image, 3=mixed_text_and_images
	Spoken          string   `json:"spoken"`
	ContextMessages []string `json:"context_messages,omitempty"`
	ImagesBase64    []string `json:"images_base64,omitempty"`
	TimestampMs     int64    `json:"timestamp_ms"`
}

// SendRawMessageRequest mirrors WorkTool POST /wework/sendRawMessage?robotId=...
type SendRawMessageRequest struct {
	SocketType int              `json:"socketType,omitempty"`
	List       []RawCommandItem `json:"list"`
}

// FriendInfo carries contact fields used in type=213/220/225/234/236/245 (deprecated markExtra omitted).
type FriendInfo struct {
	Phone      string   `json:"phone,omitempty"`
	Name       string   `json:"name,omitempty"`
	MarkName   string   `json:"markName,omitempty"`
	TagList    []string `json:"tagList,omitempty"`
	LeavingMsg string   `json:"leavingMsg,omitempty"`
}

// RawCommandItem represents any recommended WorkTool command item inside list[].
type RawCommandItem struct {
	Type            int         `json:"type"`
	PriorityHigh    bool        `json:"up,omitempty"`
	Priority        int         `json:"priority,omitempty"` // 0-10000, higher runs earlier
	TitleList       []string    `json:"titleList,omitempty"`
	ReceivedContent string      `json:"receivedContent,omitempty"`
	AtList          []string    `json:"atList,omitempty"`
	GroupName       string      `json:"groupName,omitempty"`
	NewGroupName    string      `json:"newGroupName,omitempty"`
	GroupRemark     string      `json:"groupRemark,omitempty"`
	GroupTemplate   string      `json:"groupTemplate,omitempty"`
	GroupAnnounce   string      `json:"groupAnnouncement,omitempty"`
	NewGroupAnn     string      `json:"newGroupAnnouncement,omitempty"`
	GroupMode       string      `json:"groupMode,omitempty"`
	SelectList      []string    `json:"selectList,omitempty"`
	RemoveList      []string    `json:"removeList,omitempty"`
	NameList        []string    `json:"nameList,omitempty"`
	ShowHistory     bool        `json:"showMessageHistory,omitempty"`
	ObjectName      string      `json:"objectName,omitempty"`
	FileURL         string      `json:"fileUrl,omitempty"`
	FileType        string      `json:"fileType,omitempty"`
	ImageBase64     string      `json:"imageBase64,omitempty"`
	ExtraText       string      `json:"extraText,omitempty"`
	OriginalContent string      `json:"originalContent,omitempty"`
	TextType        int         `json:"textType,omitempty"`
	Friend          *FriendInfo `json:"friend,omitempty"`
}

// CommandAck is returned by the Android device after executing a queued command.
type CommandAck struct {
	ReqID       string   `json:"req_id"`
	Success     bool     `json:"success"`
	ErrorCode   int      `json:"error_code,omitempty"`
	ErrorMsg    string   `json:"error_msg,omitempty"`
	LatencyMs   int64    `json:"latency_ms,omitempty"`
	SuccessList []string `json:"success_list,omitempty"`
	FailList    []string `json:"fail_list,omitempty"`
	RawMsg      string   `json:"raw_msg,omitempty"`
}

// DeprecatedCommandTypes lists WorkTool types explicitly marked deprecated or not recommended.
var DeprecatedCommandTypes = map[int]string{
	205: "type=205 (转发消息) is explicitly marked 不推荐 by WorkTool docs",
	211: "type=211 (腾讯文档/收集表) is deprecated since WeCom 4.1.32",
}

// SupportedCommandTypes enumerates all active recommended WorkTool command types.
var SupportedCommandTypes = map[int]string{
	203: "发送消息",
	206: "创建外部群",
	207: "修改群信息",
	208: "推送微盘图片",
	209: "推送微盘文件",
	213: "添加/修改好友",
	218: "推送任意图片/音视频/文件",
	219: "解散群",
	220: "从外部群添加好友",
	221: "添加待办",
	223: "切换企业",
	225: "修改群成员备注",
	226: "消息撤回",
	234: "删除联系人",
	235: "点击聊天推荐条",
	236: "删除单向微信客户",
	237: "清理企微存储空间",
	238: "批量连续文本发送",
	239: "生成客户群永久入群群活码",
	243: "通过二维码图片URL加入群聊",
	245: "修改我在外部群中的昵称",
	304: "清空客户端指令",
	305: "清除指定客户端指令",
	500: "查询设备状态",
	511: "查询会议信息",
	512: "查询群成员信息",
	513: "查询设备资源信息",
	515: "获取群名和群备注",
}
