package gateway

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/corpdock-ai/dockbridge/gateway/internal/protocol"
	"github.com/corpdock-ai/dockbridge/gateway/internal/store"
)

// registerControlPlaneRoutes mounts v0.2.0 Business Groups, Rooms Asset Center,
// Bidirectional Chat Timeline, Contacts CRM, and CorpDock Open Integration APIs.
func (s *Server) registerControlPlaneRoutes(mux *http.ServeMux) {
	// Business Groups (业务分组)
	mux.HandleFunc("GET /api/v1/groups", s.withAuth(s.handleListGroups))
	mux.HandleFunc("POST /api/v1/groups", s.withAuth(s.handleUpsertGroup))
	mux.HandleFunc("PUT /api/v1/groups/{id}", s.withAuth(s.handleUpdateGroupByID))
	mux.HandleFunc("DELETE /api/v1/groups/{id}", s.withAuth(s.handleDeleteGroup))
	mux.HandleFunc("POST /api/v1/groups/{id}/broadcast", s.withAuth(s.handleGroupBroadcast))

	// Rooms Asset Center & Bidirectional Chat Timeline (群聊资产与聊天工作台)
	mux.HandleFunc("GET /api/v1/rooms", s.withAuth(s.handleListRooms))
	mux.HandleFunc("POST /api/v1/rooms", s.withAuth(s.handleUpsertRoom))
	mux.HandleFunc("PUT /api/v1/rooms/{id}", s.withAuth(s.handleUpdateRoomByID))
	mux.HandleFunc("DELETE /api/v1/rooms/{id}", s.withAuth(s.handleDeleteRoom))
	mux.HandleFunc("POST /api/v1/rooms/{id}/sync", s.withAuth(s.handleSyncRoom))
	mux.HandleFunc("GET /api/v1/rooms/{id}/messages", s.withAuth(s.handleRoomMessages))
	mux.HandleFunc("POST /api/v1/rooms/{id}/send", s.withAuth(s.handleRoomSend))

	// Contacts CRM (联系人档案)
	mux.HandleFunc("GET /api/v1/contacts", s.withAuth(s.handleListContacts))
	mux.HandleFunc("POST /api/v1/contacts", s.withAuth(s.handleUpsertContact))
	mux.HandleFunc("DELETE /api/v1/contacts/{id}", s.withAuth(s.handleDeleteContact))

	// CorpDock & External Agent One-Click Integration APIs
	mux.HandleFunc("GET /api/v1/integration/overview", s.withAuth(s.handleIntegrationOverview))
	mux.HandleFunc("POST /api/v1/integration/corpdock/bootstrap", s.withAuth(s.handleCorpDockBootstrap))
	mux.HandleFunc("POST /api/v1/integration/rooms/create", s.withAuth(s.handleIntegrationCreateRoom))
}

func (s *Server) handleListGroups(w http.ResponseWriter, _ *http.Request) {
	if s.db == nil {
		writeJSON(w, http.StatusOK, map[string]any{"code": 200, "data": []store.RoomGroup{}})
		return
	}
	list, err := s.db.ListRoomGroups()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"code": 500, "message": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": 200, "message": "success", "data": list})
}

func (s *Server) handleUpsertGroup(w http.ResponseWriter, r *http.Request) {
	if s.db == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"code": 503, "message": "database not configured"})
		return
	}
	var g store.RoomGroup
	if err := json.NewDecoder(r.Body).Decode(&g); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": 400, "message": "invalid json: " + err.Error()})
		return
	}
	saved, err := s.db.UpsertRoomGroup(g)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": 400, "message": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": 200, "message": "success", "data": saved})
}

func (s *Server) handleUpdateGroupByID(w http.ResponseWriter, r *http.Request) {
	if s.db == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"code": 503, "message": "database not configured"})
		return
	}
	var g store.RoomGroup
	if err := json.NewDecoder(r.Body).Decode(&g); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": 400, "message": "invalid json: " + err.Error()})
		return
	}
	g.ID = strings.TrimSpace(r.PathValue("id"))
	saved, err := s.db.UpsertRoomGroup(g)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": 400, "message": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": 200, "message": "success", "data": saved})
}

