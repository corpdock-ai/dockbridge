package store

import "time"

// CommandRecord persists outbound command execution lifecycle.
type CommandRecord struct {
	ReqID      string    `json:"messageId"`
	RobotID    string    `json:"robotId"`
	CmdType    int       `json:"type"`
	Status     string    `json:"status"`
	ErrorMsg   string    `json:"errorReason,omitempty"`
	ResultData string    `json:"resultData,omitempty"`
	LatencyMs  int64     `json:"timeCost,omitempty"`
	Payload    string    `json:"rawMsg,omitempty"`
	CreatedAt  time.Time `json:"createTime"`
	UpdatedAt  time.Time `json:"updateTime"`
}

// InboundRecord persists received chat messages for full audit & replay.
type InboundRecord struct {
	MessageID       string    `json:"messageId"`
	RobotID         string    `json:"robotId"`
	RoomName        string    `json:"groupName"`
	SenderName      string    `json:"receivedName,omitempty"`
	AtMe            bool      `json:"atMe"`
	Spoken          string    `json:"spoken"`
	ContextMessages []string  `json:"contextMessages,omitempty"`
	ImageCount      int       `json:"imageCount"`
	ReceivedAt      time.Time `json:"createTime"`
}

// RobotConfig stores WorkTool-compatible per-robot settings.
type RobotConfig struct {
	RobotID      string    `json:"robotId"`
	OpenCallback int       `json:"openCallback"` // 0 or 1
	ReplyAll     string    `json:"replyAll"`     // "0" or "1"
	CallbackURL  string    `json:"callbackUrl,omitempty"`
	EncryptType  int       `json:"encryptType"` // 0=plain, 1=AES
	SecretKey    string    `json:"secretKey,omitempty"`
	UpdatedAt    time.Time `json:"updateTime"`
}

// CallbackBinding stores WorkTool callback URL bindings by type (0=qrcode, 1=result, 5=online, 6=offline, 7=event).
type CallbackBinding struct {
	RobotID     string    `json:"robotId"`
	Type        int       `json:"type"`
	CallBackURL string    `json:"callBackUrl"`
	UpdatedAt   time.Time `json:"updateTime"`
}

// OnlineLog records robot connect/disconnect history.
type OnlineLog struct {
	ID         int64     `json:"id"`
	RobotID    string    `json:"robotId"`
	Event      string    `json:"event"` // online | offline
	RemoteAddr string    `json:"remoteAddr,omitempty"`
	CreatedAt  time.Time `json:"createTime"`
}

// RoomGroup represents a business domain / project group that governs routing & broadcast policies for multiple WeCom rooms.
type RoomGroup struct {
	ID              string    `json:"id"`
	Name            string    `json:"name"`
	Description     string    `json:"description,omitempty"`
	Color           string    `json:"color,omitempty"`
	AgentName       string    `json:"agentName,omitempty"`       // e.g. "CorpDock 工地巡检助手"
	AgentWebhookURL string    `json:"agentWebhookUrl,omitempty"` // optional override webhook for this group
	ReplyMode       string    `json:"replyMode"`                 // at_only | auto_all | archive_only | disabled
	SystemPrompt    string    `json:"systemPrompt,omitempty"`
	RoomCount       int       `json:"roomCount"`
	CreatedAt       time.Time `json:"createTime"`
	UpdatedAt       time.Time `json:"updateTime"`
}

// Room represents a managed WeCom chat room (external group, internal group, or direct chat) with members & routing state.
type Room struct {
	ID            string    `json:"id"`
	RobotID       string    `json:"robotId"`
	RoomName      string    `json:"roomName"`
	RoomType      string    `json:"roomType"` // external_group | internal_group | direct
	GroupID       string    `json:"groupId,omitempty"`
	GroupName     string    `json:"groupName,omitempty"`
	Remark        string    `json:"remark,omitempty"`
	MemberCount   int       `json:"memberCount"`
	Members       []string  `json:"members,omitempty"`
	QRBase64      string    `json:"qrBase64,omitempty"`
	AIEnabled     bool      `json:"aiEnabled"`
	Muted         bool      `json:"muted"`
	LastMessage   string    `json:"lastMessage,omitempty"`
	LastMessageAt time.Time `json:"lastMessageAt,omitempty"`
	CreatedAt     time.Time `json:"createTime"`
	UpdatedAt     time.Time `json:"updateTime"`
}

