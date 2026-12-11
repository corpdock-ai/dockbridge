package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/corpdock-ai/dockbridge/gateway/internal/protocol"
	"github.com/corpdock-ai/dockbridge/gateway/internal/store"
)

// registerWorkToolRoutes mounts all recommended (non-deprecated) WorkTool Apifox endpoints.
func (s *Server) registerWorkToolRoutes(mux *http.ServeMux) {
	// Robot Info & Status
	mux.HandleFunc("GET /robot/robotInfo/get", s.withAuth(s.handleRobotInfoGet))
	mux.HandleFunc("GET /robot/robotInfo/online", s.withAuth(s.handleRobotOnline))
	mux.HandleFunc("GET /robot/robotInfo/onlineInfos", s.withAuth(s.handleRobotOnlineInfos))
	mux.HandleFunc("POST /robot/robotInfo/update", s.withAuth(s.handleRobotInfoUpdate))

	// Callback Config (recommended v2 endpoints; deprecated /add & /del intentionally omitted)
	mux.HandleFunc("POST /robot/robotInfo/callBack/bind", s.withAuth(s.handleCallbackBind))
	mux.HandleFunc("GET /robot/robotInfo/callBack/get", s.withAuth(s.handleCallbackGet))
	mux.HandleFunc("POST /robot/robotInfo/callBack/deleteByType", s.withAuth(s.handleCallbackDeleteByType))

	// History & Execution Logs (deprecated /robot/wework/message & /group/list intentionally omitted)
	mux.HandleFunc("GET /wework/listRawMessage", s.withAuth(s.handleListRawMessage))
	mux.HandleFunc("GET /robot/rawMsg/list", s.withAuth(s.handleRawMsgList))
	mux.HandleFunc("GET /robot/qaLog/list", s.withAuth(s.handleQALogList))

	// Built-in QA Webhook Demo endpoints
	mux.HandleFunc("POST /thirdQa2", s.handleThirdQA2Echo)
	mux.HandleFunc("POST /thirdQa3", s.handleThirdQA3Silent)
}

func queryRobotID(r *http.Request) string {
	id := strings.TrimSpace(r.URL.Query().Get("robotId"))
	if id == "" {
		id = strings.TrimSpace(r.URL.Query().Get("robot_id"))
	}
	return id
}

func parsePageSize(r *http.Request) (int, int) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	size, _ := strconv.Atoi(r.URL.Query().Get("size"))
	if size <= 0 || size > 200 {
		size = 20
	}
	return page, size
}

func (s *Server) handleRobotInfoGet(w http.ResponseWriter, r *http.Request) {
	robotID := queryRobotID(r)
	if robotID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": 400, "message": "missing robotId"})
		return
	}
	s.mu.RLock()
	dev, online := s.devices[robotID]
	s.mu.RUnlock()

	var cfg *store.RobotConfig
	if s.db != nil {
		cfg, _ = s.db.GetRobotConfig(robotID)
	}
	if cfg == nil {
		cfg = &store.RobotConfig{RobotID: robotID, ReplyAll: "0"}
	}
	data := map[string]any{
		"robotId":      robotID,
		"online":       online,
		"openCallback": cfg.OpenCallback,
		"replyAll":     cfg.ReplyAll,
		"callbackUrl":  cfg.CallbackURL,
		"encryptType":  cfg.EncryptType,
		"hasSecretKey": cfg.SecretKey != "",
	}
	if online && dev != nil {
		data["remoteAddr"] = dev.remoteAddr
		data["connectedAt"] = dev.connectedAt
		data["lastSeenAt"] = dev.lastSeenAt
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": 200, "message": "success", "data": data})
}

func (s *Server) handleRobotOnline(w http.ResponseWriter, r *http.Request) {
	robotID := queryRobotID(r)
	if robotID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": 400, "message": "missing robotId"})
		return
	}
	s.mu.RLock()
	_, online := s.devices[robotID]
	s.mu.RUnlock()
	writeJSON(w, http.StatusOK, map[string]any{"code": 200, "message": "success", "data": online})
}