func (s *Server) handleDeleteGroup(w http.ResponseWriter, r *http.Request) {
	if s.db == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"code": 503, "message": "database not configured"})
		return
	}
	if err := s.db.DeleteRoomGroup(r.PathValue("id")); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"code": 500, "message": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": 200, "message": "success"})
}

func (s *Server) handleGroupBroadcast(w http.ResponseWriter, r *http.Request) {
	if s.db == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"code": 503, "message": "database not configured"})
		return
	}
	groupID := strings.TrimSpace(r.PathValue("id"))
	var body struct {
		Content     string   `json:"content"`
		AtList      []string `json:"atList"`
		FileURL     string   `json:"fileUrl"`
		ImageBase64 string   `json:"imageBase64"`
		FileType    string   `json:"fileType"`
		ObjectName  string   `json:"objectName"`
		Source      string   `json:"source"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": 400, "message": "invalid json"})
		return
	}
	if strings.TrimSpace(body.Content) == "" && strings.TrimSpace(body.FileURL) == "" && strings.TrimSpace(body.ImageBase64) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": 400, "message": "content or media is required"})
		return
	}
	rooms, err := s.db.ListRooms("", groupID, "")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"code": 500, "message": err.Error()})
		return
	}
	if len(rooms) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": 400, "message": "该业务分组下暂无绑定群聊"})
		return
	}
	src := strings.TrimSpace(body.Source)
	if src == "" {
		src = "console"
	}

	type dispatchResult struct {
		RoomID   string `json:"roomId"`
		RoomName string `json:"roomName"`
		RobotID  string `json:"robotId"`
		ReqID    string `json:"reqId,omitempty"`
		Error    string `json:"error,omitempty"`
	}
	results := make([]dispatchResult, 0, len(rooms))
	for _, rm := range rooms {
		if rm.Muted {
			results = append(results, dispatchResult{RoomID: rm.ID, RoomName: rm.RoomName, RobotID: rm.RobotID, Error: "muted"})
			continue
		}
		var item protocol.RawCommandItem
		msgType := "text"
		if body.FileURL != "" || body.ImageBase64 != "" {
			msgType = "image"
			item = protocol.RawCommandItem{
				Type:        218,
				TitleList:   []string{rm.RoomName},
				FileURL:     body.FileURL,
				ImageBase64: body.ImageBase64,
				FileType:    body.FileType,
				ObjectName:  body.ObjectName,
				ExtraText:   body.Content,
			}
		} else {
			item = protocol.RawCommandItem{
				Type:            203,
				TitleList:       []string{rm.RoomName},
				AtList:          body.AtList,
				ReceivedContent: body.Content,
			}
		}
		reqID, derr := s.DispatchRawCommands(rm.RobotID, []protocol.RawCommandItem{item})
		if derr != nil {
			results = append(results, dispatchResult{RoomID: rm.ID, RoomName: rm.RoomName, RobotID: rm.RobotID, Error: derr.Error()})
			continue
		}
		_ = s.db.SaveChatMessage(store.ChatMessage{
			RoomID:       rm.ID,
			RobotID:      rm.RobotID,
			RoomName:     rm.RoomName,
			Direction:    "outbound",
			SenderName:   "机器人",
			MsgType:      msgType,
			Content:      body.Content,
			MediaURL:     body.FileURL,
			AtList:       body.AtList,
			Source:       src,
			CommandReqID: reqID,
			Status:       "queued",
		})
		results = append(results, dispatchResult{RoomID: rm.ID, RoomName: rm.RoomName, RobotID: rm.RobotID, ReqID: reqID})
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": 200, "message": "broadcast dispatched", "data": results})
}

func (s *Server) handleListRooms(w http.ResponseWriter, r *http.Request) {
	if s.db == nil {
		writeJSON(w, http.StatusOK, map[string]any{"code": 200, "data": []store.Room{}})
		return
	}
	list, err := s.db.ListRooms(queryRobotID(r), r.URL.Query().Get("groupId"), r.URL.Query().Get("search"))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"code": 500, "message": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": 200, "message": "success", "data": list})
}

func (s *Server) handleUpsertRoom(w http.ResponseWriter, r *http.Request) {
	if s.db == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"code": 503, "message": "database not configured"})
		return
	}
	var rm store.Room
	if err := json.NewDecoder(r.Body).Decode(&rm); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": 400, "message": "invalid json: " + err.Error()})
		return
	}
	saved, err := s.db.UpsertRoom(rm)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": 400, "message": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": 200, "message": "success", "data": saved})
}

func (s *Server) handleUpdateRoomByID(w http.ResponseWriter, r *http.Request) {
	if s.db == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"code": 503, "message": "database not configured"})
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	existing, ok, err := s.db.GetRoom(id)
	if err != nil || !ok {
		writeJSON(w, http.StatusNotFound, map[string]any{"code": 404, "message": "room not found"})
		return
	}
	var patch struct {
		GroupID   *string `json:"groupId"`
		Remark    *string `json:"remark"`
		RoomType  *string `json:"roomType"`
		AIEnabled *bool   `json:"aiEnabled"`
		Muted     *bool   `json:"muted"`
	}
	if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": 400, "message": "invalid json"})
		return
	}
	if patch.GroupID != nil {
		existing.GroupID = strings.TrimSpace(*patch.GroupID)
	}
	if patch.Remark != nil {
		existing.Remark = strings.TrimSpace(*patch.Remark)
	}
	if patch.RoomType != nil && *patch.RoomType != "" {
		existing.RoomType = *patch.RoomType
	}
	if patch.AIEnabled != nil {
		existing.AIEnabled = *patch.AIEnabled
	}
	if patch.Muted != nil {
		existing.Muted = *patch.Muted
	}
	saved, err := s.db.UpsertRoom(*existing)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"code": 500, "message": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": 200, "message": "success", "data": saved})
}

func (s *Server) handleDeleteRoom(w http.ResponseWriter, r *http.Request) {
	if s.db == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"code": 503, "message": "database not configured"})
		return
	}
	if err := s.db.DeleteRoom(r.PathValue("id")); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"code": 500, "message": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": 200, "message": "success"})
}

func (s *Server) handleSyncRoom(w http.ResponseWriter, r *http.Request) {
	if s.db == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"code": 503, "message": "database not configured"})
		return
	}
	rm, ok, err := s.db.GetRoom(r.PathValue("id"))
	if err != nil || !ok {
		writeJSON(w, http.StatusNotFound, map[string]any{"code": 404, "message": "room not found"})
		return
	}
	reqMembers, err := s.DispatchRawCommands(rm.RobotID, []protocol.RawCommandItem{{Type: 512, GroupName: rm.RoomName}})
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"code": 503, "message": err.Error()})
		return
	}
	reqInfo, _ := s.DispatchRawCommands(rm.RobotID, []protocol.RawCommandItem{{Type: 515, GroupName: rm.RoomName}})
	writeJSON(w, http.StatusOK, map[string]any{
		"code":       200,
		"message":    "sync dispatched (type=512 & type=515)",
		"membersReq": reqMembers,
		"infoReq":    reqInfo,
	})
}

func (s *Server) handleRoomMessages(w http.ResponseWriter, r *http.Request) {
	if s.db == nil {
		writeJSON(w, http.StatusOK, map[string]any{"code": 200, "data": []store.ChatMessage{}})
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 {
		limit = 100
	}
	msgs, err := s.db.ListChatMessages(r.PathValue("id"), "", "", limit)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"code": 500, "message": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": 200, "message": "success", "data": msgs})
}

func (s *Server) handleRoomSend(w http.ResponseWriter, r *http.Request) {
	if s.db == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"code": 503, "message": "database not configured"})
		return
	}
	rm, ok, err := s.db.GetRoom(r.PathValue("id"))
	if err != nil || !ok {
		writeJSON(w, http.StatusNotFound, map[string]any{"code": 404, "message": "room not found"})
		return
	}
	var body struct {
		Content     string   `json:"content"`
		AtList      []string `json:"atList"`
		FileURL     string   `json:"fileUrl"`
		ImageBase64 string   `json:"imageBase64"`
		FileType    string   `json:"fileType"`
		ObjectName  string   `json:"objectName"`
		Source      string   `json:"source"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": 400, "message": "invalid json"})
		return
	}
	if strings.TrimSpace(body.Content) == "" && strings.TrimSpace(body.FileURL) == "" && strings.TrimSpace(body.ImageBase64) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": 400, "message": "content or media is required"})
		return
	}
	src := strings.TrimSpace(body.Source)
	if src == "" {
		src = "console"
	}

	var item protocol.RawCommandItem
	msgType := "text"
	if body.FileURL != "" || body.ImageBase64 != "" {
		msgType = "image"
		ft := body.FileType
		if ft == "" {
			ft = "image"
		}
		item = protocol.RawCommandItem{
			Type:        218,
			TitleList:   []string{rm.RoomName},
			FileURL:     body.FileURL,
			ImageBase64: body.ImageBase64,
			FileType:    ft,
			ObjectName:  body.ObjectName,
			ExtraText:   body.Content,
		}
	} else {
		item = protocol.RawCommandItem{
			Type:            203,
			TitleList:       []string{rm.RoomName},
			AtList:          body.AtList,
			ReceivedContent: body.Content,
		}
	}
	reqID, derr := s.DispatchRawCommands(rm.RobotID, []protocol.RawCommandItem{item})
	status := "queued"
	if derr != nil {
		// Even if robot is currently offline, record failed attempt so debug timeline stays complete
		status = "failed"
	}
	msgText := body.Content
	if msgText == "" && body.ObjectName != "" {
		msgText = "[媒体] " + body.ObjectName
	}
	_ = s.db.SaveChatMessage(store.ChatMessage{
		RoomID:       rm.ID,
		RobotID:      rm.RobotID,
		RoomName:     rm.RoomName,
		Direction:    "outbound",
		SenderName:   "机器人",
		MsgType:      msgType,
		Content:      msgText,
		MediaURL:     body.FileURL,
		AtList:       body.AtList,
		Source:       src,
		CommandReqID: reqID,
		Status:       status,
	})
	if derr != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"code": 503, "message": derr.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": 200, "message": "success", "req_id": reqID})
}

