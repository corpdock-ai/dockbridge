package store

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	_ "modernc.org/sqlite"
)

// SQLStore implements Store over either PostgreSQL (production recommended) or SQLite (zero-config dev/test).
type SQLStore struct {
	db     *sql.DB
	driver string // "postgres" | "sqlite"
}

// Open auto-selects PostgreSQL when dsnOrPath starts with postgres:// or postgresql://, otherwise SQLite.
func Open(dsnOrPath string) (*SQLStore, error) {
	v := strings.TrimSpace(dsnOrPath)
	lower := strings.ToLower(v)
	if strings.HasPrefix(lower, "postgres://") || strings.HasPrefix(lower, "postgresql://") {
		return OpenPostgres(v)
	}
	return OpenSQLite(v)
}

// OpenPostgres connects to a PostgreSQL 14+ database using pure-Go pgx/v5.
func OpenPostgres(dsn string) (*SQLStore, error) {
	db, err := sql.Open("pgx", strings.TrimSpace(dsn))
	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}
	db.SetMaxOpenConns(16)
	db.SetMaxIdleConns(4)
	db.SetConnMaxLifetime(30 * time.Minute)
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}
	s := &SQLStore{db: db, driver: "postgres"}
	if err := s.initSchema(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

// OpenSQLite opens a pure-Go SQLite database (zero CGO, WAL mode).
func OpenSQLite(dbPath string) (*SQLStore, error) {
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
	s := &SQLStore{db: db, driver: "sqlite"}
	if err := s.initSchema(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *SQLStore) Driver() string { return s.driver }

func (s *SQLStore) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

// q rebinds ? placeholders to $1, $2, ... for PostgreSQL.
func (s *SQLStore) q(query string) string {
	if s.driver != "postgres" {
		return query
	}
	var b strings.Builder
	b.Grow(len(query) + 16)
	idx := 1
	for i := 0; i < len(query); i++ {
		if query[i] == '?' {
			fmt.Fprintf(&b, "$%d", idx)
			idx++
		} else {
			b.WriteByte(query[i])
		}
	}
	return b.String()
}

func (s *SQLStore) initSchema() error {
	autoInc := "INTEGER PRIMARY KEY AUTOINCREMENT"
	if s.driver == "postgres" {
		autoInc = "BIGSERIAL PRIMARY KEY"
	}

	stmts := []string{
		`CREATE TABLE IF NOT EXISTS command_records (
			req_id TEXT PRIMARY KEY,
			robot_id TEXT NOT NULL,
			cmd_type INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL,
			error_msg TEXT NOT NULL DEFAULT '',
			result_data TEXT NOT NULL DEFAULT '',
			latency_ms BIGINT NOT NULL DEFAULT 0,
			payload TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_command_records_updated ON command_records(updated_at DESC)`,
		`CREATE TABLE IF NOT EXISTS inbound_messages (
			message_id TEXT PRIMARY KEY,
			robot_id TEXT NOT NULL,
			room_name TEXT NOT NULL,
			sender_name TEXT NOT NULL DEFAULT '',
			at_me INTEGER NOT NULL DEFAULT 0,
			spoken TEXT NOT NULL DEFAULT '',
			context_json TEXT NOT NULL DEFAULT '[]',
			image_count INTEGER NOT NULL DEFAULT 0,
			received_at TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_inbound_messages_received ON inbound_messages(received_at DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_inbound_messages_room ON inbound_messages(room_name, received_at DESC)`,
		`CREATE TABLE IF NOT EXISTS robot_configs (
			robot_id TEXT PRIMARY KEY,
			open_callback INTEGER NOT NULL DEFAULT 0,
			reply_all TEXT NOT NULL DEFAULT '0',
			callback_url TEXT NOT NULL DEFAULT '',
			encrypt_type INTEGER NOT NULL DEFAULT 0,
			secret_key TEXT NOT NULL DEFAULT '',
			updated_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS robot_callbacks (
			robot_id TEXT NOT NULL,
			cb_type INTEGER NOT NULL,
			callback_url TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			PRIMARY KEY (robot_id, cb_type)
		)`,
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS robot_online_logs (
			id %s,
			robot_id TEXT NOT NULL,
			event TEXT NOT NULL,
			remote_addr TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL
		)`, autoInc),
		`CREATE INDEX IF NOT EXISTS idx_online_logs_robot ON robot_online_logs(robot_id, created_at DESC)`,
		// --- v0.2.0 Enterprise Control Plane Asset Tables ---
		`CREATE TABLE IF NOT EXISTS room_groups (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL UNIQUE,
			description TEXT NOT NULL DEFAULT '',
			color TEXT NOT NULL DEFAULT '#0D9468',
			agent_name TEXT NOT NULL DEFAULT '',
			agent_webhook_url TEXT NOT NULL DEFAULT '',
			reply_mode TEXT NOT NULL DEFAULT 'at_only',
			system_prompt TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS rooms (
			id TEXT PRIMARY KEY,
			robot_id TEXT NOT NULL,
			room_name TEXT NOT NULL,
			room_type TEXT NOT NULL DEFAULT 'external_group',
			group_id TEXT NOT NULL DEFAULT '',
			remark TEXT NOT NULL DEFAULT '',
			member_count INTEGER NOT NULL DEFAULT 0,
			members_json TEXT NOT NULL DEFAULT '[]',
			qr_base64 TEXT NOT NULL DEFAULT '',
			ai_enabled INTEGER NOT NULL DEFAULT 1,
			muted INTEGER NOT NULL DEFAULT 0,
			last_message TEXT NOT NULL DEFAULT '',
			last_message_at TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			UNIQUE (robot_id, room_name)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_rooms_group ON rooms(group_id)`,
		`CREATE TABLE IF NOT EXISTS chat_messages (
			id TEXT PRIMARY KEY,
			room_id TEXT NOT NULL,
			robot_id TEXT NOT NULL,
			room_name TEXT NOT NULL,
			direction TEXT NOT NULL,
			sender_name TEXT NOT NULL DEFAULT '',
			msg_type TEXT NOT NULL DEFAULT 'text',
			content TEXT NOT NULL DEFAULT '',
			media_url TEXT NOT NULL DEFAULT '',
			at_list_json TEXT NOT NULL DEFAULT '[]',
			context_json TEXT NOT NULL DEFAULT '[]',
			source TEXT NOT NULL DEFAULT 'wecom',
			command_req_id TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'received',
			created_at TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_chat_messages_room ON chat_messages(room_id, created_at DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_chat_messages_req ON chat_messages(command_req_id)`,
		`CREATE TABLE IF NOT EXISTS contacts (
			id TEXT PRIMARY KEY,
			robot_id TEXT NOT NULL,
			name TEXT NOT NULL,
			remark TEXT NOT NULL DEFAULT '',
			phone TEXT NOT NULL DEFAULT '',
			tags_json TEXT NOT NULL DEFAULT '[]',
			rooms_json TEXT NOT NULL DEFAULT '[]',
			source TEXT NOT NULL DEFAULT 'group_sync',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			UNIQUE (robot_id, name)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_contacts_robot ON contacts(robot_id, name)`,
	}

	for _, stmt := range stmts {
		if _, err := s.db.Exec(stmt); err != nil {
			return fmt.Errorf("init %s schema: %w", s.driver, err)
		}
	}
	// Idempotent column migrations for legacy SQLite files
	if s.driver == "sqlite" {
		_, _ = s.db.Exec(`ALTER TABLE command_records ADD COLUMN cmd_type INTEGER NOT NULL DEFAULT 0`)
		_, _ = s.db.Exec(`ALTER TABLE command_records ADD COLUMN result_data TEXT NOT NULL DEFAULT ''`)
	}
	return nil
}

func newID(prefix string) string {
	var b [6]byte
	_, _ = rand.Read(b[:])
	return prefix + "_" + hex.EncodeToString(b[:])
}

func (s *SQLStore) SaveCommand(rec CommandRecord) error {
	_, err := s.db.Exec(s.q(`
		INSERT INTO command_records(req_id, robot_id, cmd_type, status, error_msg, result_data, latency_ms, payload, created_at, updated_at)
		VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(req_id) DO UPDATE SET
			cmd_type=excluded.cmd_type, status=excluded.status, error_msg=excluded.error_msg,
			result_data=excluded.result_data, latency_ms=excluded.latency_ms, updated_at=excluded.updated_at`),
		rec.ReqID, rec.RobotID, rec.CmdType, rec.Status, rec.ErrorMsg, rec.ResultData, rec.LatencyMs, rec.Payload,
		rec.CreatedAt.UTC().Format(time.RFC3339Nano),
		rec.UpdatedAt.UTC().Format(time.RFC3339Nano),
	)
	return err
}

func (s *SQLStore) UpdateCommandAck(reqID string, ok bool, errMsg string, latencyMs int64, resultData string) error {
	status := "failed"
	if ok {
		status = "succeeded"
	}
	_, err := s.db.Exec(s.q(`
		UPDATE command_records SET status=?, error_msg=?, result_data=?, latency_ms=?, updated_at=? WHERE req_id=?`),
		status, errMsg, resultData, latencyMs, time.Now().UTC().Format(time.RFC3339Nano), reqID,
	)
	return err
}

func (s *SQLStore) GetCommand(reqID string) (*CommandRecord, bool, error) {
	row := s.db.QueryRow(s.q(`
		SELECT req_id, robot_id, cmd_type, status, error_msg, result_data, latency_ms, payload, created_at, updated_at
		FROM command_records WHERE req_id=?`), reqID)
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

func (s *SQLStore) ListCommands(robotID, msgID string, cmdType, page, size int) ([]CommandRecord, error) {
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
	query := s.q(fmt.Sprintf(`
		SELECT req_id, robot_id, cmd_type, status, error_msg, result_data, latency_ms, payload, created_at, updated_at
		FROM command_records WHERE %s ORDER BY updated_at DESC LIMIT ? OFFSET ?`, strings.Join(where, " AND ")))

	rows, err := s.db.Query(query, args...)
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

func (s *SQLStore) SaveInbound(rec InboundRecord) error {
	ctxJSON, _ := json.Marshal(rec.ContextMessages)
	atInt := 0
	if rec.AtMe {
		atInt = 1
	}
	_, err := s.db.Exec(s.q(`
		INSERT INTO inbound_messages(message_id, robot_id, room_name, sender_name, at_me, spoken, context_json, image_count, received_at)
		VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(message_id) DO NOTHING`),
		rec.MessageID, rec.RobotID, rec.RoomName, rec.SenderName, atInt, rec.Spoken,
		string(ctxJSON), rec.ImageCount, rec.ReceivedAt.UTC().Format(time.RFC3339Nano),
	)
	return err
}

func (s *SQLStore) ListInbounds(robotID, roomFilter string, page, size int) ([]InboundRecord, error) {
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
	if rf := strings.TrimSpace(roomFilter); rf != "" {
		where = append(where, "room_name LIKE ?")
		args = append(args, "%"+rf+"%")
	}
	args = append(args, size, offset)
	query := s.q(fmt.Sprintf(`
		SELECT message_id, robot_id, room_name, sender_name, at_me, spoken, context_json, image_count, received_at
		FROM inbound_messages WHERE %s ORDER BY received_at DESC LIMIT ? OFFSET ?`, strings.Join(where, " AND ")))

	rows, err := s.db.Query(query, args...)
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

func (s *SQLStore) GetRobotConfig(robotID string) (*RobotConfig, error) {
	row := s.db.QueryRow(s.q(`
		SELECT robot_id, open_callback, reply_all, callback_url, encrypt_type, secret_key, updated_at
		FROM robot_configs WHERE robot_id=?`), strings.TrimSpace(robotID))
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

func (s *SQLStore) UpsertRobotConfig(cfg RobotConfig) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if cfg.ReplyAll == "" {
		cfg.ReplyAll = "0"
	}
	_, err := s.db.Exec(s.q(`
		INSERT INTO robot_configs(robot_id, open_callback, reply_all, callback_url, encrypt_type, secret_key, updated_at)
		VALUES(?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(robot_id) DO UPDATE SET
			open_callback=excluded.open_callback, reply_all=excluded.reply_all, callback_url=excluded.callback_url,
			encrypt_type=excluded.encrypt_type, secret_key=excluded.secret_key, updated_at=excluded.updated_at`),
		strings.TrimSpace(cfg.RobotID), cfg.OpenCallback, cfg.ReplyAll, cfg.CallbackURL, cfg.EncryptType, cfg.SecretKey, now,
	)
	return err
}

func (s *SQLStore) BindCallback(robotID string, cbType int, url string) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err := s.db.Exec(s.q(`
		INSERT INTO robot_callbacks(robot_id, cb_type, callback_url, updated_at)
		VALUES(?, ?, ?, ?)
		ON CONFLICT(robot_id, cb_type) DO UPDATE SET callback_url=excluded.callback_url, updated_at=excluded.updated_at`),
		strings.TrimSpace(robotID), cbType, strings.TrimSpace(url), now,
	)
	return err
}

func (s *SQLStore) ListCallbacks(robotID string) ([]CallbackBinding, error) {
	rows, err := s.db.Query(s.q(`
		SELECT robot_id, cb_type, callback_url, updated_at FROM robot_callbacks WHERE robot_id=? ORDER BY cb_type ASC`),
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

func (s *SQLStore) DeleteCallbackByType(robotID string, cbType int) error {
	_, err := s.db.Exec(s.q(`DELETE FROM robot_callbacks WHERE robot_id=? AND cb_type=?`), strings.TrimSpace(robotID), cbType)
	return err
}

func (s *SQLStore) RecordOnlineEvent(robotID, event, remoteAddr string) error {
	_, err := s.db.Exec(s.q(`
		INSERT INTO robot_online_logs(robot_id, event, remote_addr, created_at) VALUES(?, ?, ?, ?)`),
		strings.TrimSpace(robotID), event, remoteAddr, time.Now().UTC().Format(time.RFC3339Nano),
	)
	return err
}

func (s *SQLStore) ListOnlineLogs(robotID, datePrefix string, limit int) ([]OnlineLog, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var rows *sql.Rows
	var err error
	if dp := strings.TrimSpace(datePrefix); dp != "" {
		rows, err = s.db.Query(s.q(`
			SELECT id, robot_id, event, remote_addr, created_at
			FROM robot_online_logs WHERE robot_id=? AND created_at LIKE ? ORDER BY id DESC LIMIT ?`),
			strings.TrimSpace(robotID), dp+"%", limit)
	} else {
		rows, err = s.db.Query(s.q(`
			SELECT id, robot_id, event, remote_addr, created_at
			FROM robot_online_logs WHERE robot_id=? ORDER BY id DESC LIMIT ?`),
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

func (s *SQLStore) GetDashboardStats() (*DashboardStats, error) {
	stats := &DashboardStats{
		DBDriver:      s.driver,
		TypeBreakdown: make([]TypeStat, 0),
		KnownRobots:   make([]string, 0),
	}
	_ = s.db.QueryRow(`
		SELECT
			COUNT(*),
			COALESCE(SUM(CASE WHEN status='succeeded' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status='failed' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status='queued' THEN 1 ELSE 0 END), 0),
			COALESCE(CAST(AVG(CASE WHEN latency_ms > 0 THEN latency_ms END) AS BIGINT), 0)
		FROM command_records`).Scan(
		&stats.TotalCommands, &stats.SucceededCommands, &stats.FailedCommands, &stats.QueuedCommands, &stats.AvgLatencyMs,
	)
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM inbound_messages`).Scan(&stats.TotalInbounds)
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM room_groups`).Scan(&stats.TotalGroups)
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM rooms`).Scan(&stats.TotalRooms)
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM chat_messages`).Scan(&stats.TotalChatMessages)
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM contacts`).Scan(&stats.TotalContacts)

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
			UNION SELECT robot_id FROM rooms
		) t WHERE robot_id != '' ORDER BY robot_id ASC`)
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
