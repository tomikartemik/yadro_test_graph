package main

import (
	"fmt"
	"os"

	"impulse/graph-engine/internal/config"
	"impulse/graph-engine/internal/engine"
	"impulse/graph-engine/internal/event"
)

func main() {
	configPath := "testdata/configs/default.json"
	eventsPath := "testdata/scenarios/default.events"
	if len(os.Args) > 1 {
		configPath = os.Args[1]
	}
	if len(os.Args) > 2 {
		eventsPath = os.Args[2]
	}

	cfg, err := config.Load(configPath)
	if err != nil {
		fatal(err)
	}

	events, err := event.Load(eventsPath)
	if err != nil {
		fatal(err)
	}

	out, err := engine.Run(cfg, events)
	if err != nil {
		fatal(err)
	}

	fmt.Println(out)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