func (s *Server) handleRobotOnlineInfos(w http.ResponseWriter, r *http.Request) {
	robotID := queryRobotID(r)
	if robotID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": 400, "message": "missing robotId"})
		return
	}
	dateFilter := strings.TrimSpace(r.URL.Query().Get("date"))
	var logs []store.OnlineLog
	if s.db != nil {
		logs, _ = s.db.ListOnlineLogs(robotID, dateFilter, 50)
	}
	if logs == nil {
		logs = []store.OnlineLog{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": 200, "message": "success", "data": logs})
}

func (s *Server) handleRobotInfoUpdate(w http.ResponseWriter, r *http.Request) {
	robotID := queryRobotID(r)
	if robotID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": 400, "message": "missing robotId"})
		return
	}
	var body struct {
		OpenCallback *int    `json:"openCallback"`
		ReplyAll     *string `json:"replyAll"`
		CallbackURL  *string `json:"callbackUrl"`
		EncryptType  *int    `json:"encryptType"`
		SecretKey    *string `json:"secretKey"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": 400, "message": "invalid JSON: " + err.Error()})
		return
	}
	var cfg *store.RobotConfig
	if s.db != nil {
		cfg, _ = s.db.GetRobotConfig(robotID)
	}
	if cfg == nil {
		cfg = &store.RobotConfig{RobotID: robotID, ReplyAll: "0"}
	}
	if body.OpenCallback != nil {
		cfg.OpenCallback = *body.OpenCallback
	}
	if body.ReplyAll != nil {
		cfg.ReplyAll = *body.ReplyAll
	}
	if body.CallbackURL != nil {
		cfg.CallbackURL = strings.TrimSpace(*body.CallbackURL)
	}
	if body.EncryptType != nil {
		cfg.EncryptType = *body.EncryptType
	}
	if body.SecretKey != nil {
		cfg.SecretKey = strings.TrimSpace(*body.SecretKey)
	}
	if s.db != nil {
		if err := s.db.UpsertRobotConfig(*cfg); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"code": 500, "message": err.Error()})
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": 200, "message": "success", "data": cfg})
}

func (s *Server) handleCallbackBind(w http.ResponseWriter, r *http.Request) {
	robotID := queryRobotID(r)
	if robotID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": 400, "message": "missing robotId"})
		return
	}
	var body struct {
		Type        *int   `json:"type"`
		CallBackURL string `json:"callBackUrl"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": 400, "message": "invalid JSON: " + err.Error()})
		return
	}
	if body.Type == nil || strings.TrimSpace(body.CallBackURL) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": 400, "message": "type and callBackUrl are required"})
		return
	}
	switch *body.Type {
	case 0, 1, 5, 6, 7:
	default:
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": 400, "message": "type must be one of 0(qrcode), 1(result), 5(online), 6(offline), 7(event)"})
		return
	}
	if s.db != nil {
		if err := s.db.BindCallback(robotID, *body.Type, body.CallBackURL); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"code": 500, "message": err.Error()})
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": 200, "message": "success", "data": map[string]any{"robotId": robotID, "type": *body.Type, "callBackUrl": body.CallBackURL}})
}

