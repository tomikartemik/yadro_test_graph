package report_test

import (
	"testing"
	"time"

	"impulse/graph-engine/internal/report"
)

func TestFormatSortsReportsByPlayerID(t *testing.T) {
	got := report.Format([]report.PlayerReport{
		{State: "FAIL", PlayerID: 2, HP: 0},
		{State: "SUCCESS", PlayerID: 1, TotalTime: time.Minute, AvgFloorTime: 2 * time.Minute, BossTime: 3 * time.Minute, HP: 50},
	})

	want := "Final report:\n[SUCCESS] 1 [00:01:00, 00:02:00, 00:03:00] HP:50\n[FAIL] 2 [00:00:00, 00:00:00, 00:00:00] HP:0"
	if got != want {
		t.Fatalf("unexpected report\n--- got ---\n%s\n--- want ---\n%s", got, want)
	}
}
