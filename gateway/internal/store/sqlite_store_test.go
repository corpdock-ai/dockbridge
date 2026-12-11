package store

import (
	"path/filepath"
	"testing"
	"time"
)

func TestSQLiteStorePersistenceAndFilter(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "dockbridge.db")
	st, err := OpenSQLite(dbPath)
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}

	now := time.Now().UTC()
	if err := st.SaveCommand(CommandRecord{
		ReqID: "req-1", RobotID: "android-11", CmdType: 203, Status: "queued",
		Payload: `[{"type":203}]`, CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		t.Fatalf("SaveCommand: %v", err)
	}
	if err := st.UpdateCommandAck("req-1", true, "", 350, `{"battery":88}`); err != nil {
		t.Fatalf("UpdateCommandAck: %v", err)
	}
	if err := st.SaveInbound(InboundRecord{
		MessageID: "m1", RobotID: "android-11", RoomName: "1群(3)",
		AtMe: true, Spoken: "@陈晨 测试", ContextMessages: []string{"历史1"}, ImageCount: 1, ReceivedAt: now,
	}); err != nil {
		t.Fatalf("SaveInbound: %v", err)
	}
	if err := st.UpsertRobotConfig(RobotConfig{
		RobotID: "android-11", OpenCallback: 1, ReplyAll: "1", CallbackURL: "http://example.com/qa", EncryptType: 1, SecretKey: "sec",
	}); err != nil {
		t.Fatalf("UpsertRobotConfig: %v", err)
	}
	if err := st.BindCallback("android-11", 1, "http://example.com/result"); err != nil {
		t.Fatalf("BindCallback: %v", err)
	}
	if err := st.RecordOnlineEvent("android-11", "online", "127.0.0.1:1234"); err != nil {
		t.Fatalf("RecordOnlineEvent: %v", err)
	}
	_ = st.Close()

	// Re-open to verify true persistence across restarts
	st2, err := OpenSQLite(dbPath)
	if err != nil {
		t.Fatalf("re-open sqlite: %v", err)
	}
	defer st2.Close()

	rec, ok, err := st2.GetCommand("req-1")
	if err != nil || !ok || rec.Status != "succeeded" || rec.LatencyMs != 350 || rec.CmdType != 203 || rec.ResultData != `{"battery":88}` {
		t.Fatalf("unexpected persisted command: %+v ok=%v err=%v", rec, ok, err)
	}
	msgs, err := st2.ListInbounds("android-11", "1群", 1, 10)
	if err != nil || len(msgs) != 1 || msgs[0].Spoken != "@陈晨 测试" || msgs[0].ImageCount != 1 {
		t.Fatalf("unexpected persisted messages: %+v err=%v", msgs, err)
	}
	cfg, err := st2.GetRobotConfig("android-11")
	if err != nil || cfg.OpenCallback != 1 || cfg.CallbackURL != "http://example.com/qa" {
		t.Fatalf("unexpected robot config: %+v err=%v", cfg, err)
	}
	cbs, err := st2.ListCallbacks("android-11")
	if err != nil || len(cbs) != 1 || cbs[0].Type != 1 {
		t.Fatalf("unexpected callbacks: %+v err=%v", cbs, err)
	}
	logs, err := st2.ListOnlineLogs("android-11", "", 10)
	if err != nil || len(logs) != 1 || logs[0].Event != "online" {
		t.Fatalf("unexpected online logs: %+v err=%v", logs, err)
	}
	if err := st2.DeleteCallbackByType("android-11", 1); err != nil {
		t.Fatalf("DeleteCallbackByType: %v", err)
	}
	cbs2, _ := st2.ListCallbacks("android-11")
	if len(cbs2) != 0 {
		t.Fatalf("expected 0 callbacks after delete, got %d", len(cbs2))
	}
}