func (s *Server) handleListContacts(w http.ResponseWriter, r *http.Request) {
	if s.db == nil {
		writeJSON(w, http.StatusOK, map[string]any{"code": 200, "data": []store.Contact{}})
		return
	}
	list, err := s.db.ListContacts(queryRobotID(r), r.URL.Query().Get("search"), r.URL.Query().Get("tag"))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"code": 500, "message": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": 200, "message": "success", "data": list})
}

func (s *Server) handleUpsertContact(w http.ResponseWriter, r *http.Request) {
	if s.db == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"code": 503, "message": "database not configured"})
		return
	}
	var c store.Contact
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": 400, "message": "invalid json"})
		return
	}
	saved, err := s.db.UpsertContact(c)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": 400, "message": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": 200, "message": "success", "data": saved})
}

func (s *Server) handleDeleteContact(w http.ResponseWriter, r *http.Request) {
	if s.db == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"code": 503, "message": "database not configured"})
		return
	}
	if err := s.db.DeleteContact(r.PathValue("id")); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"code": 500, "message": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": 200, "message": "success"})
}

// --- CorpDock & External Agent One-Click Integration APIs ---

func (s *Server) handleIntegrationOverview(w http.ResponseWriter, _ *http.Request) {
	s.mu.RLock()
	onlineIDs := make([]string, 0, len(s.devices))
	for id := range s.devices {
		onlineIDs = append(onlineIDs, id)
	}
	s.mu.RUnlock()

	var stats *store.DashboardStats
	var groups []store.RoomGroup
	var rooms []store.Room
	if s.db != nil {
		stats, _ = s.db.GetDashboardStats()
		groups, _ = s.db.ListRoomGroups()
		rooms, _ = s.db.ListRooms("", "", "")
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"code":          200,
		"message":       "success",
		"onlineDevices": len(onlineIDs),
		"onlineIds":     onlineIDs,
		"stats":         stats,
		"groups":        groups,
		"rooms":         rooms,
	})
}

