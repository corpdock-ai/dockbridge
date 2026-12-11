package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

// CommandRecord persists outbound command execution lifecycle.
type CommandRecord struct {
	ReqID      string    `json:"messageId"`
	RobotID    string    `json:"robotId"`
	CmdType    int       `json:"type"`
	Status     string    `json:"status"`
	ErrorMsg   string    `json:"errorReason,omitempty"`
	ResultData string    `json:"resultData,omitempty"`
	LatencyMs  int64     `json:"timeCost,omitempty"`
	Payload    string    `json:"rawMsg,omitempty"`
	CreatedAt  time.Time `json:"createTime"`
	UpdatedAt  time.Time `json:"updateTime"`
}

// InboundRecord persists received chat messages for full audit & replay.
type InboundRecord struct {
	MessageID       string    `json:"messageId"`
	RobotID         string    `json:"robotId"`
	RoomName        string    `json:"groupName"`
	SenderName      string    `json:"receivedName,omitempty"`
	AtMe            bool      `json:"atMe"`
	Spoken          string    `json:"spoken"`
	ContextMessages []string  `json:"contextMessages,omitempty"`
	ImageCount      int       `json:"imageCount"`
	ReceivedAt      time.Time `json:"createTime"`
}

// RobotConfig stores WorkTool-compatible per-robot settings.
type RobotConfig struct {
	RobotID      string    `json:"robotId"`
	OpenCallback int       `json:"openCallback"` // 0 or 1
	ReplyAll     string    `json:"replyAll"`     // "0" or "1"
	CallbackURL  string    `json:"callbackUrl,omitempty"`
	EncryptType  int       `json:"encryptType"` // 0=plain, 1=AES
	SecretKey    string    `json:"secretKey,omitempty"`
	UpdatedAt    time.Time `json:"updateTime"`
}

// CallbackBinding stores WorkTool callback URL bindings by type (0=qrcode, 1=result, 5=online, 6=offline, 7=event).
type CallbackBinding struct {
	RobotID     string    `json:"robotId"`
	Type        int       `json:"type"`
	CallBackURL string    `json:"callBackUrl"`
	UpdatedAt   time.Time `json:"updateTime"`
}

// OnlineLog records robot connect/disconnect history.
type OnlineLog struct {
	ID         int64     `json:"id"`
	RobotID    string    `json:"robotId"`
	Event      string    `json:"event"` // online | offline
	RemoteAddr string    `json:"remoteAddr,omitempty"`
	CreatedAt  time.Time `json:"createTime"`
}

// TypeStat aggregates command counts by WorkTool command type.
type TypeStat struct {
	Type      int `json:"type"`
	Total     int `json:"total"`
	Succeeded int `json:"succeeded"`
	Failed    int `json:"failed"`
}

// DashboardStats summarizes persisted gateway activity for the React Console.
type DashboardStats struct {
	TotalCommands     int        `json:"totalCommands"`
	SucceededCommands int        `json:"succeededCommands"`
	FailedCommands    int        `json:"failedCommands"`
	QueuedCommands    int        `json:"queuedCommands"`
	TotalInbounds     int        `json:"totalInbounds"`
	AvgLatencyMs      int64      `json:"avgLatencyMs"`
	TypeBreakdown     []TypeStat `json:"typeBreakdown"`
	KnownRobots       []string   `json:"knownRobots"`
}

// Store abstracts persistence so deployments can run zero-config SQLite by default
// or swap in PostgreSQL later without changing gateway logic.
type Store interface {
	SaveCommand(rec CommandRecord) error
	UpdateCommandAck(reqID string, ok bool, errMsg string, latencyMs int64, resultData string) error
	GetCommand(reqID string) (*CommandRecord, bool, error)
	ListCommands(robotID, msgID string, cmdType, page, size int) ([]CommandRecord, error)
	SaveInbound(rec InboundRecord) error
	ListInbounds(robotID, roomFilter string, page, size int) ([]InboundRecord, error)
	GetRobotConfig(robotID string) (*RobotConfig, error)
	UpsertRobotConfig(cfg RobotConfig) error
	BindCallback(robotID string, cbType int, url string) error
	ListCallbacks(robotID string) ([]CallbackBinding, error)
	DeleteCallbackByType(robotID string, cbType int) error
	RecordOnlineEvent(robotID, event, remoteAddr string) error
	ListOnlineLogs(robotID, datePrefix string, limit int) ([]OnlineLog, error)
	GetDashboardStats() (*DashboardStats, error)
	Close() error
}

