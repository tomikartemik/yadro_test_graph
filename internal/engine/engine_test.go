package engine_test

import (
	"os"
	"strings"
	"testing"

	"impulse/graph-engine/internal/config"
	"impulse/graph-engine/internal/engine"
	"impulse/graph-engine/internal/event"
)

func TestReadmeExample(t *testing.T) {
	assertGolden(t, "../../testdata/scenarios/default.events", "../../testdata/scenarios/default.expected.txt")
}

func TestPreparedScenarios(t *testing.T) {
	cases := []struct {
		name     string
		events   string
		expected string
	}{
		{
			name:     "success",
			events:   "../../testdata/scenarios/success.events",
			expected: "../../testdata/scenarios/success.expected.txt",
		},
		{
			name:     "death",
			events:   "../../testdata/scenarios/death.events",
			expected: "../../testdata/scenarios/death.expected.txt",
		},
		{
			name:     "invalid",
			events:   "../../testdata/scenarios/invalid.events",
			expected: "../../testdata/scenarios/invalid.expected.txt",
		},
		{
			name:     "heal_damage",
			events:   "../../testdata/scenarios/heal_damage.events",
			expected: "../../testdata/scenarios/heal_damage.expected.txt",
		},
		{
			name:     "boss_after_close",
			events:   "../../testdata/scenarios/boss_after_close.events",
			expected: "../../testdata/scenarios/boss_after_close.expected.txt",
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			assertGolden(t, tt.events, tt.expected)
		})
	}
}

func TestFiveLevelsScenarios(t *testing.T) {
	cases := []struct {
		name     string
		events   string
		expected string
	}{
		{
			name:     "incomplete",
			events:   "../../testdata/scenarios/5_levels_incomplete.events",
			expected: "../../testdata/scenarios/5_levels_incomplete.expected.txt",
		},
		{
			name:     "backtrack_success",
			events:   "../../testdata/scenarios/5_levels_backtrack_success.events",
			expected: "../../testdata/scenarios/5_levels_backtrack_success.expected.txt",
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			assertGoldenWithConfig(t, "../../testdata/configs/5_levels.json", tt.events, tt.expected)
		})
	}
}

func TestHealthIsCappedAtOneHundred(t *testing.T) {
	out, err := engine.Run(testConfig(), []event.Event{
		at("14:00:00", 1, event.Register, 0),
		at("14:10:00", 1, event.EnterDungeon, 0),
		at("14:11:00", 1, event.TakeDamage, 30),
		at("14:12:00", 1, event.Heal, 80),
		at("14:13:00", 1, event.LeaveDungeon, 0),
	})
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(out, "[FAIL] 1 [00:03:00, 00:00:00, 00:00:00] HP:100") {
		t.Fatalf("expected capped hp in report, got:\n%s", out)
	}
}

func TestOpenDungeonUsesCloseTimeForUnfinishedRun(t *testing.T) {
	out, err := engine.Run(testConfig(), []event.Event{
		at("14:00:00", 1, event.Register, 0),
		at("14:10:00", 1, event.EnterDungeon, 0),
	})
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(out, "[FAIL] 1 [01:55:00, 00:00:00, 00:00:00] HP:100") {
		t.Fatalf("expected close time in report, got:\n%s", out)
	}
}

func TestEventsAfterCloseAreIgnoredForActivePlayer(t *testing.T) {
	cfg := config.Config{Floors: 2, Monsters: 2, OpenAt: "14:05:00", Duration: 1}
	out, err := engine.Run(cfg, []event.Event{
		at("14:00:00", 1, event.Register, 0),
		at("14:10:00", 1, event.EnterDungeon, 0),
		at("15:05:00", 1, event.KillMonster, 0),
		at("15:06:00", 1, event.LeaveDungeon, 0),
	})
	if err != nil {
		t.Fatal(err)
	}

	assertNotContains(t, out, "[15:05:00] Player [1] killed the monster")
	assertNotContains(t, out, "[15:06:00] Player [1] left the dungeon")
	assertContains(t, out, "[FAIL] 1 [00:55:00, 00:00:00, 00:00:00] HP:100")
}