// handleCorpDockBootstrap lets CorpDock onboard a business group, bind rooms, and configure webhooks in ONE HTTP call.
func (s *Server) handleCorpDockBootstrap(w http.ResponseWriter, r *http.Request) {
	if s.db == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"code": 503, "message": "database not configured"})
		return
	}
	var req struct {
		AgentName    string   `json:"agentName"`
		WebhookURL   string   `json:"webhookUrl"`
		GroupName    string   `json:"groupName"`
		Description  string   `json:"description"`
		RobotID      string   `json:"robotId"`
		RoomNames    []string `json:"roomNames"`
		ReplyMode    string   `json:"replyMode"`
		SystemPrompt string   `json:"systemPrompt"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": 400, "message": "invalid json"})
		return
	}
	if strings.TrimSpace(req.GroupName) == "" {
		req.GroupName = "CorpDock 默认业务组"
	}
	if strings.TrimSpace(req.RobotID) == "" {
		req.RobotID = "android-11-bot"
	}
	if strings.TrimSpace(req.ReplyMode) == "" {
		req.ReplyMode = "at_only"
	}

	grp, err := s.db.UpsertRoomGroup(store.RoomGroup{
		Name:            req.GroupName,
		Description:     req.Description,
		AgentName:       req.AgentName,
		AgentWebhookURL: req.WebhookURL,
		ReplyMode:       req.ReplyMode,
		SystemPrompt:    req.SystemPrompt,
	})
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": 400, "message": err.Error()})
		return
	}

	boundRooms := make([]*store.Room, 0, len(req.RoomNames))
	for _, rn := range req.RoomNames {
		rn = strings.TrimSpace(rn)
		if rn == "" {
			continue
		}
		rm, err := s.db.UpsertRoom(store.Room{
			RobotID:   req.RobotID,
			RoomName:  rn,
			GroupID:   grp.ID,
			AIEnabled: req.ReplyMode != "disabled" && req.ReplyMode != "archive_only",
		})
		if err == nil {
			boundRooms = append(boundRooms, rm)
		}
	}

	if strings.TrimSpace(req.WebhookURL) != "" {
		replyAll := "0"
		if req.ReplyMode == "auto_all" {
			replyAll = "1"
		}
		_ = s.db.UpsertRobotConfig(store.RobotConfig{
			RobotID:      req.RobotID,
			OpenCallback: 1,
			ReplyAll:     replyAll,
			CallbackURL:  strings.TrimSpace(req.WebhookURL),
		})
		_ = s.db.BindCallback(req.RobotID, 1, strings.TrimSpace(req.WebhookURL))
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"code":    200,
		"message": "corpdock bootstrap complete",
		"data": map[string]any{
			"group":   grp,
			"rooms":   boundRooms,
			"robotId": req.RobotID,
			"endpoints": map[string]string{
				"broadcast": "/api/v1/groups/" + grp.ID + "/broadcast",
				"overview":  "/api/v1/integration/overview",
				"sendRaw":   "/wework/sendRawMessage?robotId=" + req.RobotID,
			},
		},
	})
}

func (s *Server) handleIntegrationCreateRoom(w http.ResponseWriter, r *http.Request) {
	if s.db == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"code": 503, "message": "database not configured"})
		return
	}
	var req struct {
		RobotID           string   `json:"robotId"`
		GroupID           string   `json:"groupId"`
		RoomName          string   `json:"roomName"`
		SelectList        []string `json:"selectList"`
		GroupAnnouncement string   `json:"groupAnnouncement"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": 400, "message": "invalid json"})
		return
	}
	if strings.TrimSpace(req.RobotID) == "" || strings.TrimSpace(req.RoomName) == "" || len(req.SelectList) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": 400, "message": "robotId, roomName, and selectList are required"})
		return
	}
	rm, err := s.db.UpsertRoom(store.Room{
		RobotID:   req.RobotID,
		RoomName:  req.RoomName,
		GroupID:   req.GroupID,
		Members:   req.SelectList,
		AIEnabled: true,
	})
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": 400, "message": err.Error()})
		return
	}
	reqID, derr := s.DispatchRawCommands(req.RobotID, []protocol.RawCommandItem{{
		Type:              206,
		GroupName:         req.RoomName,
		SelectList:        req.SelectList,
		GroupAnnounce: req.GroupAnnouncement,
	}})
	if derr != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"code": 503, "message": derr.Error(), "room": rm})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": 200, "message": "create room dispatched", "req_id": reqID, "room": rm})
}

