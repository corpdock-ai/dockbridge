package gateway

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"github.com/corpdock-ai/dockbridge/gateway/internal/protocol"
)

func TestAllRecommendedWorkToolRESTEndpoints(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "wt_test.db")
	srv, err := NewServer(Config{
		AuthToken: "wt-secret",
		DBPath:    dbPath,
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	var resultCbHits atomic.Int32
	var onlineCbHits atomic.Int32
	cbServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var m map[string]any
		_ = json.NewDecoder(r.Body).Decode(&m)
		if typ, ok := m["type"].(float64); ok {
			if int(typ) == 1 {
				resultCbHits.Add(1)
			} else if int(typ) == 5 {
				onlineCbHits.Add(1)
			}
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer cbServer.Close()

	doReq := func(method, path, body string) (*http.Response, map[string]any) {
		t.Helper()
		req, _ := http.NewRequest(method, ts.URL+path, bytes.NewBufferString(body))
		req.Header.Set("Authorization", "Bearer wt-secret")
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("%s %s: %v", method, path, err)
		}
		var out map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&out)
		resp.Body.Close()
		return resp, out
	}

	// 1. Update robot info (callback & encryption settings)
	resp, _ := doReq(http.MethodPost, "/robot/robotInfo/update?robotId=bot1",
		`{"openCallback":1,"replyAll":"1","callbackUrl":"http://example.com/qa","encryptType":1,"secretKey":"k1"}`)
	if resp.StatusCode != 200 {
		t.Fatalf("robotInfo/update status=%d", resp.StatusCode)
	}

	// 2. Bind callbacks (type=1 result, type=5 online)
	for _, cbType := range []int{1, 5} {
		b, _ := json.Marshal(map[string]any{"type": cbType, "callBackUrl": cbServer.URL})
		r, _ := doReq(http.MethodPost, "/robot/robotInfo/callBack/bind?robotId=bot1", string(b))
		if r.StatusCode != 200 {
			t.Fatalf("callBack/bind type=%d status=%d", cbType, r.StatusCode)
		}
	}
	_, cbList := doReq(http.MethodGet, "/robot/robotInfo/callBack/get?robotId=bot1", "")
	if arr, ok := cbList["data"].([]any); !ok || len(arr) != 2 {
		t.Fatalf("expected 2 bound callbacks, got %+v", cbList)
	}

	// 3. Online check before WS connect -> false
	_, onBefore := doReq(http.MethodGet, "/robot/robotInfo/online?robotId=bot1", "")
	if onBefore["data"] != false {
		t.Fatalf("expected offline before WS connect, got %+v", onBefore)
	}

	// 4. Connect simulated device -> triggers online log & type=5 callback
	wsURL := "ws" + strings.TrimPrefix(ts.URL, "http") + "/ws/device?robotId=bot1&token=wt-secret"
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("dial ws: %v", err)
	}
	defer conn.Close()

	_, onAfter := doReq(http.MethodGet, "/robot/robotInfo/online?robotId=bot1", "")
	if onAfter["data"] != true {
		t.Fatalf("expected online after WS connect, got %+v", onAfter)
	}
	_, info := doReq(http.MethodGet, "/robot/robotInfo/get?robotId=bot1", "")
	if m, ok := info["data"].(map[string]any); !ok || m["online"] != true || m["hasSecretKey"] != true {
		t.Fatalf("unexpected robotInfo/get: %+v", info)
	}

	// 5. Reject deprecated commands (type=205 forward & type=211 tencent doc)
	for _, depType := range []int{205, 211} {
		b, _ := json.Marshal(map[string]any{"socketType": 2, "list": []map[string]any{{"type": depType}}})
		r, _ := doReq(http.MethodPost, "/wework/sendRawMessage?robotId=bot1", string(b))
		if r.StatusCode != http.StatusBadRequest {
			t.Fatalf("expected 400 for deprecated type=%d, got %d", depType, r.StatusCode)
		}
	}

	// 6. Dispatch valid WorkTool batch (203 + 238 + 513 with priority)
	sendResp, sendOut := doReq(http.MethodPost, "/wework/sendRawMessage?robotId=bot1",
		`{"socketType":2,"list":[{"type":203,"titleList":["1群"],"receivedContent":"hello","priority":100,"up":true},{"type":513}]}`)
	if sendResp.StatusCode != 200 {
		t.Fatalf("sendRawMessage status=%d out=%+v", sendResp.StatusCode, sendOut)
	}
	msgID, _ := sendOut["data"].(string)
	if msgID == "" {
		t.Fatalf("expected data=messageId in response, got %+v", sendOut)
	}

	// Read exec_command on device and send back command_ack -> triggers type=1 callback
	_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	var cmdEnv protocol.Envelope
	if err := conn.ReadJSON(&cmdEnv); err != nil || cmdEnv.Cmd != "exec_command" {
		t.Fatalf("read exec_command failed: %+v err=%v", cmdEnv, err)
	}
	ackPayload, _ := json.Marshal(protocol.CommandAck{ReqID: msgID, Success: true, LatencyMs: 180})
	_ = conn.WriteJSON(protocol.Envelope{Cmd: "command_ack", ReqID: msgID, RobotID: "bot1", Payload: ackPayload})
	time.Sleep(150 * time.Millisecond)

	// 7. Query history endpoints: listRawMessage, rawMsg/list, onlineInfos, qaLog/list
	for _, ep := range []string{
		"/wework/listRawMessage?robotId=bot1&messageId=" + msgID,
		"/robot/rawMsg/list?robotId=bot1&type=203",
		"/robot/robotInfo/onlineInfos?robotId=bot1",
		"/robot/qaLog/list?robotId=bot1",
	} {
		r, out := doReq(http.MethodGet, ep, "")
		if r.StatusCode != 200 || out["code"] != float64(200) {
			t.Fatalf("endpoint %s failed: status=%d out=%+v", ep, r.StatusCode, out)
		}
	}

	if onlineCbHits.Load() < 1 || resultCbHits.Load() < 1 {
		t.Fatalf("expected online & result callbacks fired, got online=%d result=%d", onlineCbHits.Load(), resultCbHits.Load())
	}

	// 8. Delete callback by type
	rDel, _ := doReq(http.MethodPost, "/robot/robotInfo/callBack/deleteByType?robotId=bot1", `{"type":1}`)
	if rDel.StatusCode != 200 {
		t.Fatalf("deleteByType status=%d", rDel.StatusCode)
	}

	// 9. Built-in QA Demo endpoints (/thirdQa2 echo, /thirdQa3 silent)
	r2, out2 := doReq(http.MethodPost, "/thirdQa2", `{"spoken":"ping"}`)
	if r2.StatusCode != 200 || out2["code"] != float64(0) {
		t.Fatalf("thirdQa2 failed: %+v", out2)
	}
	r3, out3 := doReq(http.MethodPost, "/thirdQa3", `{"spoken":"ping"}`)
	if r3.StatusCode != 200 || out3["code"] != float64(0) {
		t.Fatalf("thirdQa3 failed: %+v", out3)
	}
}
