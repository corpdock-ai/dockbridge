package gateway

import (
	"bytes"
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"

	"github.com/corpdock-ai/dockbridge/gateway/internal/bridge"
	"github.com/corpdock-ai/dockbridge/gateway/internal/protocol"
	"github.com/corpdock-ai/dockbridge/gateway/internal/store"
)

//go:embed console.html
var consoleHTML []byte

// DeviceInfo exposes online status for a connected Android device.
type DeviceInfo struct {
	RobotID     string    `json:"robot_id"`
	RemoteAddr  string    `json:"remote_addr"`
	ConnectedAt time.Time `json:"connected_at"`
	LastSeenAt  time.Time `json:"last_seen_at"`
}

// CommandRecord tracks the lifecycle of an outbound command pushed to an Android device.
type CommandRecord struct {
	ReqID      string    `json:"req_id"`
	RobotID    string    `json:"robot_id"`
	Status     string    `json:"status"` // queued | succeeded | failed
	ErrorMsg   string    `json:"error_msg,omitempty"`
	ResultData string    `json:"result_data,omitempty"`
	LatencyMs  int64     `json:"latency_ms,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// InboundSummary is a lightweight record exposed via GET /api/v1/messages (omitting huge Base64 blobs).
type InboundSummary struct {
	MessageID       string    `json:"message_id"`
	RobotID         string    `json:"robot_id"`
	RoomName        string    `json:"room_name"`
	SenderName      string    `json:"sender_name,omitempty"`
	AtMe            bool      `json:"at_me"`
	Spoken          string    `json:"spoken"`
	ContextMessages []string  `json:"context_messages,omitempty"`
	ImageCount      int       `json:"image_count"`
	ReceivedAt      time.Time `json:"received_at"`
}

type deviceConn struct {
	robotID     string
	remoteAddr  string
	connectedAt time.Time
	lastSeenAt  time.Time
	conn        *websocket.Conn
	writeMu     sync.Mutex
}

func (d *deviceConn) sendJSON(v any) error {
	d.writeMu.Lock()
	defer d.writeMu.Unlock()
	_ = d.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	return d.conn.WriteJSON(v)
}

// Config configures the DockBridge Go gateway.
type Config struct {
	Addr          string
	AuthToken     string
	RulesPath     string
	DSN           string // PostgreSQL DSN (postgres://...) or SQLite path; falls back to DBPath
	DBPath        string
	WebDir        string
	WebhookURL    string
	OpenAIBaseURL string
	OpenAIAPIKey  string
	OpenAIModel   string
}

// Server hosts the WebSocket device hub and WorkTool-compatible REST API.
type Server struct {
	cfg        Config
	dispatcher *bridge.Dispatcher
	db         store.Store
	upgrader   websocket.Upgrader

	mu       sync.RWMutex
	devices  map[string]*deviceConn
	rules    json.RawMessage
	commands map[string]*CommandRecord
	inbounds []InboundSummary
}

func NewServer(cfg Config) (*Server, error) {
	var st store.Store
	dbTarget := strings.TrimSpace(cfg.DSN)
	if dbTarget == "" {
		dbTarget = strings.TrimSpace(cfg.DBPath)
	}
	if dbTarget != "" {
		opened, err := store.Open(dbTarget)
		if err != nil {
			return nil, fmt.Errorf("open database store: %w", err)
		}
		st = opened
		log.Printf("[dockbridge] database initialized (driver=%s)", opened.Driver())
	}
	s := &Server{
		cfg: cfg,
		db:  st,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  64 << 10,
			WriteBufferSize: 64 << 10,
			CheckOrigin:     func(r *http.Request) bool { return true },
		},
		devices:  make(map[string]*deviceConn),
		commands: make(map[string]*CommandRecord),
		inbounds: make([]InboundSummary, 0, 64),
	}
	if err := s.ReloadRules(); err != nil && cfg.RulesPath != "" {
		log.Printf("[dockbridge] warning: could not load rules from %s: %v", cfg.RulesPath, err)
	}
	s.dispatcher = bridge.NewDispatcher(
		cfg.WebhookURL,
		cfg.OpenAIBaseURL,
		cfg.OpenAIAPIKey,
		cfg.OpenAIModel,
		func(robotID, roomName, replyText string, atList []string) error {
			_, err := s.DispatchRawCommands(robotID, []protocol.RawCommandItem{
				{
					Type:            203,
					TitleList:       []string{roomName},
					ReceivedContent: replyText,
					AtList:          atList,
					PriorityHigh:    true,
				},
			})
			return err
		},
	)
	return s, nil
}

// ReloadRules loads the external UI rule JSON file from disk.
func (s *Server) ReloadRules() error {
	if strings.TrimSpace(s.cfg.RulesPath) == "" {
		return nil
	}
	raw, err := os.ReadFile(s.cfg.RulesPath)
	if err != nil {
		return err
	}
	if !json.Valid(raw) {
		return errors.New("rules file is not valid JSON")
	}
	s.mu.Lock()
	s.rules = json.RawMessage(raw)
	s.mu.Unlock()
	return nil
}

// Handler builds the HTTP router for the gateway with CORS enabled for separated React frontends.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("GET /ws/device", s.handleDeviceWS)
	mux.HandleFunc("GET /api/v1/stats", s.withAuth(s.handleStats))
	mux.HandleFunc("GET /api/v1/devices", s.withAuth(s.handleListDevices))
	mux.HandleFunc("GET /api/v1/rules", s.withAuth(s.handleGetRules))
	mux.HandleFunc("PUT /api/v1/rules", s.withAuth(s.handleUpdateRules))
	mux.HandleFunc("POST /api/v1/rules/reload", s.withAuth(s.handleReloadRules))
	mux.HandleFunc("GET /api/v1/commands", s.withAuth(s.handleListCommands))
	mux.HandleFunc("GET /api/v1/commands/{reqId}", s.withAuth(s.handleGetCommand))
	mux.HandleFunc("GET /api/v1/messages", s.withAuth(s.handleListMessages))
	mux.HandleFunc("POST /wework/sendRawMessage", s.withAuth(s.handleSendRawMessage))
	mux.HandleFunc("POST /wework/clearQueue", s.withAuth(s.handleClearQueue))
	mux.HandleFunc("POST /api/v1/send", s.withAuth(s.handleSendRawMessage))
	s.registerWorkToolRoutes(mux)
	s.registerControlPlaneRoutes(mux)
	mux.HandleFunc("GET /", s.handleFrontend)
	return withCORS(mux)
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Requested-With")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleFrontend(w http.ResponseWriter, r *http.Request) {
	if dir := strings.TrimSpace(s.cfg.WebDir); dir != "" {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			clean := strings.TrimPrefix(r.URL.Path, "/")
			if clean != "" {
				candidate := dir + "/" + clean
				if fi, err := os.Stat(candidate); err == nil && !fi.IsDir() {
					http.ServeFile(w, r, candidate)
					return
				}
			}
			indexFile := dir + "/index.html"
			if _, err := os.Stat(indexFile); err == nil {
				http.ServeFile(w, r, indexFile)
				return
			}
		}
	}
	s.handleConsole(w, r)
}

func (s *Server) handleStats(w http.ResponseWriter, _ *http.Request) {
	s.mu.RLock()
	onlineIDs := make([]string, 0, len(s.devices))
	for id := range s.devices {
		onlineIDs = append(onlineIDs, id)
	}
	s.mu.RUnlock()

	stats := &store.DashboardStats{
		TypeBreakdown: make([]store.TypeStat, 0),
		KnownRobots:   make([]string, 0),
	}
	if s.db != nil {
		if st, err := s.db.GetDashboardStats(); err == nil && st != nil {
			stats = st
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"code":          200,
		"message":       "success",
		"onlineDevices": len(onlineIDs),
		"onlineIds":     onlineIDs,
		"data":          stats,
	})
}

func (s *Server) handleUpdateRules(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(io.LimitReader(r.Body, 512*1024))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": 400, "message": "read body failed"})
		return
	}
	if !json.Valid(raw) {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": 400, "message": "rules payload is not valid JSON"})
		return
	}
	var pretty bytes.Buffer
	if err := json.Indent(&pretty, raw, "", "  "); err == nil {
		raw = append(pretty.Bytes(), '\n')
	}
	if strings.TrimSpace(s.cfg.RulesPath) != "" {
		if err := os.WriteFile(s.cfg.RulesPath, raw, 0o644); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"code": 500, "message": "write rules file failed: " + err.Error()})
			return
		}
	}
	s.mu.Lock()
	s.rules = json.RawMessage(raw)
	targets := make([]*deviceConn, 0, len(s.devices))
	for _, dc := range s.devices {
		targets = append(targets, dc)
	}
	s.mu.Unlock()

	pushed := 0
	for _, dc := range targets {
		if err := dc.sendJSON(protocol.Envelope{
			Cmd:     "sync_rules",
			ReqID:   newReqID(),
			RobotID: dc.robotID,
			Payload: raw,
		}); err == nil {
			pushed++
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"code":           200,
		"message":        "rules saved and broadcast",
		"pushed_devices": pushed,
	})
}

func (s *Server) handleConsole(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(consoleHTML)
}

func (s *Server) withAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.cfg.AuthToken != "" {
			got := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
			if got == "" {
				got = strings.TrimSpace(r.URL.Query().Get("token"))
			}
			if got != s.cfg.AuthToken {
				writeJSON(w, http.StatusUnauthorized, map[string]any{"code": 401, "message": "unauthorized"})
				return
			}
		}
		next(w, r)
	}
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	s.mu.RLock()
	online := len(s.devices)
	s.mu.RUnlock()
	writeJSON(w, http.StatusOK, map[string]any{
		"status":         "ok",
		"service":        "dockbridge-gateway",
		"online_devices": online,
	})
}

func (s *Server) handleListDevices(w http.ResponseWriter, _ *http.Request) {
	s.mu.RLock()
	list := make([]DeviceInfo, 0, len(s.devices))
	for _, d := range s.devices {
		list = append(list, DeviceInfo{
			RobotID:     d.robotID,
			RemoteAddr:  d.remoteAddr,
			ConnectedAt: d.connectedAt,
			LastSeenAt:  d.lastSeenAt,
		})
	}
	s.mu.RUnlock()
	writeJSON(w, http.StatusOK, map[string]any{"code": 0, "devices": list})
}

func (s *Server) handleGetRules(w http.ResponseWriter, _ *http.Request) {
	s.mu.RLock()
	rules := s.rules
	s.mu.RUnlock()
	if len(rules) == 0 {
		writeJSON(w, http.StatusNotFound, map[string]any{"code": 404, "message": "rules not loaded"})
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(rules)
}

func (s *Server) handleReloadRules(w http.ResponseWriter, _ *http.Request) {
	if err := s.ReloadRules(); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": 400, "message": err.Error()})
		return
	}
	s.mu.RLock()
	rules := s.rules
	targets := make([]*deviceConn, 0, len(s.devices))
	for _, d := range s.devices {
		targets = append(targets, d)
	}
	s.mu.RUnlock()

	pushed := 0
	for _, dev := range targets {
		if err := dev.sendJSON(protocol.Envelope{
			Cmd:     "sync_rules",
			ReqID:   newReqID(),
			RobotID: dev.robotID,
			Payload: rules,
		}); err == nil {
			pushed++
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"code":           200,
		"message":        "rules reloaded and broadcast",
		"pushed_devices": pushed,
	})
}

func (s *Server) handleListCommands(w http.ResponseWriter, r *http.Request) {
	if s.db != nil {
		if list, err := s.db.ListCommands(queryRobotID(r), "", 0, 1, 50); err == nil {
			writeJSON(w, http.StatusOK, map[string]any{"code": 200, "commands": list})
			return
		}
	}
	s.mu.RLock()
	list := make([]CommandRecord, 0, len(s.commands))
	for _, rec := range s.commands {
		list = append(list, *rec)
	}
	s.mu.RUnlock()
	sort.Slice(list, func(i, j int) bool {
		return list[i].UpdatedAt.After(list[j].UpdatedAt)
	})
	if len(list) > 50 {
		list = list[:50]
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": 200, "commands": list})
}

func (s *Server) handleListMessages(w http.ResponseWriter, r *http.Request) {
	roomFilter := strings.TrimSpace(r.URL.Query().Get("room"))
	if s.db != nil {
		if list, err := s.db.ListInbounds(queryRobotID(r), roomFilter, 1, 50); err == nil {
			writeJSON(w, http.StatusOK, map[string]any{"code": 200, "messages": list})
			return
		}
	}
	s.mu.RLock()
	out := make([]InboundSummary, 0, len(s.inbounds))
	for i := len(s.inbounds) - 1; i >= 0; i-- {
		if roomFilter == "" || strings.Contains(s.inbounds[i].RoomName, roomFilter) {
			out = append(out, s.inbounds[i])
		}
	}
	s.mu.RUnlock()
	writeJSON(w, http.StatusOK, map[string]any{"code": 200, "messages": out})
}

func (s *Server) handleClearQueue(w http.ResponseWriter, r *http.Request) {
	robotID := strings.TrimSpace(r.URL.Query().Get("robotId"))
	if robotID == "" {
		robotID = strings.TrimSpace(r.URL.Query().Get("robot_id"))
	}
	if robotID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": 400, "message": "missing robotId"})
		return
	}
	s.mu.RLock()
	dev, ok := s.devices[robotID]
	s.mu.RUnlock()
	if !ok {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"code": 503, "message": fmt.Sprintf("device %q is offline", robotID)})
		return
	}
	reqID := newReqID()
	if err := dev.sendJSON(protocol.Envelope{Cmd: "clear_queue", ReqID: reqID, RobotID: robotID}); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"code": 503, "message": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": 200, "message": "clear_queue dispatched", "req_id": reqID})
}

func (s *Server) handleGetCommand(w http.ResponseWriter, r *http.Request) {
	reqID := strings.TrimSpace(r.PathValue("reqId"))
	if s.db != nil {
		if rec, ok, err := s.db.GetCommand(reqID); err == nil && ok {
			writeJSON(w, http.StatusOK, map[string]any{"code": 200, "command": rec})
			return
		}
	}
	s.mu.RLock()
	rec, ok := s.commands[reqID]
	var cp CommandRecord
	if ok {
		cp = *rec
	}
	s.mu.RUnlock()
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]any{"code": 404, "message": "command not found"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": 200, "command": cp})
}

func (s *Server) handleSendRawMessage(w http.ResponseWriter, r *http.Request) {
	robotID := strings.TrimSpace(r.URL.Query().Get("robotId"))
	if robotID == "" {
		robotID = strings.TrimSpace(r.URL.Query().Get("robot_id"))
	}
	if robotID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": 400, "message": "missing robotId query parameter"})
		return
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, 16<<20))
	if err != nil || len(body) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": 400, "message": "empty request body"})
		return
	}
	var req protocol.SendRawMessageRequest
	if err := json.Unmarshal(body, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": 400, "message": "invalid JSON: " + err.Error()})
		return
	}
	if err := validateRawCommands(req.List); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": 400, "message": err.Error()})
		return
	}

	reqID, err := s.DispatchRawCommands(robotID, req.List)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"code": 503, "message": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"code":    200,
		"message": "success",
		"data":    reqID,
		"req_id":  reqID,
		"robotId": robotID,
		"count":   len(req.List),
	})
}

// DispatchRawCommands pushes a batch of commands to the target Android device over WebSocket.
func (s *Server) DispatchRawCommands(robotID string, items []protocol.RawCommandItem) (string, error) {
	s.mu.RLock()
	dev, ok := s.devices[robotID]
	s.mu.RUnlock()
	if !ok {
		return "", fmt.Errorf("device %q is offline", robotID)
	}
	payload, err := json.Marshal(items)
	if err != nil {
		return "", err
	}
	reqID := newReqID()
	env := protocol.Envelope{
		Cmd:     "exec_command",
		ReqID:   reqID,
		RobotID: robotID,
		Payload: payload,
	}
	if err := dev.sendJSON(env); err != nil {
		return "", fmt.Errorf("push to device %q failed: %w", robotID, err)
	}
	now := time.Now().UTC()
	s.mu.Lock()
	if len(s.commands) >= 512 {
		for k, v := range s.commands {
			if now.Sub(v.UpdatedAt) > 30*time.Minute {
				delete(s.commands, k)
			}
		}
	}
	s.commands[reqID] = &CommandRecord{
		ReqID:     reqID,
		RobotID:   robotID,
		Status:    "queued",
		CreatedAt: now,
		UpdatedAt: now,
	}
	s.mu.Unlock()
	if s.db != nil {
		firstType := 0
		if len(items) > 0 {
			firstType = items[0].Type
		}
		_ = s.db.SaveCommand(store.CommandRecord{
			ReqID:     reqID,
			RobotID:   robotID,
			CmdType:   firstType,
			Status:    "queued",
			Payload:   string(payload),
			CreatedAt: now,
			UpdatedAt: now,
		})
	}
	return reqID, nil
}

func (s *Server) handleDeviceWS(w http.ResponseWriter, r *http.Request) {
	if s.cfg.AuthToken != "" {
		tok := strings.TrimSpace(r.URL.Query().Get("token"))
		if tok == "" {
			tok = strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
		}
		if tok != s.cfg.AuthToken {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"code": 401, "message": "unauthorized device"})
			return
		}
	}
	robotID := strings.TrimSpace(r.URL.Query().Get("robotId"))
	if robotID == "" {
		robotID = strings.TrimSpace(r.URL.Query().Get("robot_id"))
	}
	if robotID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": 400, "message": "missing robotId"})
		return
	}

	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	// Allow up to 20 MiB frames for on-demand Base64 screenshots.
	conn.SetReadLimit(20 << 20)

	now := time.Now().UTC()
	dc := &deviceConn{
		robotID:     robotID,
		remoteAddr:  r.RemoteAddr,
		connectedAt: now,
		lastSeenAt:  now,
		conn:        conn,
	}

	s.mu.Lock()
	if old, exists := s.devices[robotID]; exists {
		_ = old.conn.Close()
	}
	s.devices[robotID] = dc
	rules := s.rules
	s.mu.Unlock()

	log.Printf("[dockbridge] device connected: robotId=%s remote=%s", robotID, r.RemoteAddr)
	if s.db != nil {
		_ = s.db.RecordOnlineEvent(robotID, "online", r.RemoteAddr)
	}
	s.notifyBoundCallback(robotID, 5, map[string]any{
		"robotId": robotID, "type": 5, "event": "online", "remoteAddr": r.RemoteAddr, "runTime": time.Now().UnixMilli(),
	})

	// Push latest external UI rules immediately on connect.
	if len(rules) > 0 {
		_ = dc.sendJSON(protocol.Envelope{
			Cmd:     "sync_rules",
			ReqID:   newReqID(),
			RobotID: robotID,
			Payload: rules,
		})
	}

	defer func() {
		s.mu.Lock()
		if cur, ok := s.devices[robotID]; ok && cur == dc {
			delete(s.devices, robotID)
		}
		s.mu.Unlock()
		_ = conn.Close()
		if s.db != nil {
			_ = s.db.RecordOnlineEvent(robotID, "offline", r.RemoteAddr)
		}
		s.notifyBoundCallback(robotID, 6, map[string]any{
			"robotId": robotID, "type": 6, "event": "offline", "runTime": time.Now().UnixMilli(),
		})
		log.Printf("[dockbridge] device disconnected: robotId=%s", robotID)
	}()

	for {
		var env protocol.Envelope
		if err := conn.ReadJSON(&env); err != nil {
			return
		}
		s.mu.Lock()
		dc.lastSeenAt = time.Now().UTC()
		s.mu.Unlock()

		switch env.Cmd {
		case "ping":
			_ = dc.sendJSON(protocol.Envelope{Cmd: "pong", ReqID: env.ReqID, RobotID: robotID})
		case "inbound_message":
			var msg protocol.InboundMessage
			if err := json.Unmarshal(env.Payload, &msg); err != nil {
				log.Printf("[dockbridge] invalid inbound_message from %s: %v", robotID, err)
				continue
			}
			if msg.RobotID == "" {
				msg.RobotID = robotID
			}
			log.Printf("[dockbridge] inbound_message robot=%s room=%q atMe=%v imgs=%d spoken=%q",
				msg.RobotID, msg.RoomName, msg.AtMe, len(msg.ImagesBase64), msg.Spoken)
			s.mu.Lock()
			s.inbounds = append(s.inbounds, InboundSummary{
				MessageID:       msg.MessageID,
				RobotID:         msg.RobotID,
				RoomName:        msg.RoomName,
				SenderName:      msg.SenderName,
				AtMe:            msg.AtMe,
				Spoken:          msg.Spoken,
				ContextMessages: msg.ContextMessages,
				ImageCount:      len(msg.ImagesBase64),
				ReceivedAt:      time.Now().UTC(),
			})
			if len(s.inbounds) > 50 {
				s.inbounds = s.inbounds[len(s.inbounds)-50:]
			}
			s.mu.Unlock()
			if s.db != nil {
				_ = s.db.SaveInbound(store.InboundRecord{
					MessageID:       msg.MessageID,
					RobotID:         msg.RobotID,
					RoomName:        msg.RoomName,
					SenderName:      msg.SenderName,
					AtMe:            msg.AtMe,
					Spoken:          msg.Spoken,
					ContextMessages: msg.ContextMessages,
					ImageCount:      len(msg.ImagesBase64),
					ReceivedAt:      time.Now().UTC(),
				})
				s.recordInboundAsset(msg)
			}
			go func(m protocol.InboundMessage) {
				ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
				defer cancel()
				if err := s.dispatcher.HandleInbound(ctx, m); err != nil {
					log.Printf("[dockbridge] dispatch error (robot=%s room=%s): %v", m.RobotID, m.RoomName, err)
				}
			}(msg)
		case "command_ack":
			var ack protocol.CommandAck
			if err := json.Unmarshal(env.Payload, &ack); err == nil {
				s.mu.Lock()
				if rec, ok := s.commands[ack.ReqID]; ok {
					if ack.Success {
						rec.Status = "succeeded"
					} else {
						rec.Status = "failed"
					}
					rec.ErrorMsg = ack.ErrorMsg
					rec.ResultData = ack.RawMsg
					rec.LatencyMs = ack.LatencyMs
					rec.UpdatedAt = time.Now().UTC()
				}
				s.mu.Unlock()
				if s.db != nil {
					_ = s.db.UpdateCommandAck(ack.ReqID, ack.Success, ack.ErrorMsg, ack.LatencyMs, ack.RawMsg)
					s.harvestCommandAckResult(robotID, ack)
				}
				errCode := 0
				if !ack.Success {
					errCode = ack.ErrorCode
					if errCode == 0 {
						errCode = 1
					}
				}
				s.notifyBoundCallback(robotID, 1, map[string]any{
					"messageId":   ack.ReqID,
					"robotId":     robotID,
					"errorCode":   errCode,
					"errorReason": ack.ErrorMsg,
					"runTime":     time.Now().UnixMilli(),
					"timeCost":    ack.LatencyMs,
					"type":        1,
					"rawMsg":      ack.RawMsg,
					"successList": ack.SuccessList,
					"failList":    ack.FailList,
				})
				log.Printf("[dockbridge] command_ack robot=%s req=%s ok=%v err=%s", robotID, ack.ReqID, ack.Success, ack.ErrorMsg)
			}
		}
	}
}

func newReqID() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return "db_" + hex.EncodeToString(b[:])
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