// harvestCommandAckResult automatically enriches Rooms, Contacts, and ChatMessages whenever an Android ACK returns.
func (s *Server) harvestCommandAckResult(robotID string, ack protocol.CommandAck) {
	if s.db == nil {
		return
	}
	status := "failed"
	if ack.Success {
		status = "sent"
	}
	_ = s.db.UpdateChatMessageStatusByReqID(ack.ReqID, status)

	if !ack.Success || strings.TrimSpace(ack.RawMsg) == "" {
		return
	}
	var obj map[string]any
	if err := json.Unmarshal([]byte(ack.RawMsg), &obj); err != nil {
		return
	}
	roomName, _ := obj["groupName"].(string)
	roomName = strings.TrimSpace(roomName)
	// Strip member count suffix like "1群(3)" -> "1群" when matching existing room
	baseName := roomName
	if idx := strings.LastIndex(baseName, "("); idx > 0 && strings.HasSuffix(baseName, ")") {
		baseName = strings.TrimSpace(baseName[:idx])
	}
	if baseName == "" {
		return
	}

	// type=512: members list -> update Room members & harvest Contacts CRM
	if rawMembers, ok := obj["members"].([]any); ok && len(rawMembers) > 0 {
		members := make([]string, 0, len(rawMembers))
		for _, m := range rawMembers {
			if name, ok := m.(string); ok && strings.TrimSpace(name) != "" {
				members = append(members, strings.TrimSpace(name))
			}
		}
		_, _ = s.db.UpsertRoom(store.Room{
			RobotID:     robotID,
			RoomName:    baseName,
			Members:     members,
			MemberCount: len(members),
			AIEnabled:   true,
		})
		for _, name := range members {
			_, _ = s.db.UpsertContact(store.Contact{
				RobotID: robotID,
				Name:    name,
				Rooms:   []string{baseName},
				Source:  "group_sync",
			})
		}
	}

	// type=515: group remark -> update Room remark
	if remark, ok := obj["groupRemark"].(string); ok && strings.TrimSpace(remark) != "" {
		_, _ = s.db.UpsertRoom(store.Room{
			RobotID:   robotID,
			RoomName:  baseName,
			Remark:    strings.TrimSpace(remark),
			AIEnabled: true,
		})
	}

	// type=239: group QR Base64 -> save on Room
	if qr, ok := obj["qrBase64"].(string); ok && strings.TrimSpace(qr) != "" {
		_, _ = s.db.UpsertRoom(store.Room{
			RobotID:   robotID,
			RoomName:  baseName,
			QRBase64:  strings.TrimSpace(qr),
			AIEnabled: true,
		})
	}
}

