package gateway

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"github.com/corpdock-ai/dockbridge/gateway/internal/protocol"
)

func TestGatewayEndToEndSendAndMultimodalReply(t *testing.T) {
	// 1. Mock CorpDock / OpenAI multimodal endpoint
	var gotImagePart bool
	mockLLM := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		raw, _ := json.Marshal(body)
		if strings.Contains(string(raw), "data:image/png;base64,iVBOR") {
			gotImagePart = true
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{"message": map[string]string{"content": "**结论**：照片清晰，已核验。"}},
			},
		})
	}))
	defer mockLLM.Close()

	// 2. Write a temporary rules JSON file
	tmpDir := t.TempDir()
	rulesPath := filepath.Join(tmpDir, "rules.json")
	if err := os.WriteFile(rulesPath, []byte(`{"schema_version":1,"rule_version":"test-1"}`), 0o600); err != nil {
		t.Fatalf("write rules: %v", err)
	}

	srv, err := NewServer(Config{
		AuthToken:     "secret-tok",
		RulesPath:     rulesPath,
		OpenAIBaseURL: mockLLM.URL,
		OpenAIAPIKey:  "cd_sk_test",
		OpenAIModel:   "gpt-4o-mini",
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	// 3. Unauthorized REST call must be rejected
	resUnauth, err := http.Get(ts.URL + "/api/v1/devices")
	if err != nil {
		t.Fatalf("get unauth: %v", err)
	}
	resUnauth.Body.Close()
	if resUnauth.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resUnauth.StatusCode)
	}

	// 4. Connect simulated Android device via WebSocket
	wsURL := "ws" + strings.TrimPrefix(ts.URL, "http") + "/ws/device?robotId=vivo-11&token=secret-tok"
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("dial ws: %v", err)
	}
	defer conn.Close()

	// Should immediately receive sync_rules
	_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	var rulesEnv protocol.Envelope
	if err := conn.ReadJSON(&rulesEnv); err != nil {
		t.Fatalf("read sync_rules: %v", err)
	}
	if rulesEnv.Cmd != "sync_rules" {
		t.Fatalf("expected sync_rules, got %q", rulesEnv.Cmd)
	}

	// 5. Call WorkTool-compatible POST /wework/sendRawMessage
	sendBody := `{"socketType":2,"list":[{"type":203,"titleList":["测试外部群"],"receivedContent":"主动推送测试"}]}`
	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/wework/sendRawMessage?robotId=vivo-11", bytes.NewBufferString(sendBody))
	req.Header.Set("Authorization", "Bearer secret-tok")
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("sendRawMessage: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	var cmdEnv protocol.Envelope
	if err := conn.ReadJSON(&cmdEnv); err != nil {
		t.Fatalf("read exec_command: %v", err)
	}
	if cmdEnv.Cmd != "exec_command" {
		t.Fatalf("expected exec_command, got %q", cmdEnv.Cmd)
	}

	// Simulate device command_ack and verify GET /api/v1/commands/{reqId}
	ackPayload, _ := json.Marshal(protocol.CommandAck{ReqID: cmdEnv.ReqID, Success: true, LatencyMs: 420})
	if err := conn.WriteJSON(protocol.Envelope{Cmd: "command_ack", ReqID: cmdEnv.ReqID, RobotID: "vivo-11", Payload: ackPayload}); err != nil {
		t.Fatalf("write command_ack: %v", err)
	}
	time.Sleep(50 * time.Millisecond)
	cmdCheckReq, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/v1/commands/"+cmdEnv.ReqID, nil)
	cmdCheckReq.Header.Set("Authorization", "Bearer secret-tok")
	cmdCheckResp, err := http.DefaultClient.Do(cmdCheckReq)
	if err != nil {
		t.Fatalf("get command status: %v", err)
	}
	var cmdCheckBody struct {
		Command CommandRecord `json:"command"`
	}
	_ = json.NewDecoder(cmdCheckResp.Body).Decode(&cmdCheckBody)
	cmdCheckResp.Body.Close()
	if cmdCheckBody.Command.Status != "succeeded" || cmdCheckBody.Command.LatencyMs != 420 {
		t.Fatalf("expected succeeded ack with latency 420, got %+v", cmdCheckBody.Command)
	}

	// Test live rule hot-reload broadcast
	reloadReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/v1/rules/reload", nil)
	reloadReq.Header.Set("Authorization", "Bearer secret-tok")
	reloadResp, err := http.DefaultClient.Do(reloadReq)
	if err != nil {
		t.Fatalf("reload rules: %v", err)
	}
	reloadResp.Body.Close()
	if reloadResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on reload rules, got %d", reloadResp.StatusCode)
	}
	var reloadedEnv protocol.Envelope
	if err := conn.ReadJSON(&reloadedEnv); err != nil || reloadedEnv.Cmd != "sync_rules" {
		t.Fatalf("expected broadcast sync_rules, got %+v err=%v", reloadedEnv, err)
	}

	// 6. Simulate Android uploading an @me external group message with on-demand Base64 screenshot
	inboundPayload, _ := json.Marshal(protocol.InboundMessage{
		MessageID:    "msg-001",
		RobotID:      "vivo-11",
		RoomName:     "华理内部工作群",
		RoomType:     1,
		SenderName:   "方超软件2号",
		AtMe:         true,
		TextType:     3,
		Spoken:       "这个照片是不经过平台了是吧？",
		ImagesBase64: []string{"iVBORw0KGgo="},
		TimestampMs:  time.Now().UnixMilli(),
	})
	if err := conn.WriteJSON(protocol.Envelope{
		Cmd:     "inbound_message",
		ReqID:   "in-1",
		RobotID: "vivo-11",
		Payload: inboundPayload,
	}); err != nil {
		t.Fatalf("write inbound_message: %v", err)
	}

	// Gateway should call multimodal mock LLM and push cleaned reply back to device
	_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	var replyEnv protocol.Envelope
	if err := conn.ReadJSON(&replyEnv); err != nil {
		t.Fatalf("read auto reply exec_command: %v", err)
	}
	if replyEnv.Cmd != "exec_command" {
		t.Fatalf("expected exec_command auto reply, got %q", replyEnv.Cmd)
	}
	var cmds []protocol.RawCommandItem
	if err := json.Unmarshal(replyEnv.Payload, &cmds); err != nil || len(cmds) != 1 {
		t.Fatalf("unexpected reply payload: %s", string(replyEnv.Payload))
	}
	if cmds[0].ReceivedContent != "结论：照片清晰，已核验。" {
		t.Fatalf("expected stripped markdown reply, got %q", cmds[0].ReceivedContent)
	}
	if !gotImagePart {
		t.Fatalf("expected multimodal image_url payload to be sent to LLM")
	}
}
