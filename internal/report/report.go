package report

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"impulse/graph-engine/internal/event"
)

type PlayerReport struct {
	State        string
	PlayerID     int
	TotalTime    time.Duration
	AvgFloorTime time.Duration
	BossTime     time.Duration
	HP           int
}

func Format(reports []PlayerReport) string {
	sort.Slice(reports, func(i, j int) bool {
		return reports[i].PlayerID < reports[j].PlayerID
	})

	var out strings.Builder
	out.WriteString("Final report:\n")
	for i, r := range reports {
		if i > 0 {
			out.WriteByte('\n')
		}
		out.WriteString(fmt.Sprintf(
			"[%s] %d [%s, %s, %s] HP:%d",
			r.State,
			r.PlayerID,
			event.FormatClock(r.TotalTime),
			event.FormatClock(r.AvgFloorTime),
			event.FormatClock(r.BossTime),
			r.HP,
		))
	}
	return out.String()
}