func TestUnregisteredPlayerIsDisqualifiedAndFutureEventsAreIgnored(t *testing.T) {
	out, err := engine.Run(testConfig(), []event.Event{
		at("14:10:00", 7, event.EnterDungeon, 0),
		at("14:11:00", 7, event.Register, 0),
		at("14:12:00", 7, event.EnterDungeon, 0),
	})
	if err != nil {
		t.Fatal(err)
	}

	assertContains(t, out, "[14:10:00] Player [7] is disqualified")
	assertNotContains(t, out, "[14:11:00] Player [7] registered")
	assertNotContains(t, out, "[14:12:00] Player [7] entered the dungeon")
	assertContains(t, out, "[DISQUAL] 7 [00:00:00, 00:00:00, 00:00:00] HP:100")
}

func TestEnterBeforeOpenAndAtCloseTimeIsImpossible(t *testing.T) {
	out, err := engine.Run(testConfig(), []event.Event{
		at("14:00:00", 1, event.Register, 0),
		at("14:04:59", 1, event.EnterDungeon, 0),
		at("16:05:00", 1, event.EnterDungeon, 0),
	})
	if err != nil {
		t.Fatal(err)
	}

	assertContains(t, out, "[14:04:59] Player [1] makes imposible move [2]")
	assertContains(t, out, "[16:05:00] Player [1] makes imposible move [2]")
	assertContains(t, out, "[FAIL] 1 [00:00:00, 00:00:00, 00:00:00] HP:100")
}

func TestDeathStopsFurtherEvents(t *testing.T) {
	out, err := engine.Run(testConfig(), []event.Event{
		at("14:00:00", 1, event.Register, 0),
		at("14:10:00", 1, event.EnterDungeon, 0),
		at("14:11:00", 1, event.TakeDamage, 120),
		at("14:12:00", 1, event.Heal, 50),
		at("14:13:00", 1, event.LeaveDungeon, 0),
	})
	if err != nil {
		t.Fatal(err)
	}

	assertContains(t, out, "[14:11:00] Player [1] is dead")
	assertNotContains(t, out, "[14:12:00] Player [1] has restored")
	assertNotContains(t, out, "[14:13:00] Player [1] left the dungeon")
	assertContains(t, out, "[FAIL] 1 [00:01:00, 00:00:00, 00:00:00] HP:0")
}

func TestCannotContinueMarksDisqualified(t *testing.T) {
	out, err := engine.Run(testConfig(), []event.Event{
		at("14:00:00", 1, event.Register, 0),
		at("14:10:00", 1, event.EnterDungeon, 0),
		atExtra("14:11:00", 1, event.CannotContinue, "network timeout"),
		at("14:12:00", 1, event.TakeDamage, 10),
	})
	if err != nil {
		t.Fatal(err)
	}

	assertContains(t, out, "[14:11:00] Player [1] cannot continue due to [network timeout]")
	assertNotContains(t, out, "[14:12:00] Player [1] recieved [10] of damage")
	assertContains(t, out, "[DISQUAL] 1 [00:01:00, 00:00:00, 00:00:00] HP:100")
}

func TestImpossibleDungeonMoves(t *testing.T) {
	out, err := engine.Run(testConfig(), []event.Event{
		at("14:00:00", 1, event.Register, 0),
		at("14:10:00", 1, event.EnterDungeon, 0),
		at("14:11:00", 1, event.KillBoss, 0),
		at("14:12:00", 1, event.NextFloor, 0),
		at("14:13:00", 1, 99, 0),
	})
	if err != nil {
		t.Fatal(err)
	}

	assertContains(t, out, "[14:11:00] Player [1] makes imposible move [7]")
	assertContains(t, out, "[14:12:00] Player [1] makes imposible move [4]")
	assertContains(t, out, "[14:13:00] Player [1] makes imposible move [99]")
}

