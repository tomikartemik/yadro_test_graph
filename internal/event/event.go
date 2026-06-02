package event

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	Register       = 1
	EnterDungeon   = 2
	KillMonster    = 3
	NextFloor      = 4
	PreviousFloor  = 5
	EnterBossFloor = 6
	KillBoss       = 7
	LeaveDungeon   = 8
	CannotContinue = 9
	Heal           = 10
	TakeDamage     = 11
)

type Event struct {
	At       time.Duration
	PlayerID int
	ID       int
	Extra    string
	ExtraInt int
}

func Load(path string) ([]Event, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var events []Event
	scanner := bufio.NewScanner(file)
	line := 0
	for scanner.Scan() {
		line++
		raw := strings.TrimSpace(scanner.Text())
		if raw == "" {
			continue
		}

		e, err := Parse(raw)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		events = append(events, e)
	}

	return events, scanner.Err()
}

func Parse(line string) (Event, error) {
	parts := strings.Fields(line)
	if len(parts) < 3 {
		return Event{}, fmt.Errorf("expected at least 3 fields")
	}

	at, err := ParseClock(strings.Trim(parts[0], "[]"))
	if err != nil {
		return Event{}, err
	}

	playerID, err := strconv.Atoi(parts[1])
	if err != nil {
		return Event{}, fmt.Errorf("bad player id: %w", err)
	}

	id, err := strconv.Atoi(parts[2])
	if err != nil {
		return Event{}, fmt.Errorf("bad event id: %w", err)
	}

	e := Event{At: at, PlayerID: playerID, ID: id}
	if len(parts) > 3 {
		e.Extra = strings.Join(parts[3:], " ")
		e.ExtraInt, _ = strconv.Atoi(parts[3])
	}

	return e, nil
}

func ParseClock(value string) (time.Duration, error) {
	t, err := time.Parse("15:04:05", value)
	if err != nil {
		return 0, err
	}

	return time.Duration(t.Hour())*time.Hour +
		time.Duration(t.Minute())*time.Minute +
		time.Duration(t.Second())*time.Second, nil
}

func FormatClock(value time.Duration) string {
	total := int(value.Seconds())
	h := total / 3600
	m := (total % 3600) / 60
	s := total % 60
	return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
}
