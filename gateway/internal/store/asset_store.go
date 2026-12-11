package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// --- Business Groups (业务分组) ---

func (s *SQLStore) UpsertRoomGroup(g RoomGroup) (*RoomGroup, error) {
	now := time.Now().UTC()
	nowStr := now.Format(time.RFC3339Nano)
	g.Name = strings.TrimSpace(g.Name)
	if g.Name == "" {
		return nil, fmt.Errorf("group name is required")
	}
	if strings.TrimSpace(g.ID) == "" {
		// Reuse existing ID if a group with this name already exists
		var existingID string
		if err := s.db.QueryRow(s.q(`SELECT id FROM room_groups WHERE name=?`), g.Name).Scan(&existingID); err == nil && existingID != "" {
			g.ID = existingID
		} else {
			g.ID = newID("grp")
		}
	}
	if g.Color == "" {
		g.Color = "#0D9468"
	}
	if g.ReplyMode == "" {
		g.ReplyMode = "at_only"
	}
	_, err := s.db.Exec(s.q(`
		INSERT INTO room_groups(id, name, description, color, agent_name, agent_webhook_url, reply_mode, system_prompt, created_at, updated_at)
		VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			name=excluded.name, description=excluded.description, color=excluded.color,
			agent_name=excluded.agent_name, agent_webhook_url=excluded.agent_webhook_url,
			reply_mode=excluded.reply_mode, system_prompt=excluded.system_prompt, updated_at=excluded.updated_at`),
		g.ID, g.Name, g.Description, g.Color, g.AgentName, g.AgentWebhookURL, g.ReplyMode, g.SystemPrompt, nowStr, nowStr,
	)
	if err != nil {
		return nil, err
	}
	g.CreatedAt = now
	g.UpdatedAt = now
	return &g, nil
}

func (s *SQLStore) GetRoomGroup(id string) (*RoomGroup, bool, error) {
	row := s.db.QueryRow(s.q(`
		SELECT g.id, g.name, g.description, g.color, g.agent_name, g.agent_webhook_url, g.reply_mode, g.system_prompt, g.created_at, g.updated_at,
			(SELECT COUNT(*) FROM rooms r WHERE r.group_id = g.id)
		FROM room_groups g WHERE g.id=?`), strings.TrimSpace(id))
	var g RoomGroup
	var cAt, uAt string
	if err := row.Scan(&g.ID, &g.Name, &g.Description, &g.Color, &g.AgentName, &g.AgentWebhookURL, &g.ReplyMode, &g.SystemPrompt, &cAt, &uAt, &g.RoomCount); err != nil {
		if err == sql.ErrNoRows {
			return nil, false, nil
		}
		return nil, false, err
	}
	g.CreatedAt, _ = time.Parse(time.RFC3339Nano, cAt)
	g.UpdatedAt, _ = time.Parse(time.RFC3339Nano, uAt)
	return &g, true, nil
}

