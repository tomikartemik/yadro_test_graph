package engine

import (
	"time"

	"impulse/graph-engine/internal/event"
)

func (e *Engine) defaultRules() []Rule {
	return []Rule{
		{
			EventID: event.Register,
			From:    []Stage{Fresh, Registered},
			Apply: func(e *Engine, p *Player, item event.Event) {
				p.Stage = Registered
				e.say(item.At, "Player [%d] registered", p.ID)
			},
		},
		{
			EventID: event.EnterDungeon,
			From:    []Stage{Registered},
			Guard: func(e *Engine, p *Player, item event.Event) bool {
				return item.At >= e.openAt && item.At < e.closeAt
			},
			Apply: func(e *Engine, p *Player, item event.Event) {
				p.Stage = InDungeon
				p.Floor = 1
				p.EnteredAt = item.At
				p.FloorStartedAt = item.At
				p.FloorKills = make([]int, e.monsterFloors()+1)
				p.FloorCleared = make([]bool, e.monsterFloors()+1)
				p.FloorElapsed = make([]time.Duration, e.monsterFloors()+1)
				e.enterFloor(p, item.At)
				e.say(item.At, "Player [%d] entered the dungeon", p.ID)
			},
		},
		{
			EventID: event.KillMonster,
			From:    []Stage{InDungeon},
			Guard: func(e *Engine, p *Player, item event.Event) bool {
				return p.Floor >= 1 && p.Floor <= e.monsterFloors() && p.FloorKills[p.Floor] < e.cfg.Monsters
			},
			Apply: func(e *Engine, p *Player, item event.Event) {
				p.FloorKills[p.Floor]++
				p.MonstersKilled = p.FloorKills[p.Floor]
				e.say(item.At, "Player [%d] killed the monster", p.ID)
				if p.FloorKills[p.Floor] == e.cfg.Monsters {
					e.clearFloor(p, item.At)
				}
			},
		},
		{
			EventID: event.NextFloor,
			From:    []Stage{InDungeon},
			Guard: func(e *Engine, p *Player, item event.Event) bool {
				return p.Floor < e.cfg.Floors && e.floorIsClear(p)
			},
			Apply: func(e *Engine, p *Player, item event.Event) {
				e.leaveFloor(p, item.At)
				p.Floor++
				if p.Floor <= e.monsterFloors() {
					p.MonstersKilled = p.FloorKills[p.Floor]
				} else {
					p.MonstersKilled = 0
				}
				p.FloorStartedAt = item.At
				e.enterFloor(p, item.At)
				e.say(item.At, "Player [%d] went to the next floor", p.ID)
			},
		},
		{
			EventID: event.PreviousFloor,
			From:    []Stage{InDungeon, OnBoss},
			Guard: func(e *Engine, p *Player, item event.Event) bool {
				return p.Floor > 1
			},
			Apply: func(e *Engine, p *Player, item event.Event) {
				if p.Stage == OnBoss {
					e.leaveBoss(p, item.At)
					p.Stage = InDungeon
				}
				e.leaveFloor(p, item.At)
				p.Floor--
				if p.Floor <= e.monsterFloors() {
					p.MonstersKilled = p.FloorKills[p.Floor]
				} else {
					p.MonstersKilled = 0
				}
				e.enterFloor(p, item.At)
				e.say(item.At, "Player [%d] went to the previous floor", p.ID)
			},
		},
		{
			EventID: event.EnterBossFloor,
			From:    []Stage{InDungeon},
			Guard: func(e *Engine, p *Player, item event.Event) bool {
				return p.Floor == e.cfg.Floors && p.FloorsCleared >= e.monsterFloors() && !p.BossKilled
			},
			Apply: func(e *Engine, p *Player, item event.Event) {
				p.Stage = OnBoss
				e.enterBoss(p, item.At)
				e.say(item.At, "Player [%d] entered the boss's floor", p.ID)
			},
		},
		{
			EventID: event.KillBoss,
			From:    []Stage{OnBoss},
			Apply: func(e *Engine, p *Player, item event.Event) {
				p.BossKilled = true
				p.BossKilledAt = item.At
				e.leaveBoss(p, item.At)
				p.Stage = InDungeon
				e.say(item.At, "Player [%d] killed the boss", p.ID)
			},
		},
		{
			EventID: event.LeaveDungeon,
			From:    []Stage{InDungeon, OnBoss},
			Apply: func(e *Engine, p *Player, item event.Event) {
				p.Stage = Finished
				p.LeftAt = item.At
				e.say(item.At, "Player [%d] left the dungeon", p.ID)
			},
		},
		{
			EventID: event.CannotContinue,
			From:    []Stage{Registered, InDungeon, OnBoss},
			Apply: func(e *Engine, p *Player, item event.Event) {
				if p.Stage == InDungeon || p.Stage == OnBoss {
					p.LeftAt = item.At
				}
				p.Stage = Disqualified
				e.say(item.At, "Player [%d] cannot continue due to [%s]", p.ID, item.Extra)
			},
		},
		{
			EventID: event.Heal,
			From:    []Stage{InDungeon, OnBoss},
			Apply: func(e *Engine, p *Player, item event.Event) {
				p.HP += item.ExtraInt
				if p.HP > 100 {
					p.HP = 100
				}
				e.say(item.At, "Player [%d] has restored [%d] of health", p.ID, item.ExtraInt)
			},
		},
		{
			EventID: event.TakeDamage,
			From:    []Stage{InDungeon, OnBoss},
			Apply: func(e *Engine, p *Player, item event.Event) {
				p.HP -= item.ExtraInt
				if p.HP < 0 {
					p.HP = 0
				}
				e.say(item.At, "Player [%d] recieved [%d] of damage", p.ID, item.ExtraInt)
				if p.HP == 0 {
					p.Stage = Failed
					p.LeftAt = item.At
					e.say(item.At, "Player [%d] is dead", p.ID)
				}
			},
		},
	}
}