func TestSuccessfulRunThroughBoss(t *testing.T) {
	out, err := engine.Run(testConfig(), []event.Event{
		at("14:00:00", 1, event.Register, 0),
		at("14:10:00", 1, event.EnterDungeon, 0),
		at("14:12:00", 1, event.KillMonster, 0),
		at("14:15:00", 1, event.KillMonster, 0),
		at("14:16:00", 1, event.NextFloor, 0),
		at("14:17:00", 1, event.EnterBossFloor, 0),
		at("14:22:00", 1, event.KillBoss, 0),
		at("14:25:00", 1, event.LeaveDungeon, 0),
	})
	if err != nil {
		t.Fatal(err)
	}

	assertContains(t, out, "[SUCCESS] 1 [00:15:00, 00:05:00, 00:05:00] HP:100")
}

func TestBacktrackingKeepsMonsterProgressPerFloor(t *testing.T) {
	cfg := config.Config{Floors: 5, Monsters: 5, OpenAt: "10:00:00", Duration: 4}
	out, err := engine.Run(cfg, []event.Event{
		at("10:00:00", 1, event.Register, 0),
		at("10:01:00", 1, event.EnterDungeon, 0),
		at("10:02:00", 1, event.KillMonster, 0),
		at("10:03:00", 1, event.KillMonster, 0),
		at("10:04:00", 1, event.KillMonster, 0),
		at("10:05:00", 1, event.KillMonster, 0),
		at("10:06:00", 1, event.KillMonster, 0),
		at("10:07:00", 1, event.NextFloor, 0),
		at("10:08:00", 1, event.KillMonster, 0),
		at("10:09:00", 1, event.KillMonster, 0),
		at("10:10:00", 1, event.PreviousFloor, 0),
		at("10:11:00", 1, event.NextFloor, 0),
		at("10:12:00", 1, event.KillMonster, 0),
		at("10:13:00", 1, event.KillMonster, 0),
		at("10:14:00", 1, event.KillMonster, 0),
		at("10:15:00", 1, event.NextFloor, 0),
	})
	if err != nil {
		t.Fatal(err)
	}

	assertContains(t, out, "[10:15:00] Player [1] went to the next floor")
	assertNotContains(t, out, "[10:15:00] Player [1] makes imposible move [4]")
}

func testConfig() config.Config {
	return config.Config{Floors: 2, Monsters: 2, OpenAt: "14:05:00", Duration: 2}
}

func at(clock string, playerID int, id int, extra int) event.Event {
	parsed, err := event.ParseClock(clock)
	if err != nil {
		panic(err)
	}

	return event.Event{At: parsed, PlayerID: playerID, ID: id, ExtraInt: extra}
}

func atExtra(clock string, playerID int, id int, extra string) event.Event {
	parsed, err := event.ParseClock(clock)
	if err != nil {
		panic(err)
	}

	return event.Event{At: parsed, PlayerID: playerID, ID: id, Extra: extra}
}

func assertContains(t *testing.T, out string, want string) {
	t.Helper()
	if !strings.Contains(out, want) {
		t.Fatalf("expected output to contain %q\n%s", want, out)
	}
}

func assertNotContains(t *testing.T, out string, unwanted string) {
	t.Helper()
	if strings.Contains(out, unwanted) {
		t.Fatalf("expected output not to contain %q\n%s", unwanted, out)
	}
}

func assertGolden(t *testing.T, eventsPath string, expectedPath string) {
	t.Helper()
	assertGoldenWithConfig(t, "../../testdata/configs/default.json", eventsPath, expectedPath)
}

func assertGoldenWithConfig(t *testing.T, configPath string, eventsPath string, expectedPath string) {
	t.Helper()

	cfg, err := config.Load(configPath)
	if err != nil {
		t.Fatal(err)
	}

	events, err := event.Load(eventsPath)
	if err != nil {
		t.Fatal(err)
	}

	got, err := engine.Run(cfg, events)
	if err != nil {
		t.Fatal(err)
	}

	expected, err := os.ReadFile(expectedPath)
	if err != nil {
		t.Fatal(err)
	}

	if strings.TrimSpace(got) != strings.TrimSpace(string(expected)) {
		t.Fatalf("unexpected output\n--- got ---\n%s\n--- expected ---\n%s", got, expected)
	}
}