func (s *SQLStore) ListRoomGroups() ([]RoomGroup, error) {
	rows, err := s.db.Query(`
		SELECT g.id, g.name, g.description, g.color, g.agent_name, g.agent_webhook_url, g.reply_mode, g.system_prompt, g.created_at, g.updated_at,
			(SELECT COUNT(*) FROM rooms r WHERE r.group_id = g.id)
		FROM room_groups g ORDER BY g.updated_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]RoomGroup, 0, 16)
	for rows.Next() {
		var g RoomGroup
		var cAt, uAt string
		if err := rows.Scan(&g.ID, &g.Name, &g.Description, &g.Color, &g.AgentName, &g.AgentWebhookURL, &g.ReplyMode, &g.SystemPrompt, &cAt, &uAt, &g.RoomCount); err != nil {
			return nil, err
		}
		g.CreatedAt, _ = time.Parse(time.RFC3339Nano, cAt)
		g.UpdatedAt, _ = time.Parse(time.RFC3339Nano, uAt)
		out = append(out, g)
	}
	return out, rows.Err()
}

func (s *SQLStore) DeleteRoomGroup(id string) error {
	_, _ = s.db.Exec(s.q(`UPDATE rooms SET group_id='' WHERE group_id=?`), strings.TrimSpace(id))
	_, err := s.db.Exec(s.q(`DELETE FROM room_groups WHERE id=?`), strings.TrimSpace(id))
	return err
}

// --- Rooms Asset Center (群聊资产) ---

func (s *SQLStore) UpsertRoom(r Room) (*Room, error) {
	now := time.Now().UTC()
	nowStr := now.Format(time.RFC3339Nano)
	r.RobotID = strings.TrimSpace(r.RobotID)
	r.RoomName = strings.TrimSpace(r.RoomName)
	if r.RobotID == "" || r.RoomName == "" {
		return nil, fmt.Errorf("robotId and roomName are required")
	}
	if r.RoomType == "" {
		r.RoomType = "external_group"
	}

	// Preserve existing room fields when doing partial auto-discovery upserts
	existing, found, _ := s.FindRoomByName(r.RobotID, r.RoomName)
	if found && existing != nil {
		if r.ID == "" {
			r.ID = existing.ID
		}
		if r.GroupID == "" {
			r.GroupID = existing.GroupID
		}
		if r.Remark == "" {
			r.Remark = existing.Remark
		}
		if len(r.Members) == 0 && len(existing.Members) > 0 {
			r.Members = existing.Members
		}
		if r.MemberCount == 0 && existing.MemberCount > 0 {
			r.MemberCount = existing.MemberCount
		}
		if r.QRBase64 == "" {
			r.QRBase64 = existing.QRBase64
		}
		if r.LastMessage == "" {
			r.LastMessage = existing.LastMessage
			r.LastMessageAt = existing.LastMessageAt
		}
	}
	if strings.TrimSpace(r.ID) == "" {
		r.ID = newID("rm")
	}
	if r.MemberCount == 0 && len(r.Members) > 0 {
		r.MemberCount = len(r.Members)
	}
	membersJSON, _ := json.Marshal(r.Members)
	if r.Members == nil {
		membersJSON = []byte("[]")
	}
	aiInt := 0
	if r.AIEnabled {
		aiInt = 1
	}
	mutedInt := 0
	if r.Muted {
		mutedInt = 1
	}
	lastAt := ""
	if !r.LastMessageAt.IsZero() {
		lastAt = r.LastMessageAt.UTC().Format(time.RFC3339Nano)
	}

	_, err := s.db.Exec(s.q(`
		INSERT INTO rooms(id, robot_id, room_name, room_type, group_id, remark, member_count, members_json, qr_base64, ai_enabled, muted, last_message, last_message_at, created_at, updated_at)
		VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			room_name=excluded.room_name, room_type=excluded.room_type, group_id=excluded.group_id,
			remark=excluded.remark, member_count=excluded.member_count, members_json=excluded.members_json,
			qr_base64=excluded.qr_base64, ai_enabled=excluded.ai_enabled, muted=excluded.muted,
			last_message=excluded.last_message, last_message_at=excluded.last_message_at, updated_at=excluded.updated_at`),
		r.ID, r.RobotID, r.RoomName, r.RoomType, r.GroupID, r.Remark, r.MemberCount, string(membersJSON),
		r.QRBase64, aiInt, mutedInt, r.LastMessage, lastAt, nowStr, nowStr,
	)
	if err != nil {
		return nil, err
	}
	r.UpdatedAt = now
	return &r, nil
}

func (s *SQLStore) scanRoom(scanner interface{ Scan(dest ...any) error }) (*Room, error) {
	var r Room
	var membersJSON, lastAt, cAt, uAt string
	var aiInt, mutedInt int
	if err := scanner.Scan(
		&r.ID, &r.RobotID, &r.RoomName, &r.RoomType, &r.GroupID, &r.GroupName, &r.Remark,
		&r.MemberCount, &membersJSON, &r.QRBase64, &aiInt, &mutedInt,
		&r.LastMessage, &lastAt, &cAt, &uAt,
	); err != nil {
		return nil, err
	}
	r.AIEnabled = aiInt != 0
	r.Muted = mutedInt != 0
	_ = json.Unmarshal([]byte(membersJSON), &r.Members)
	if lastAt != "" {
		r.LastMessageAt, _ = time.Parse(time.RFC3339Nano, lastAt)
	}
	r.CreatedAt, _ = time.Parse(time.RFC3339Nano, cAt)
	r.UpdatedAt, _ = time.Parse(time.RFC3339Nano, uAt)
	return &r, nil
}

const roomSelectCols = `
	SELECT r.id, r.robot_id, r.room_name, r.room_type, r.group_id, COALESCE(g.name, ''), r.remark,
		r.member_count, r.members_json, r.qr_base64, r.ai_enabled, r.muted,
		r.last_message, r.last_message_at, r.created_at, r.updated_at
	FROM rooms r LEFT JOIN room_groups g ON r.group_id = g.id`

func (s *SQLStore) GetRoom(id string) (*Room, bool, error) {
	row := s.db.QueryRow(s.q(roomSelectCols+` WHERE r.id=?`), strings.TrimSpace(id))
	r, err := s.scanRoom(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, false, nil
		}
		return nil, false, err
	}
	return r, true, nil
}

func (s *SQLStore) FindRoomByName(robotID, roomName string) (*Room, bool, error) {
	row := s.db.QueryRow(s.q(roomSelectCols+` WHERE r.robot_id=? AND r.room_name=?`),
		strings.TrimSpace(robotID), strings.TrimSpace(roomName))
	r, err := s.scanRoom(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, false, nil
		}
		return nil, false, err
	}
	return r, true, nil
}

func (s *SQLStore) ListRooms(robotID, groupID, search string) ([]Room, error) {
	where := []string{"1=1"}
	args := []any{}
	if rid := strings.TrimSpace(robotID); rid != "" {
		where = append(where, "r.robot_id=?")
		args = append(args, rid)
	}
	if gid := strings.TrimSpace(groupID); gid != "" {
		if gid == "ungrouped" {
			where = append(where, "r.group_id=''")
		} else {
			where = append(where, "r.group_id=?")
			args = append(args, gid)
		}
	}
	if q := strings.TrimSpace(search); q != "" {
		where = append(where, "(r.room_name LIKE ? OR r.remark LIKE ?)")
		args = append(args, "%"+q+"%", "%"+q+"%")
	}
	query := s.q(fmt.Sprintf(`%s WHERE %s ORDER BY COALESCE(NULLIF(r.last_message_at,''), r.updated_at) DESC`,
		roomSelectCols, strings.Join(where, " AND ")))
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Room, 0, 32)
	for rows.Next() {
		r, err := s.scanRoom(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *r)
	}
	return out, rows.Err()
}

func (s *SQLStore) DeleteRoom(id string) error {
	_, err := s.db.Exec(s.q(`DELETE FROM rooms WHERE id=?`), strings.TrimSpace(id))
	return err
}

// --- Unified Bidirectional Chat Timeline (双向聊天记录) ---

func (s *SQLStore) SaveChatMessage(m ChatMessage) error {
	if strings.TrimSpace(m.ID) == "" {
		m.ID = newID("msg")
	}
	if m.CreatedAt.IsZero() {
		m.CreatedAt = time.Now().UTC()
	}
	if m.MsgType == "" {
		m.MsgType = "text"
	}
	if m.Source == "" {
		m.Source = "wecom"
	}
	if m.Status == "" {
		if m.Direction == "inbound" {
			m.Status = "received"
		} else {
			m.Status = "queued"
		}
	}
	atJSON, _ := json.Marshal(m.AtList)
	if m.AtList == nil {
		atJSON = []byte("[]")
	}
	ctxJSON, _ := json.Marshal(m.Context)
	if m.Context == nil {
		ctxJSON = []byte("[]")
	}
	cStr := m.CreatedAt.UTC().Format(time.RFC3339Nano)
	_, err := s.db.Exec(s.q(`
		INSERT INTO chat_messages(id, room_id, robot_id, room_name, direction, sender_name, msg_type, content, media_url, at_list_json, context_json, source, command_req_id, status, created_at)
		VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO NOTHING`),
		m.ID, m.RoomID, m.RobotID, m.RoomName, m.Direction, m.SenderName, m.MsgType, m.Content, m.MediaURL,
		string(atJSON), string(ctxJSON), m.Source, m.CommandReqID, m.Status, cStr,
	)
	if err == nil && m.RoomID != "" {
		preview := m.Content
		if len([]rune(preview)) > 80 {
			preview = string([]rune(preview)[:80]) + "..."
		}
		_, _ = s.db.Exec(s.q(`UPDATE rooms SET last_message=?, last_message_at=?, updated_at=? WHERE id=?`),
			preview, cStr, cStr, m.RoomID)
	}
	return err
}

func (s *SQLStore) UpdateChatMessageStatusByReqID(reqID, status string) error {
	_, err := s.db.Exec(s.q(`UPDATE chat_messages SET status=? WHERE command_req_id=?`), status, strings.TrimSpace(reqID))
	return err
}

func (s *SQLStore) ListChatMessages(roomID, robotID, roomName string, limit int) ([]ChatMessage, error) {
	if limit <= 0 || limit > 300 {
		limit = 100
	}
	where := []string{"1=1"}
	args := []any{}
	if strings.TrimSpace(roomID) != "" {
		where = append(where, "room_id=?")
		args = append(args, strings.TrimSpace(roomID))
	} else {
		if strings.TrimSpace(robotID) != "" {
			where = append(where, "robot_id=?")
			args = append(args, strings.TrimSpace(robotID))
		}
		if strings.TrimSpace(roomName) != "" {
			where = append(where, "room_name=?")
			args = append(args, strings.TrimSpace(roomName))
		}
	}
	args = append(args, limit)
	query := s.q(fmt.Sprintf(`
		SELECT id, room_id, robot_id, room_name, direction, sender_name, msg_type, content, media_url, at_list_json, context_json, source, command_req_id, status, created_at
		FROM chat_messages WHERE %s ORDER BY created_at DESC LIMIT ?`, strings.Join(where, " AND ")))
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	rev := make([]ChatMessage, 0, limit)
	for rows.Next() {
		var m ChatMessage
		var atJSON, ctxJSON, cAt string
		if err := rows.Scan(&m.ID, &m.RoomID, &m.RobotID, &m.RoomName, &m.Direction, &m.SenderName, &m.MsgType,
			&m.Content, &m.MediaURL, &atJSON, &ctxJSON, &m.Source, &m.CommandReqID, &m.Status, &cAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(atJSON), &m.AtList)
		_ = json.Unmarshal([]byte(ctxJSON), &m.Context)
		m.CreatedAt, _ = time.Parse(time.RFC3339Nano, cAt)
		rev = append(rev, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// Reverse to chronological order (oldest -> newest) for chat bubble timeline
	for i, j := 0, len(rev)-1; i < j; i, j = i+1, j-1 {
		rev[i], rev[j] = rev[j], rev[i]
	}
	return rev, nil
}

// --- Contacts CRM (联系人档案) ---

func (s *SQLStore) UpsertContact(c Contact) (*Contact, error) {
	now := time.Now().UTC()
	nowStr := now.Format(time.RFC3339Nano)
	c.RobotID = strings.TrimSpace(c.RobotID)
	c.Name = strings.TrimSpace(c.Name)
	if c.RobotID == "" || c.Name == "" {
		return nil, fmt.Errorf("robotId and name are required")
	}

	// Merge tags & rooms if contact already exists
	var exID, exRemark, exPhone, exTagsJSON, exRoomsJSON string
	if err := s.db.QueryRow(s.q(`SELECT id, remark, phone, tags_json, rooms_json FROM contacts WHERE robot_id=? AND name=?`),
		c.RobotID, c.Name).Scan(&exID, &exRemark, &exPhone, &exTagsJSON, &exRoomsJSON); err == nil && exID != "" {
		c.ID = exID
		if c.Remark == "" {
			c.Remark = exRemark
		}
		if c.Phone == "" {
			c.Phone = exPhone
		}
		var exTags, exRooms []string
		_ = json.Unmarshal([]byte(exTagsJSON), &exTags)
		_ = json.Unmarshal([]byte(exRoomsJSON), &exRooms)
		c.Tags = mergeUniqueStrings(exTags, c.Tags)
		c.Rooms = mergeUniqueStrings(exRooms, c.Rooms)
	}
	if strings.TrimSpace(c.ID) == "" {
		c.ID = newID("cnt")
	}
	if c.Source == "" {
		c.Source = "group_sync"
	}
	tagsJSON, _ := json.Marshal(c.Tags)
	if c.Tags == nil {
		tagsJSON = []byte("[]")
	}
	roomsJSON, _ := json.Marshal(c.Rooms)
	if c.Rooms == nil {
		roomsJSON = []byte("[]")
	}

	_, err := s.db.Exec(s.q(`
		INSERT INTO contacts(id, robot_id, name, remark, phone, tags_json, rooms_json, source, created_at, updated_at)
		VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			remark=excluded.remark, phone=excluded.phone, tags_json=excluded.tags_json,
			rooms_json=excluded.rooms_json, source=excluded.source, updated_at=excluded.updated_at`),
		c.ID, c.RobotID, c.Name, c.Remark, c.Phone, string(tagsJSON), string(roomsJSON), c.Source, nowStr, nowStr,
	)
	if err != nil {
		return nil, err
	}
	c.UpdatedAt = now
	return &c, nil
}

func (s *SQLStore) ListContacts(robotID, search, tag string) ([]Contact, error) {
	where := []string{"1=1"}
	args := []any{}
	if rid := strings.TrimSpace(robotID); rid != "" {
		where = append(where, "robot_id=?")
		args = append(args, rid)
	}
	if q := strings.TrimSpace(search); q != "" {
		where = append(where, "(name LIKE ? OR remark LIKE ? OR phone LIKE ?)")
		args = append(args, "%"+q+"%", "%"+q+"%", "%"+q+"%")
	}
	if t := strings.TrimSpace(tag); t != "" {
		where = append(where, "tags_json LIKE ?")
		args = append(args, "%"+t+"%")
	}
	query := s.q(fmt.Sprintf(`
		SELECT id, robot_id, name, remark, phone, tags_json, rooms_json, source, created_at, updated_at
		FROM contacts WHERE %s ORDER BY updated_at DESC LIMIT 200`, strings.Join(where, " AND ")))
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Contact, 0, 32)
	for rows.Next() {
		var c Contact
		var tagsJSON, roomsJSON, cAt, uAt string
		if err := rows.Scan(&c.ID, &c.RobotID, &c.Name, &c.Remark, &c.Phone, &tagsJSON, &roomsJSON, &c.Source, &cAt, &uAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(tagsJSON), &c.Tags)
		_ = json.Unmarshal([]byte(roomsJSON), &c.Rooms)
		c.CreatedAt, _ = time.Parse(time.RFC3339Nano, cAt)
		c.UpdatedAt, _ = time.Parse(time.RFC3339Nano, uAt)
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *SQLStore) DeleteContact(id string) error {
	_, err := s.db.Exec(s.q(`DELETE FROM contacts WHERE id=?`), strings.TrimSpace(id))
	return err
}

func mergeUniqueStrings(a, b []string) []string {
	seen := make(map[string]struct{}, len(a)+len(b))
	out := make([]string, 0, len(a)+len(b))
	for _, s := range append(a, b...) {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		if _, ok := seen[s]; !ok {
			seen[s] = struct{}{}
			out = append(out, s)
		}
	}
	return out
}
