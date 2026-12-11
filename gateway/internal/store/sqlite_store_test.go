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
		ReqID: "req-1", RobotID: "android-11", Status: "queued",
		Payload: `[{"type":203}]`, CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		t.Fatalf("SaveCommand: %v", err)
	}
	if err := st.UpdateCommandAck("req-1", true, "", 350); err != nil {
		t.Fatalf("UpdateCommandAck: %v", err)
	}

	if err := st.SaveInbound(InboundRecord{
		MessageID: "m1", RobotID: "android-11", RoomName: "1群(3)",
		AtMe: true, Spoken: "@陈晨 测试", ContextMessages: []string{"历史1"}, ImageCount: 1, ReceivedAt: now,
	}); err != nil {
		t.Fatalf("SaveInbound: %v", err)
	}
	_ = st.Close()

	// Re-open to verify true persistence across restarts
	st2, err := OpenSQLite(dbPath)
	if err != nil {
		t.Fatalf("re-open sqlite: %v", err)
	}
	defer st2.Close()

	rec, ok, err := st2.GetCommand("req-1")
	if err != nil || !ok || rec.Status != "succeeded" || rec.LatencyMs != 350 {
		t.Fatalf("unexpected persisted command: %+v ok=%v err=%v", rec, ok, err)
	}
	msgs, err := st2.ListInbounds("1群", 10)
	if err != nil || len(msgs) != 1 || msgs[0].Spoken != "@陈晨 测试" || msgs[0].ImageCount != 1 {
		t.Fatalf("unexpected persisted messages: %+v err=%v", msgs, err)
	}
}
