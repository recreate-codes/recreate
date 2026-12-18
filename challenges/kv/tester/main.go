// Command tester checks a learner's key-value server, stage by stage.
//
// It runs inside the learner's Docker container. The project folder is
// mounted at /app (override with RECREATE_APP_DIR). RECREATE_STAGE says how
// many stages to run: every stage from 1 up to that number runs, so later work
// can't break earlier stages. Exit code 0 means every stage passed.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

type stage struct {
	Slug  string `json:"slug"`
	Title string `json:"title"`
	run   func(h *harness) error
}

var stages = []stage{
	{"01-open-the-door", "Open the door", stageOpenTheDoor},
	{"02-say-pong", "Say pong", stageSayPong},
	{"03-keep-talking", "Keep talking", stageKeepTalking},
	{"04-many-clients", "Many clients", stageManyClients},
	{"05-echo", "Echo", stageEcho},
	{"06-remember-things", "Remember things", stageRememberThings},
	{"07-forget-on-time", "Forget on time", stageForgetOnTime},
	{"08-survive-a-restart", "Survive a restart", stageSurviveARestart},
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--list-json" {
		out, _ := json.MarshalIndent(stages, "", "  ")
		fmt.Println(string(out))
		return
	}

	upTo := len(stages)
	if v := os.Getenv("RECREATE_STAGE"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > len(stages) {
			fmt.Printf("RECREATE_STAGE must be a number from 1 to %d, got %q\n", len(stages), v)
			os.Exit(2)
		}
		upTo = n
	}

	appDir := os.Getenv("RECREATE_APP_DIR")
	if appDir == "" {
		appDir = "/app"
	}

	if err := build(appDir); err != nil {
		fmt.Printf("[build] failed: %v\n", err)
		os.Exit(1)
	}

	for i := 0; i < upTo; i++ {
		s := stages[i]
		h := newHarness(appDir, i+1)
		h.logf("%s", s.Title)
		err := s.run(h)
		h.stop()
		if err != nil {
			h.logf("failed: %v", err)
			os.Exit(1)
		}
		h.logf("passed")
	}
}
