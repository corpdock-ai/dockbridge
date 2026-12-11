package bridge

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/corpdock-ai/dockbridge/gateway/internal/protocol"
)

func TestStripMarkdownForWeCom(t *testing.T) {
	in := "### 排查结论\n**照片异常**：请检查 ```config``` 配置。"
	got := StripMarkdownForWeCom(in)
	want := "排查结论\n照片异常：请检查 config 配置。"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestDispatcherDedupAndWebhook(t *testing.T) {
	var hits atomic.Int32
	hook := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var m protocol.InboundMessage
		if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
			t.Errorf("decode webhook: %v", err)
		}
		hits.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer hook.Close()

	d := NewDispatcher(hook.URL, "", "", "", nil)
	msg := protocol.InboundMessage{
		MessageID: "dup-1",
		RobotID:   "android-11",
		RoomName:  "测试群",
		Spoken:    "你好",
	}

	if err := d.HandleInbound(context.Background(), msg); err != nil {
		t.Fatalf("first handle: %v", err)
	}
	if err := d.HandleInbound(context.Background(), msg); err != nil {
		t.Fatalf("second handle: %v", err)
	}
	if hits.Load() != 1 {
		t.Fatalf("expected webhook hit once due to dedup, got %d", hits.Load())
	}
}
