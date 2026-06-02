package event_test

import (
	"testing"
	"time"

	"impulse/graph-engine/internal/event"
)

func TestParseEventWithNumericExtra(t *testing.T) {
	got, err := event.Parse("[14:27:00] 2 11 60")
	if err != nil {
		t.Fatal(err)
	}

	if got.PlayerID != 2 || got.ID != event.TakeDamage || got.Extra != "60" || got.ExtraInt != 60 {
		t.Fatalf("unexpected event: %+v", got)
	}

	if event.FormatClock(got.At) != "14:27:00" {
		t.Fatalf("unexpected time: %s", event.FormatClock(got.At))
	}
}

func TestParseEventWithMultiWordExtra(t *testing.T) {
	got, err := event.Parse("[14:11:00] 1 9 network timeout")
	if err != nil {
		t.Fatal(err)
	}

	if got.PlayerID != 1 || got.ID != event.CannotContinue || got.Extra != "network timeout" || got.ExtraInt != 0 {
		t.Fatalf("unexpected event: %+v", got)
	}
}

func TestParseRejectsBadInput(t *testing.T) {
	cases := []string{
		"",
		"[14:00:00] 1",
		"[bad-time] 1 1",
		"[14:00:00] bad 1",
		"[14:00:00] 1 bad",
	}

	for _, line := range cases {
		t.Run(line, func(t *testing.T) {
			if _, err := event.Parse(line); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestFormatClock(t *testing.T) {
	got := event.FormatClock(2*time.Hour + 3*time.Minute + 4*time.Second)
	if got != "02:03:04" {
		t.Fatalf("unexpected formatted clock: %s", got)
	}
}
