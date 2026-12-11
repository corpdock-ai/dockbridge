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

func TestDispatcherMergesPriorGroupImagesIntoAtMeTurn(t *testing.T) {
	var imageCount int
	var gotReply string
	mockLLM := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Messages []struct {
				Content any `json:"content"`
			} `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if len(req.Messages) >= 2 {
			if parts, ok := req.Messages[1].Content.([]any); ok {
				for _, p := range parts {
					if m, ok := p.(map[string]any); ok && m["type"] == "image_url" {
						imageCount++
					}
				}
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{"message": map[string]string{"content": "两张图片均已核对。"}},
			},
		})
	}))
	defer mockLLM.Close()

	d := NewDispatcher("", mockLLM.URL, "k", "gpt-4o-mini", func(robotID, roomName, replyText string, atList []string) error {
		gotReply = replyText
		return nil
	})

	// Turn 1 & 2: two standalone images without @me -> cached, should NOT reply yet
	_ = d.HandleInbound(context.Background(), protocol.InboundMessage{
		MessageID: "img-1", RobotID: "r1", RoomName: "华理内部工作群", RoomType: 1,
		SenderName: "方超软件2号", AtMe: false, TextType: 2, ImagesBase64: []string{"AAA="},
	})
	_ = d.HandleInbound(context.Background(), protocol.InboundMessage{
		MessageID: "img-2", RobotID: "r1", RoomName: "华理内部工作群", RoomType: 1,
		SenderName: "方超软件2号", AtMe: false, TextType: 2, ImagesBase64: []string{"BBB="},
	})
	if gotReply != "" {
		t.Fatalf("should not reply before @me, got %q", gotReply)
	}

	// Turn 3: text question with @me -> must merge prior 2 images into multimodal request
	if err := d.HandleInbound(context.Background(), protocol.InboundMessage{
		MessageID: "txt-3", RobotID: "r1", RoomName: "华理内部工作群", RoomType: 1,
		SenderName: "方超软件2号", AtMe: true, TextType: 1, Spoken: "这两张照片准吗？",
	}); err != nil {
		t.Fatalf("handle @me turn: %v", err)
	}
	if imageCount != 2 {
		t.Fatalf("expected 2 merged images sent to VLM, got %d", imageCount)
	}
	if gotReply != "两张图片均已核对。" {
		t.Fatalf("unexpected reply: %q", gotReply)
	}
}
