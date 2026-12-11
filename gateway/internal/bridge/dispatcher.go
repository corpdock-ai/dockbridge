package bridge

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/corpdock-ai/dockbridge/gateway/internal/protocol"
)

// ReplyFunc delivers a generated reply back to a connected Android device.
type ReplyFunc func(robotID, roomName, replyText string, atList []string) error

// Dispatcher forwards inbound device messages to an external webhook and/or an OpenAI-compatible
// multimodal endpoint (such as CorpDock /v1/chat/completions), with bounded message deduplication.
type Dispatcher struct {
	WebhookURL    string
	OpenAIBaseURL string
	OpenAIAPIKey  string
	OpenAIModel   string
	SystemPrompt  string
	OnlyReplyAtMe bool

	Client  *http.Client
	ReplyFn ReplyFunc
	Context *RoomContextCache

	mu         sync.Mutex
	dedupCache map[string]time.Time
}

func NewDispatcher(webhookURL, openaiBaseURL, openaiKey, openaiModel string, replyFn ReplyFunc) *Dispatcher {
	if strings.TrimSpace(openaiModel) == "" {
		openaiModel = "gpt-4o-mini"
	}
	return &Dispatcher{
		WebhookURL:    strings.TrimSpace(webhookURL),
		OpenAIBaseURL: strings.TrimRight(strings.TrimSpace(openaiBaseURL), "/"),
		OpenAIAPIKey:  strings.TrimSpace(openaiKey),
		OpenAIModel:   strings.TrimSpace(openaiModel),
		SystemPrompt:  "你是一个企业微信协作群里的 AI 助手。请结合群聊上下文与用户提供的图片，用简洁、清晰、无复杂 Markdown 表格的纯文本直接回答问题。",
		OnlyReplyAtMe: true,
		Client:        &http.Client{Timeout: 60 * time.Second},
		ReplyFn:       replyFn,
		Context:       NewRoomContextCache(5*time.Minute, 12, 3),
		dedupCache:    make(map[string]time.Time),
	}
}

// IsDuplicate checks and records a message ID inside a bounded 5-minute TTL window.
func (d *Dispatcher) IsDuplicate(msgID string) bool {
	id := strings.TrimSpace(msgID)
	if id == "" {
		return false
	}
	now := time.Now()
	d.mu.Lock()
	defer d.mu.Unlock()
	if exp, ok := d.dedupCache[id]; ok && now.Before(exp) {
		return true
	}
	if len(d.dedupCache) >= 1024 {
		for k, exp := range d.dedupCache {
			if now.After(exp) {
				delete(d.dedupCache, k)
			}
		}
	}
	d.dedupCache[id] = now.Add(5 * time.Minute)
	return false
}

// HandleInbound processes an inbound message asynchronously.
func (d *Dispatcher) HandleInbound(ctx context.Context, msg protocol.InboundMessage) error {
	if d.IsDuplicate(msg.MessageID) {
		return nil
	}

	// Merge rolling 5-minute group context (e.g. images uploaded right before an @me question)
	if d.Context != nil && strings.TrimSpace(msg.RoomName) != "" {
		priorTexts, priorImgs := d.Context.Snapshot(msg.RobotID, msg.RoomName)
		if len(msg.ContextMessages) == 0 && len(priorTexts) > 0 {
			msg.ContextMessages = priorTexts
		}
		if len(priorImgs) > 0 {
			seen := make(map[string]struct{}, len(msg.ImagesBase64)+len(priorImgs))
			merged := make([]string, 0, len(priorImgs)+len(msg.ImagesBase64))
			for _, img := range append(priorImgs, msg.ImagesBase64...) {
				s := strings.TrimSpace(img)
				if s == "" {
					continue
				}
				if _, ok := seen[s]; !ok {
					seen[s] = struct{}{}
					merged = append(merged, s)
				}
			}
			msg.ImagesBase64 = merged
		}
		d.Context.Record(msg.RobotID, msg.RoomName, msg.SenderName, msg.Spoken, msg.ImagesBase64)
	}

	var firstErr error
	if d.WebhookURL != "" {
		if err := d.postWebhook(ctx, msg); err != nil {
			firstErr = err
		}
	}

	if d.OpenAIBaseURL != "" && d.ReplyFn != nil {
		if !d.OnlyReplyAtMe || msg.AtMe || msg.RoomType == 3 {
			reply, err := d.callMultimodalLLM(ctx, msg)
			if err != nil {
				if firstErr == nil {
					firstErr = err
				}
				return firstErr
			}
			clean := StripMarkdownForWeCom(reply)
			if clean != "" {
				var at []string
				if msg.RoomType != 3 && strings.TrimSpace(msg.SenderName) != "" {
					at = []string{msg.SenderName}
				}
				if err := d.ReplyFn(msg.RobotID, msg.RoomName, clean, at); err != nil && firstErr == nil {
					firstErr = err
				}
			}
		}
	}
	return firstErr
}