// recordInboundAsset persists inbound messages into Rooms + unified ChatMessages timeline.
func (s *Server) recordInboundAsset(msg protocol.InboundMessage) {
	if s.db == nil || strings.TrimSpace(msg.RoomName) == "" {
		return
	}
	baseName := strings.TrimSpace(msg.RoomName)
	if idx := strings.LastIndex(baseName, "("); idx > 0 && strings.HasSuffix(baseName, ")") {
		baseName = strings.TrimSpace(baseName[:idx])
	}
	rm, err := s.db.UpsertRoom(store.Room{
		RobotID:   msg.RobotID,
		RoomName:  baseName,
		AIEnabled: true,
	})
	if err != nil || rm == nil {
		return
	}
	msgType := "text"
	if len(msg.ImagesBase64) > 0 {
		msgType = "image"
	}
	_ = s.db.SaveChatMessage(store.ChatMessage{
		ID:         msg.MessageID,
		RoomID:     rm.ID,
		RobotID:    msg.RobotID,
		RoomName:   baseName,
		Direction:  "inbound",
		SenderName: msg.SenderName,
		MsgType:    msgType,
		Content:    msg.Spoken,
		Context:    msg.ContextMessages,
		Source:     "wecom",
		Status:     "received",
		CreatedAt:  time.Now().UTC(),
	})
}
