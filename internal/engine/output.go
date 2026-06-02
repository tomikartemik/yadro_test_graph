package engine

import (
	"fmt"
	"strings"
	"time"

	"impulse/graph-engine/internal/event"
	"impulse/graph-engine/internal/report"
)

func (e *Engine) Output() string {
	reports := make([]report.PlayerReport, 0, len(e.players))
	for _, id := range e.order {
		reports = append(reports, e.buildReport(e.players[id]))
	}

	var out strings.Builder
	out.WriteString(strings.Join(e.messages, "\n"))
	if len(e.messages) > 0 {
		out.WriteByte('\n')
	}
	out.WriteString(report.Format(reports))
	return out.String()
}

func (e *Engine) buildReport(p *Player) report.PlayerReport {
	state := "FAIL"
	if p.Stage == Disqualified {
		state = "DISQUAL"
	} else if p.FloorsCleared == e.monsterFloors() && p.BossKilled {
		state = "SUCCESS"
	}

	leftAt := p.LeftAt
	if (p.Stage == InDungeon || p.Stage == OnBoss) && leftAt == 0 {
		leftAt = e.closeAt
	}

	total := time.Duration(0)
	if p.EnteredAt > 0 && leftAt >= p.EnteredAt {
		total = leftAt - p.EnteredAt
	}

	avgFloor := time.Duration(0)
	if p.FloorsCleared > 0 {
		avgFloor = p.TotalFloorClear / time.Duration(p.FloorsCleared)
	}

	bossTime := time.Duration(0)
	if p.BossKilled {
		bossTime = p.BossElapsed
	}

	return report.PlayerReport{
		State:        state,
		PlayerID:     p.ID,
		TotalTime:    total,
		AvgFloorTime: avgFloor,
		BossTime:     bossTime,
		HP:           p.HP,
	}
}

func (e *Engine) say(at time.Duration, format string, args ...any) {
	e.messages = append(e.messages, fmt.Sprintf("[%s] %s", event.FormatClock(at), fmt.Sprintf(format, args...)))
}