func (d *Dispatcher) postWebhook(ctx context.Context, msg protocol.InboundMessage) error {
	raw, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.WebhookURL, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	req.Header.Set("User-Agent", "dockbridge-gateway/0.1.0")
	resp, err := d.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("webhook HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}
	return nil
}

func (d *Dispatcher) callMultimodalLLM(ctx context.Context, msg protocol.InboundMessage) (string, error) {
	var userText strings.Builder
	if len(msg.ContextMessages) > 0 {
		userText.WriteString("【近期群聊上下文】\n")
		for _, line := range msg.ContextMessages {
			userText.WriteString("- ")
			userText.WriteString(line)
			userText.WriteString("\n")
		}
		userText.WriteString("\n")
	}
	userText.WriteString(fmt.Sprintf("【当前群聊：%s | 提问人：%s】\n%s", msg.RoomName, msg.SenderName, msg.Spoken))

	var userContent any
	if len(msg.ImagesBase64) > 0 {
		parts := make([]map[string]any, 0, len(msg.ImagesBase64)+1)
		for _, b64 := range msg.ImagesBase64 {
			imgURL := strings.TrimSpace(b64)
			if imgURL == "" {
				continue
			}
			if !strings.HasPrefix(imgURL, "data:image/") {
				imgURL = "data:image/png;base64," + imgURL
			}
			parts = append(parts, map[string]any{
				"type":      "image_url",
				"image_url": map[string]string{"url": imgURL},
			})
		}
		parts = append(parts, map[string]any{"type": "text", "text": userText.String()})
		userContent = parts
	} else {
		userContent = userText.String()
	}

	payload := map[string]any{
		"model": d.OpenAIModel,
		"messages": []map[string]any{
			{"role": "system", "content": d.SystemPrompt},
			{"role": "user", "content": userContent},
		},
		"stream": false,
	}
	raw, _ := json.Marshal(payload)

	endpoint := d.OpenAIBaseURL + "/chat/completions"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(raw))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	if d.OpenAIAPIKey != "" {
		req.Header.Set("Authorization", "Bearer "+d.OpenAIAPIKey)
	}
	resp, err := d.Client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("llm HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return "", fmt.Errorf("parse llm response: %w", err)
	}
	if len(parsed.Choices) == 0 {
		return "", fmt.Errorf("empty llm choices")
	}
	return strings.TrimSpace(parsed.Choices[0].Message.Content), nil
}

var (
	mdBoldRe    = regexp.MustCompile(`\*\*(.*?)\*\*`)
	mdHeadingRe = regexp.MustCompile(`(?m)^#{1,6}\s+`)
)

// StripMarkdownForWeCom cleans common Markdown symbols so replies look natural in external WeCom/WeChat chats.
func StripMarkdownForWeCom(s string) string {
	out := mdBoldRe.ReplaceAllString(s, "$1")
	out = mdHeadingRe.ReplaceAllString(out, "")
	out = strings.ReplaceAll(out, "```", "")
	return strings.TrimSpace(out)
}