// SQLiteStore implements Store using pure-Go modernc.org/sqlite (no CGO required).
type SQLiteStore struct {
	db *sql.DB
}

func OpenSQLite(dbPath string) (*SQLiteStore, error) {
	p := strings.TrimSpace(dbPath)
	if p == "" {
		p = "./data/dockbridge.db"
	}
	if p != ":memory:" {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return nil, fmt.Errorf("create db dir: %w", err)
		}
	}
	db, err := sql.Open("sqlite", p)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1)

	if _, err := db.Exec(`PRAGMA journal_mode=WAL; PRAGMA synchronous=NORMAL;`); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("configure sqlite pragmas: %w", err)
	}

	schema := `
CREATE TABLE IF NOT EXISTS command_records (
	req_id TEXT PRIMARY KEY,
	robot_id TEXT NOT NULL,
	cmd_type INTEGER NOT NULL DEFAULT 0,
	status TEXT NOT NULL,
	error_msg TEXT NOT NULL DEFAULT '',
	result_data TEXT NOT NULL DEFAULT '',
	latency_ms INTEGER NOT NULL DEFAULT 0,
	payload TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_command_records_updated ON command_records(updated_at DESC);

CREATE TABLE IF NOT EXISTS inbound_messages (
	message_id TEXT PRIMARY KEY,
	robot_id TEXT NOT NULL,
	room_name TEXT NOT NULL,
	sender_name TEXT NOT NULL DEFAULT '',
	at_me INTEGER NOT NULL DEFAULT 0,
	spoken TEXT NOT NULL DEFAULT '',
	context_json TEXT NOT NULL DEFAULT '[]',
	image_count INTEGER NOT NULL DEFAULT 0,
	received_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_inbound_messages_received ON inbound_messages(received_at DESC);
CREATE INDEX IF NOT EXISTS idx_inbound_messages_room ON inbound_messages(room_name, received_at DESC);

CREATE TABLE IF NOT EXISTS robot_configs (
	robot_id TEXT PRIMARY KEY,
	open_callback INTEGER NOT NULL DEFAULT 0,
	reply_all TEXT NOT NULL DEFAULT '0',
	callback_url TEXT NOT NULL DEFAULT '',
	encrypt_type INTEGER NOT NULL DEFAULT 0,
	secret_key TEXT NOT NULL DEFAULT '',
	updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS robot_callbacks (
	robot_id TEXT NOT NULL,
	cb_type INTEGER NOT NULL,
	callback_url TEXT NOT NULL,
	updated_at TEXT NOT NULL,
	PRIMARY KEY (robot_id, cb_type)
);

CREATE TABLE IF NOT EXISTS robot_online_logs (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	robot_id TEXT NOT NULL,
	event TEXT NOT NULL,
	remote_addr TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_online_logs_robot ON robot_online_logs(robot_id, created_at DESC);
`
	if _, err := db.Exec(schema); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("init sqlite schema: %w", err)
	}
	// Idempotent column migrations for existing databases
	_, _ = db.Exec(`ALTER TABLE command_records ADD COLUMN cmd_type INTEGER NOT NULL DEFAULT 0`)
	_, _ = db.Exec(`ALTER TABLE command_records ADD COLUMN result_data TEXT NOT NULL DEFAULT ''`)
	return &SQLiteStore{db: db}, nil
}

func (s *SQLiteStore) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *SQLiteStore) SaveCommand(rec CommandRecord) error {
	_, err := s.db.Exec(`
		INSERT INTO command_records(req_id, robot_id, cmd_type, status, error_msg, result_data, latency_ms, payload, created_at, updated_at)
		VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(req_id) DO UPDATE SET
			cmd_type=excluded.cmd_type, status=excluded.status, error_msg=excluded.error_msg,
			result_data=excluded.result_data, latency_ms=excluded.latency_ms, updated_at=excluded.updated_at`,
		rec.ReqID, rec.RobotID, rec.CmdType, rec.Status, rec.ErrorMsg, rec.ResultData, rec.LatencyMs, rec.Payload,
		rec.CreatedAt.UTC().Format(time.RFC3339Nano),
		rec.UpdatedAt.UTC().Format(time.RFC3339Nano),
	)
	return err
}

