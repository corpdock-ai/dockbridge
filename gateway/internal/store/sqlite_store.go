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
	ReqID     string    `json:"req_id"`
	RobotID   string    `json:"robot_id"`
	Status    string    `json:"status"`
	ErrorMsg  string    `json:"error_msg,omitempty"`
	LatencyMs int64     `json:"latency_ms,omitempty"`
	Payload   string    `json:"payload,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// InboundRecord persists received chat messages for full audit & replay.
type InboundRecord struct {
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

// Store abstracts persistence so deployments can run zero-config SQLite by default
// or swap in PostgreSQL later without changing gateway logic.
type Store interface {
	SaveCommand(rec CommandRecord) error
	UpdateCommandAck(reqID string, ok bool, errMsg string, latencyMs int64) error
	GetCommand(reqID string) (*CommandRecord, bool, error)
	ListCommands(limit int) ([]CommandRecord, error)
	SaveInbound(rec InboundRecord) error
	ListInbounds(roomFilter string, limit int) ([]InboundRecord, error)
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
	// Single-writer pool avoids SQLITE_BUSY under concurrent goroutines.
	db.SetMaxOpenConns(1)

	if _, err := db.Exec(`PRAGMA journal_mode=WAL; PRAGMA synchronous=NORMAL;`); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("configure sqlite pragmas: %w", err)
	}

	schema := `
CREATE TABLE IF NOT EXISTS command_records (
	req_id TEXT PRIMARY KEY,
	robot_id TEXT NOT NULL,
	status TEXT NOT NULL,
	error_msg TEXT NOT NULL DEFAULT '',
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
`
	if _, err := db.Exec(schema); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("init sqlite schema: %w", err)
	}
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
		INSERT INTO command_records(req_id, robot_id, status, error_msg, latency_ms, payload, created_at, updated_at)
		VALUES(?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(req_id) DO UPDATE SET
			status=excluded.status, error_msg=excluded.error_msg,
			latency_ms=excluded.latency_ms, updated_at=excluded.updated_at`,
		rec.ReqID, rec.RobotID, rec.Status, rec.ErrorMsg, rec.LatencyMs, rec.Payload,
		rec.CreatedAt.UTC().Format(time.RFC3339Nano),
		rec.UpdatedAt.UTC().Format(time.RFC3339Nano),
	)
	return err
}

func (s *SQLiteStore) UpdateCommandAck(reqID string, ok bool, errMsg string, latencyMs int64) error {
	status := "failed"
	if ok {
		status = "succeeded"
	}
	_, err := s.db.Exec(`
		UPDATE command_records SET status=?, error_msg=?, latency_ms=?, updated_at=? WHERE req_id=?`,
		status, errMsg, latencyMs, time.Now().UTC().Format(time.RFC3339Nano), reqID,
	)
	return err
}

func (s *SQLiteStore) GetCommand(reqID string) (*CommandRecord, bool, error) {
	row := s.db.QueryRow(`
		SELECT req_id, robot_id, status, error_msg, latency_ms, payload, created_at, updated_at
		FROM command_records WHERE req_id=?`, reqID)
	var rec CommandRecord
	var cAt, uAt string
	if err := row.Scan(&rec.ReqID, &rec.RobotID, &rec.Status, &rec.ErrorMsg, &rec.LatencyMs, &rec.Payload, &cAt, &uAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, false, nil
		}
		return nil, false, err
	}
	rec.CreatedAt, _ = time.Parse(time.RFC3339Nano, cAt)
	rec.UpdatedAt, _ = time.Parse(time.RFC3339Nano, uAt)
	return &rec, true, nil
}

func (s *SQLiteStore) ListCommands(limit int) ([]CommandRecord, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := s.db.Query(`
		SELECT req_id, robot_id, status, error_msg, latency_ms, payload, created_at, updated_at
		FROM command_records ORDER BY updated_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]CommandRecord, 0, limit)
	for rows.Next() {
		var rec CommandRecord
		var cAt, uAt string
		if err := rows.Scan(&rec.ReqID, &rec.RobotID, &rec.Status, &rec.ErrorMsg, &rec.LatencyMs, &rec.Payload, &cAt, &uAt); err != nil {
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

func (s *SQLiteStore) ListInbounds(roomFilter string, limit int) ([]InboundRecord, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var rows *sql.Rows
	var err error
	if f := strings.TrimSpace(roomFilter); f != "" {
		rows, err = s.db.Query(`
			SELECT message_id, robot_id, room_name, sender_name, at_me, spoken, context_json, image_count, received_at
			FROM inbound_messages WHERE room_name LIKE ? ORDER BY received_at DESC LIMIT ?`, "%"+f+"%", limit)
	} else {
		rows, err = s.db.Query(`
			SELECT message_id, robot_id, room_name, sender_name, at_me, spoken, context_json, image_count, received_at
			FROM inbound_messages ORDER BY received_at DESC LIMIT ?`, limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]InboundRecord, 0, limit)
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