func (s *Server) handleCallbackGet(w http.ResponseWriter, r *http.Request) {
	robotID := queryRobotID(r)
	if robotID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": 400, "message": "missing robotId"})
		return
	}
	var list []store.CallbackBinding
	if s.db != nil {
		list, _ = s.db.ListCallbacks(robotID)
	}
	if list == nil {
		list = []store.CallbackBinding{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": 200, "message": "success", "data": list})
}

func (s *Server) handleCallbackDeleteByType(w http.ResponseWriter, r *http.Request) {
	robotID := queryRobotID(r)
	if robotID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": 400, "message": "missing robotId"})
		return
	}
	var body struct {
		Type *int `json:"type"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err != nil || body.Type == nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": 400, "message": "type is required"})
		return
	}
	if s.db != nil {
		if err := s.db.DeleteCallbackByType(robotID, *body.Type); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"code": 500, "message": err.Error()})
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": 200, "message": "success"})
}

func (s *Server) handleListRawMessage(w http.ResponseWriter, r *http.Request) {
	robotID := queryRobotID(r)
	if robotID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": 400, "message": "missing robotId"})
		return
	}
	msgID := strings.TrimSpace(r.URL.Query().Get("messageId"))
	page, size := parsePageSize(r)
	var list []store.CommandRecord
	if s.db != nil {
		list, _ = s.db.ListCommands(robotID, msgID, 0, page, size)
	}
	if list == nil {
		list = []store.CommandRecord{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": 200, "message": "success", "data": map[string]any{"list": list, "page": page, "size": size}})
}

func (s *Server) handleRawMsgList(w http.ResponseWriter, r *http.Request) {
	robotID := queryRobotID(r)
	if robotID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": 400, "message": "missing robotId"})
		return
	}
	msgID := strings.TrimSpace(r.URL.Query().Get("messageId"))
	cmdType, _ := strconv.Atoi(r.URL.Query().Get("type"))
	page, size := parsePageSize(r)
	var list []store.CommandRecord
	if s.db != nil {
		list, _ = s.db.ListCommands(robotID, msgID, cmdType, page, size)
	}
	if list == nil {
		list = []store.CommandRecord{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": 200, "message": "success", "data": map[string]any{"list": list, "page": page, "size": size}})
}

func (s *Server) handleQALogList(w http.ResponseWriter, r *http.Request) {
	robotID := queryRobotID(r)
	if robotID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": 400, "message": "missing robotId"})
		return
	}
	name := strings.TrimSpace(r.URL.Query().Get("name"))
	page, size := parsePageSize(r)
	var list []store.InboundRecord
	if s.db != nil {
		list, _ = s.db.ListInbounds(robotID, name, page, size)
	}
	if list == nil {
		list = []store.InboundRecord{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": 200, "message": "success", "data": map[string]any{"list": list, "page": page, "size": size}})
}

func (s *Server) handleThirdQA2Echo(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Spoken string `json:"spoken"`
	}
	_ = json.NewDecoder(io.LimitReader(r.Body, 2<<20)).Decode(&body)
	writeJSON(w, http.StatusOK, map[string]any{
		"code":    0,
		"message": "success",
		"data": map[string]any{
			"type": 5000,
			"info": map[string]string{"text": body.Spoken},
		},
	})
}

func (s *Server) handleThirdQA3Silent(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"code":    0,
		"message": "success",
		"data": map[string]any{
			"type": 5000,
			"info": map[string]string{"text": ""},
		},
	})
}

// notifyBoundCallback asynchronously POSTs a WorkTool-standard callback event if the robot has bound that cbType.
func (s *Server) notifyBoundCallback(robotID string, cbType int, payload map[string]any) {
	if s.db == nil {
		return
	}
	cbs, err := s.db.ListCallbacks(robotID)
	if err != nil {
		return
	}
	var targetURL string
	for _, cb := range cbs {
		if cb.Type == cbType {
			targetURL = cb.CallBackURL
			break
		}
	}
	if targetURL == "" {
		return
	}
	raw, _ := json.Marshal(payload)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, targetURL, bytes.NewReader(raw))
		if err != nil {
			return
		}
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			log.Printf("[dockbridge] callback type=%d robot=%s failed: %v", cbType, robotID, err)
			return
		}
		_ = resp.Body.Close()
	}()
}

// validateRawCommands validates batch size, rejects deprecated/not-recommended WorkTool types, and verifies required fields.
func validateRawCommands(items []protocol.RawCommandItem) error {
	if len(items) == 0 {
		return fmt.Errorf("command list cannot be empty")
	}
	if len(items) > 100 {
		return fmt.Errorf("batch size %d exceeds WorkTool limit of 100", len(items))
	}
	for i, it := range items {
		if reason, dep := protocol.DeprecatedCommandTypes[it.Type]; dep {
			return fmt.Errorf("list[%d]: %s", i, reason)
		}
		if _, ok := protocol.SupportedCommandTypes[it.Type]; !ok {
			return fmt.Errorf("list[%d]: unsupported command type=%d", i, it.Type)
		}
		if it.Priority < 0 || it.Priority > 10000 {
			return fmt.Errorf("list[%d]: priority must be between 0 and 10000", i)
		}
	}
	return nil
}