func (s *SQLiteStore) UpdateCommandAck(reqID string, ok bool, errMsg string, latencyMs int64, resultData string) error {
	status := "failed"
	if ok {
		status = "succeeded"
	}
	_, err := s.db.Exec(`
		UPDATE command_records SET status=?, error_msg=?, result_data=?, latency_ms=?, updated_at=? WHERE req_id=?`,
		status, errMsg, resultData, latencyMs, time.Now().UTC().Format(time.RFC3339Nano), reqID,
	)
	return err
}

func (s *SQLiteStore) GetCommand(reqID string) (*CommandRecord, bool, error) {
	row := s.db.QueryRow(`
		SELECT req_id, robot_id, cmd_type, status, error_msg, result_data, latency_ms, payload, created_at, updated_at
		FROM command_records WHERE req_id=?`, reqID)
	var rec CommandRecord
	var cAt, uAt string
	if err := row.Scan(&rec.ReqID, &rec.RobotID, &rec.CmdType, &rec.Status, &rec.ErrorMsg, &rec.ResultData, &rec.LatencyMs, &rec.Payload, &cAt, &uAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, false, nil
		}
		return nil, false, err
	}
	rec.CreatedAt, _ = time.Parse(time.RFC3339Nano, cAt)
	rec.UpdatedAt, _ = time.Parse(time.RFC3339Nano, uAt)
	return &rec, true, nil
}

