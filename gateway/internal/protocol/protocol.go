package protocol

import "encoding/json"

// Envelope is the unified WebSocket frame exchanged between the Go gateway and Android devices.
type Envelope struct {
	Cmd     string          `json:"cmd"`               // ping | pong | sync_rules | exec_command | command_ack | inbound_message
	ReqID   string          `json:"req_id,omitempty"`  // unique request correlation ID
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
	ImagesBase64    []string `json:"images_base64,omitempty"` // populated on-demand via Android 11+ takeScreenshot()
	TimestampMs     int64    `json:"timestamp_ms"`
}

// SendRawMessageRequest mirrors the WorkTool /wework/sendRawMessage contract for drop-in compatibility.
type SendRawMessageRequest struct {
	SocketType int              `json:"socketType,omitempty"`
	List       []RawCommandItem `json:"list"`
}

// RawCommandItem represents a single queued instruction for the Android Accessibility executor.
type RawCommandItem struct {
	Type            int      `json:"type"`                      // 203=send_text, 204=send_image
	TitleList       []string `json:"titleList"`                 // target group names or contact remarks
	ReceivedContent string   `json:"receivedContent,omitempty"` // message text
	AtList          []string `json:"atList,omitempty"`          // optional @member names
	ImageBase64     string   `json:"imageBase64,omitempty"`     // optional image payload for type=204
	ImageURL        string   `json:"imageUrl,omitempty"`        // optional remote image URL
	PriorityHigh    bool     `json:"up,omitempty"`              // jump to front of phone task queue
}

// CommandAck is returned by the Android device after executing a queued command.
type CommandAck struct {
	ReqID     string `json:"req_id"`
	Success   bool   `json:"success"`
	ErrorMsg  string `json:"error_msg,omitempty"`
	LatencyMs int64  `json:"latency_ms,omitempty"`
}
