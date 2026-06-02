package engine

import (
	"time"

	"impulse/graph-engine/internal/config"
	"impulse/graph-engine/internal/event"
)

type Stage string

const (
	Fresh        Stage = "fresh"
	Registered   Stage = "registered"
	InDungeon    Stage = "in_dungeon"
	OnBoss       Stage = "on_boss"
	Finished     Stage = "finished"
	Failed       Stage = "failed"
	Disqualified Stage = "disqualified"
)

type Player struct {
	ID              int
	Stage           Stage
	HP              int
	Floor           int
	MonstersKilled  int
	FloorsCleared   int
	EnteredAt       time.Duration
	LeftAt          time.Duration
	FloorStartedAt  time.Duration
	FloorKills      []int
	FloorCleared    []bool
	FloorElapsed    []time.Duration
	FloorEnteredAt  time.Duration
	TotalFloorClear time.Duration
	BossEnteredAt   time.Duration
	BossElapsed     time.Duration
	BossKilledAt    time.Duration
	BossKilled      bool
}

type Engine struct {
	cfg      config.Config
	openAt   time.Duration
	closeAt  time.Duration
	players  map[int]*Player
	order    []int
	rules    []Rule
	messages []string
}

type Rule struct {
	EventID int
	From    []Stage
	Guard   func(*Engine, *Player, event.Event) bool
	Apply   func(*Engine, *Player, event.Event)
}

func (e *Engine) player(id int) *Player {
	if p, ok := e.players[id]; ok {
		return p
	}

	p := &Player{ID: id, Stage: Fresh, HP: 100}
	e.players[id] = p
	e.order = append(e.order, id)
	return p
}

func (e *Engine) monsterFloors() int {
	if e.cfg.Floors <= 1 {
		return 0
	}
	return e.cfg.Floors - 1
}

func (e *Engine) floorIsClear(p *Player) bool {
	if p.Floor > e.monsterFloors() {
		return true
	}
	return p.FloorCleared[p.Floor]
}

func (e *Engine) enterFloor(p *Player, at time.Duration) {
	if p.Floor <= e.monsterFloors() && !p.FloorCleared[p.Floor] {
		p.FloorEnteredAt = at
	}
}

func (e *Engine) leaveFloor(p *Player, at time.Duration) {
	if p.Floor > e.monsterFloors() || p.FloorCleared[p.Floor] || p.FloorEnteredAt == 0 {
		return
	}

	p.FloorElapsed[p.Floor] += at - p.FloorEnteredAt
	p.FloorEnteredAt = 0
}

func (e *Engine) clearFloor(p *Player, at time.Duration) {
	if p.FloorCleared[p.Floor] {
		return
	}

	if p.FloorEnteredAt != 0 {
		p.FloorElapsed[p.Floor] += at - p.FloorEnteredAt
		p.FloorEnteredAt = 0
	}

	p.FloorCleared[p.Floor] = true
	p.FloorsCleared++
	p.TotalFloorClear += p.FloorElapsed[p.Floor]
}

func (e *Engine) enterBoss(p *Player, at time.Duration) {
	p.BossEnteredAt = at
}

func (e *Engine) leaveBoss(p *Player, at time.Duration) {
	if p.BossEnteredAt == 0 {
		return
	}

	p.BossElapsed += at - p.BossEnteredAt
	p.BossEnteredAt = 0
}

func terminal(stage Stage) bool {
	return stage == Finished || stage == Failed || stage == Disqualified
}

func active(stage Stage) bool {
	return stage == InDungeon || stage == OnBoss
}