func (s *SQLiteStore) ListCommands(robotID, msgID string, cmdType, page, size int) ([]CommandRecord, error) {
	if page < 1 {
		page = 1
	}
	if size <= 0 || size > 200 {
		size = 50
	}
	offset := (page - 1) * size

	where := []string{"1=1"}
	args := []any{}
	if rid := strings.TrimSpace(robotID); rid != "" {
		where = append(where, "robot_id=?")
		args = append(args, rid)
	}
	if mid := strings.TrimSpace(msgID); mid != "" {
		where = append(where, "req_id=?")
		args = append(args, mid)
	}
	if cmdType > 0 {
		where = append(where, "cmd_type=?")
		args = append(args, cmdType)
	}
	args = append(args, size, offset)
	q := fmt.Sprintf(`
		SELECT req_id, robot_id, cmd_type, status, error_msg, result_data, latency_ms, payload, created_at, updated_at
		FROM command_records WHERE %s ORDER BY updated_at DESC LIMIT ? OFFSET ?`, strings.Join(where, " AND "))

	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]CommandRecord, 0, size)
	for rows.Next() {
		var rec CommandRecord
		var cAt, uAt string
		if err := rows.Scan(&rec.ReqID, &rec.RobotID, &rec.CmdType, &rec.Status, &rec.ErrorMsg, &rec.ResultData, &rec.LatencyMs, &rec.Payload, &cAt, &uAt); err != nil {
			return nil, err
		}
		rec.CreatedAt, _ = time.Parse(time.RFC3339Nano, cAt)
		rec.UpdatedAt, _ = time.Parse(time.RFC3339Nano, uAt)
		out = append(out, rec)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) SaveInbound(rec InboundRecord) error {
	ctxJSON, _ := json.Marshal(rec.ContextMessages)
	atInt := 0
	if rec.AtMe {
		atInt = 1
	}
	_, err := s.db.Exec(`
		INSERT OR IGNORE INTO inbound_messages(message_id, robot_id, room_name, sender_name, at_me, spoken, context_json, image_count, received_at)
		VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		rec.MessageID, rec.RobotID, rec.RoomName, rec.SenderName, atInt, rec.Spoken,
		string(ctxJSON), rec.ImageCount, rec.ReceivedAt.UTC().Format(time.RFC3339Nano),
	)
	return err
}

func (s *SQLiteStore) ListInbounds(robotID, roomFilter string, page, size int) ([]InboundRecord, error) {
	if page < 1 {
		page = 1
	}
	if size <= 0 || size > 200 {
		size = 50
	}
	offset := (page - 1) * size

	where := []string{"1=1"}
	args := []any{}
	if rid := strings.TrimSpace(robotID); rid != "" {
		where = append(where, "robot_id=?")
		args = append(args, rid)
	}
	if f := strings.TrimSpace(roomFilter); f != "" {
		where = append(where, "(room_name LIKE ? OR sender_name LIKE ?)")
		args = append(args, "%"+f+"%", "%"+f+"%")
	}
	args = append(args, size, offset)
	q := fmt.Sprintf(`
		SELECT message_id, robot_id, room_name, sender_name, at_me, spoken, context_json, image_count, received_at
		FROM inbound_messages WHERE %s ORDER BY received_at DESC LIMIT ? OFFSET ?`, strings.Join(where, " AND "))

	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]InboundRecord, 0, size)
	for rows.Next() {
		var rec InboundRecord
		var atInt int
		var ctxJSON, rAt string
		if err := rows.Scan(&rec.MessageID, &rec.RobotID, &rec.RoomName, &rec.SenderName, &atInt, &rec.Spoken, &ctxJSON, &rec.ImageCount, &rAt); err != nil {
			return nil, err
		}
		rec.AtMe = atInt != 0
		_ = json.Unmarshal([]byte(ctxJSON), &rec.ContextMessages)
		rec.ReceivedAt, _ = time.Parse(time.RFC3339Nano, rAt)
		out = append(out, rec)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) GetRobotConfig(robotID string) (*RobotConfig, error) {
	row := s.db.QueryRow(`
		SELECT robot_id, open_callback, reply_all, callback_url, encrypt_type, secret_key, updated_at
		FROM robot_configs WHERE robot_id=?`, strings.TrimSpace(robotID))
	var cfg RobotConfig
	var uAt string
	if err := row.Scan(&cfg.RobotID, &cfg.OpenCallback, &cfg.ReplyAll, &cfg.CallbackURL, &cfg.EncryptType, &cfg.SecretKey, &uAt); err != nil {
		if err == sql.ErrNoRows {
			return &RobotConfig{RobotID: strings.TrimSpace(robotID), ReplyAll: "0"}, nil
		}
		return nil, err
	}
	cfg.UpdatedAt, _ = time.Parse(time.RFC3339Nano, uAt)
	return &cfg, nil
}

func (s *SQLiteStore) UpsertRobotConfig(cfg RobotConfig) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err := s.db.Exec(`
		INSERT INTO robot_configs(robot_id, open_callback, reply_all, callback_url, encrypt_type, secret_key, updated_at)
		VALUES(?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(robot_id) DO UPDATE SET
			open_callback=excluded.open_callback, reply_all=excluded.reply_all,
			callback_url=excluded.callback_url, encrypt_type=excluded.encrypt_type,
			secret_key=excluded.secret_key, updated_at=excluded.updated_at`,
		strings.TrimSpace(cfg.RobotID), cfg.OpenCallback, cfg.ReplyAll, cfg.CallbackURL,
		cfg.EncryptType, cfg.SecretKey, now,
	)
	return err
}

func (s *SQLiteStore) BindCallback(robotID string, cbType int, url string) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err := s.db.Exec(`
		INSERT INTO robot_callbacks(robot_id, cb_type, callback_url, updated_at)
		VALUES(?, ?, ?, ?)
		ON CONFLICT(robot_id, cb_type) DO UPDATE SET callback_url=excluded.callback_url, updated_at=excluded.updated_at`,
		strings.TrimSpace(robotID), cbType, strings.TrimSpace(url), now,
	)
	return err
}

func (s *SQLiteStore) ListCallbacks(robotID string) ([]CallbackBinding, error) {
	rows, err := s.db.Query(`
		SELECT robot_id, cb_type, callback_url, updated_at FROM robot_callbacks WHERE robot_id=? ORDER BY cb_type ASC`,
		strings.TrimSpace(robotID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]CallbackBinding, 0, 8)
	for rows.Next() {
		var b CallbackBinding
		var uAt string
		if err := rows.Scan(&b.RobotID, &b.Type, &b.CallBackURL, &uAt); err != nil {
			return nil, err
		}
		b.UpdatedAt, _ = time.Parse(time.RFC3339Nano, uAt)
		out = append(out, b)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) DeleteCallbackByType(robotID string, cbType int) error {
	_, err := s.db.Exec(`DELETE FROM robot_callbacks WHERE robot_id=? AND cb_type=?`, strings.TrimSpace(robotID), cbType)
	return err
}

func (s *SQLiteStore) RecordOnlineEvent(robotID, event, remoteAddr string) error {
	_, err := s.db.Exec(`
		INSERT INTO robot_online_logs(robot_id, event, remote_addr, created_at) VALUES(?, ?, ?, ?)`,
		strings.TrimSpace(robotID), event, remoteAddr, time.Now().UTC().Format(time.RFC3339Nano),
	)
	return err
}

func (s *SQLiteStore) ListOnlineLogs(robotID, datePrefix string, limit int) ([]OnlineLog, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var rows *sql.Rows
	var err error
	if dp := strings.TrimSpace(datePrefix); dp != "" {
		rows, err = s.db.Query(`
			SELECT id, robot_id, event, remote_addr, created_at
			FROM robot_online_logs WHERE robot_id=? AND created_at LIKE ? ORDER BY id DESC LIMIT ?`,
			strings.TrimSpace(robotID), dp+"%", limit)
	} else {
		rows, err = s.db.Query(`
			SELECT id, robot_id, event, remote_addr, created_at
			FROM robot_online_logs WHERE robot_id=? ORDER BY id DESC LIMIT ?`,
			strings.TrimSpace(robotID), limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]OnlineLog, 0, limit)
	for rows.Next() {
		var l OnlineLog
		var cAt string
		if err := rows.Scan(&l.ID, &l.RobotID, &l.Event, &l.RemoteAddr, &cAt); err != nil {
			return nil, err
		}
		l.CreatedAt, _ = time.Parse(time.RFC3339Nano, cAt)
		out = append(out, l)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) GetDashboardStats() (*DashboardStats, error) {
	stats := &DashboardStats{
		TypeBreakdown: make([]TypeStat, 0),
		KnownRobots:   make([]string, 0),
	}
	_ = s.db.QueryRow(`
		SELECT
			COUNT(*),
			COALESCE(SUM(CASE WHEN status='succeeded' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status='failed' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status='queued' THEN 1 ELSE 0 END), 0),
			COALESCE(CAST(AVG(CASE WHEN latency_ms > 0 THEN latency_ms END) AS INTEGER), 0)
		FROM command_records`).Scan(
		&stats.TotalCommands, &stats.SucceededCommands, &stats.FailedCommands, &stats.QueuedCommands, &stats.AvgLatencyMs,
	)
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM inbound_messages`).Scan(&stats.TotalInbounds)

	rows, err := s.db.Query(`
		SELECT cmd_type, COUNT(*),
			COALESCE(SUM(CASE WHEN status='succeeded' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status='failed' THEN 1 ELSE 0 END), 0)
		FROM command_records
		WHERE cmd_type > 0
		GROUP BY cmd_type
		ORDER BY COUNT(*) DESC
		LIMIT 12`)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var ts TypeStat
			if err := rows.Scan(&ts.Type, &ts.Total, &ts.Succeeded, &ts.Failed); err == nil {
				stats.TypeBreakdown = append(stats.TypeBreakdown, ts)
			}
		}
	}

	rRows, err := s.db.Query(`
		SELECT DISTINCT robot_id FROM (
			SELECT robot_id FROM command_records
			UNION SELECT robot_id FROM inbound_messages
			UNION SELECT robot_id FROM robot_configs
			UNION SELECT robot_id FROM robot_online_logs
		) WHERE robot_id != '' ORDER BY robot_id ASC`)
	if err == nil {
		defer rRows.Close()
		for rRows.Next() {
			var rid string
			if err := rRows.Scan(&rid); err == nil {
				stats.KnownRobots = append(stats.KnownRobots, rid)
			}
		}
	}
	return stats, nil
}
