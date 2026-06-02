package engine

import (
	"time"

	"impulse/graph-engine/internal/config"
	"impulse/graph-engine/internal/event"
)

func New(cfg config.Config) (*Engine, error) {
	openAt, err := event.ParseClock(cfg.OpenAt)
	if err != nil {
		return nil, err
	}

	e := &Engine{
		cfg:     cfg,
		openAt:  openAt,
		closeAt: openAt + time.Duration(cfg.Duration)*time.Hour,
		players: make(map[int]*Player),
	}
	e.rules = e.defaultRules()
	return e, nil
}

func Run(cfg config.Config, events []event.Event) (string, error) {
	e, err := New(cfg)
	if err != nil {
		return "", err
	}

	for _, item := range events {
		e.Apply(item)
	}

	return e.Output(), nil
}

func (e *Engine) Apply(item event.Event) {
	p := e.player(item.PlayerID)
	if terminal(p.Stage) {
		return
	}

	if active(p.Stage) && item.At >= e.closeAt {
		p.Stage = Finished
		p.LeftAt = e.closeAt
		return
	}

	rule := e.findRule(p.Stage, item.ID)
	if rule == nil {
		e.reject(item, p)
		return
	}

	if rule.Guard != nil && !rule.Guard(e, p, item) {
		e.reject(item, p)
		return
	}

	rule.Apply(e, p, item)
}

func (e *Engine) reject(item event.Event, p *Player) {
	if p.Stage == Fresh {
		p.Stage = Disqualified
		e.say(item.At, "Player [%d] is disqualified", p.ID)
		return
	}
	e.say(item.At, "Player [%d] makes imposible move [%d]", p.ID, item.ID)
}

func (e *Engine) findRule(stage Stage, eventID int) *Rule {
	for i := range e.rules {
		rule := &e.rules[i]
		if rule.EventID != eventID {
			continue
		}
		for _, from := range rule.From {
			if from == stage {
				return rule
			}
		}
	}
	return nil
}