// ChatMessage is the unified bidirectional chat timeline item (both inbound WeCom messages and outbound bot/console/CorpDock replies).
type ChatMessage struct {
	ID           string    `json:"id"`
	RoomID       string    `json:"roomId"`
	RobotID      string    `json:"robotId"`
	RoomName     string    `json:"roomName"`
	Direction    string    `json:"direction"` // inbound | outbound
	SenderName   string    `json:"senderName,omitempty"`
	MsgType      string    `json:"msgType"` // text | image | file | system | recalled
	Content      string    `json:"content"`
	MediaURL     string    `json:"mediaUrl,omitempty"`
	AtList       []string  `json:"atList,omitempty"`
	Context      []string  `json:"contextMessages,omitempty"`
	Source       string    `json:"source"` // wecom | console | corpdock | api
	CommandReqID string    `json:"commandReqId,omitempty"`
	Status       string    `json:"status"` // received | queued | sent | failed | recalled
	CreatedAt    time.Time `json:"createTime"`
}

// Contact represents a harvested or managed WeCom/WeChat contact in the CRM directory.
type Contact struct {
	ID        string    `json:"id"`
	RobotID   string    `json:"robotId"`
	Name      string    `json:"name"`
	Remark    string    `json:"remark,omitempty"`
	Phone     string    `json:"phone,omitempty"`
	Tags      []string  `json:"tags,omitempty"`
	Rooms     []string  `json:"rooms,omitempty"`
	Source    string    `json:"source,omitempty"` // group_sync | inbound | manual | corpdock
	CreatedAt time.Time `json:"createTime"`
	UpdatedAt time.Time `json:"updateTime"`
}

// TypeStat aggregates command counts by WorkTool command type.
type TypeStat struct {
	Type      int `json:"type"`
	Total     int `json:"total"`
	Succeeded int `json:"succeeded"`
	Failed    int `json:"failed"`
}

// DashboardStats summarizes persisted gateway activity for the React Console.
type DashboardStats struct {
	DBDriver          string     `json:"dbDriver"`
	TotalCommands     int        `json:"totalCommands"`
	SucceededCommands int        `json:"succeededCommands"`
	FailedCommands    int        `json:"failedCommands"`
	QueuedCommands    int        `json:"queuedCommands"`
	TotalInbounds     int        `json:"totalInbounds"`
	TotalGroups       int        `json:"totalGroups"`
	TotalRooms        int        `json:"totalRooms"`
	TotalChatMessages int        `json:"totalChatMessages"`
	TotalContacts     int        `json:"totalContacts"`
	AvgLatencyMs      int64      `json:"avgLatencyMs"`
	TypeBreakdown     []TypeStat `json:"typeBreakdown"`
	KnownRobots       []string   `json:"knownRobots"`
}

// Store abstracts persistence across PostgreSQL (recommended production) and SQLite (lightweight dev/test).
type Store interface {
	Driver() string

	// Commands & WorkTool logs
	SaveCommand(rec CommandRecord) error
	UpdateCommandAck(reqID string, ok bool, errMsg string, latencyMs int64, resultData string) error
	GetCommand(reqID string) (*CommandRecord, bool, error)
	ListCommands(robotID, msgID string, cmdType, page, size int) ([]CommandRecord, error)
	SaveInbound(rec InboundRecord) error
	ListInbounds(robotID, roomFilter string, page, size int) ([]InboundRecord, error)

	// Robot configs & callbacks
	GetRobotConfig(robotID string) (*RobotConfig, error)
	UpsertRobotConfig(cfg RobotConfig) error
	BindCallback(robotID string, cbType int, url string) error
	ListCallbacks(robotID string) ([]CallbackBinding, error)
	DeleteCallbackByType(robotID string, cbType int) error
	RecordOnlineEvent(robotID, event, remoteAddr string) error
	ListOnlineLogs(robotID, datePrefix string, limit int) ([]OnlineLog, error)

	// Business Groups (业务分组)
	UpsertRoomGroup(g RoomGroup) (*RoomGroup, error)
	GetRoomGroup(id string) (*RoomGroup, bool, error)
	ListRoomGroups() ([]RoomGroup, error)
	DeleteRoomGroup(id string) error

	// Rooms Asset Center (群聊资产)
	UpsertRoom(r Room) (*Room, error)
	GetRoom(id string) (*Room, bool, error)
	FindRoomByName(robotID, roomName string) (*Room, bool, error)
	ListRooms(robotID, groupID, search string) ([]Room, error)
	DeleteRoom(id string) error

	// Unified Bidirectional Chat Timeline (双向聊天记录)
	SaveChatMessage(m ChatMessage) error
	UpdateChatMessageStatusByReqID(reqID, status string) error
	ListChatMessages(roomID, robotID, roomName string, limit int) ([]ChatMessage, error)

	// Contacts CRM (联系人档案)
	UpsertContact(c Contact) (*Contact, error)
	ListContacts(robotID, search, tag string) ([]Contact, error)
	DeleteContact(id string) error

	GetDashboardStats() (*DashboardStats, error)
	Close() error
}
