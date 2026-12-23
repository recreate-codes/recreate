// Command tester checks a learner's GPUI library, stage by stage.
//
// It runs inside the learner's Docker container. The project folder is
// mounted at /app (override with RECREATE_APP_DIR). RECREATE_STAGE says how
// many stages to run: every stage from 1 up to that number runs, so later work
// can't break earlier stages. Exit code 0 means every stage passed.
//
// The learner writes a library, so there is no program to talk to. Instead the
// tester carries one Rust file per stage in checks/. It compiles them against
// the learner's crate, then runs each stage in a process of its own.
//
// RECREATE_ONLY=<n> runs just stage n, which is handy while writing a stage.
// RECREATE_SEED=<n> repeats a run's random values.
// RECREATE_REAL_GPUI=<commit> checks the tester itself: it runs the stages
// that only use GPUI's own API against that commit of the real gpui crate.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"time"
)

type stage struct {
	Slug   string `json:"slug"`
	Title  string `json:"title"`
	Module string `json:"module"`
	// real means the check also passes against the real gpui crate. The
	// platform traits are a smaller version of GPUI's, so checks that
	// implement them can't.
	real bool
}

const (
	modCore     = "App core"
	modPlatform = "Platform boundary"
	modHeadless = "Headless platform"
)

// Each stage's check is checks/stages/<slug>.rs.
var stages = []stage{
	{"create-an-entity", "Create an entity", modCore, true},
	{"update-an-entity", "Update an entity", modCore, true},
	{"entity-lifetimes", "Release entities nobody uses", modCore, true},
	{"notify-and-observe", "Notify and observe", modCore, true},
	{"events", "Typed events", modCore, true},
	{"effect-queue", "Effects in order", modCore, true},

	{"platform-trait", "The Platform trait", modPlatform, false},
	{"open-a-window", "Open a window", modPlatform, false},
	{"listen-to-the-platform", "Listen to the platform", modPlatform, false},
	{"draw-on-request", "Draw only on request", modPlatform, false},
	{"re-entrant-callbacks", "Callbacks while the app is busy", modPlatform, false},
	{"optional-features", "Features a platform lacks", modPlatform, false},

	{"headless-platform", "Make the stand-in work", modHeadless, true},
	{"headless-windows", "Windows without a screen", modHeadless, true},
	{"headless-resize", "Resize without a mouse", modHeadless, true},
	{"headless-close", "Close without a button", modHeadless, true},
	{"headless-frames", "Frames without a display", modHeadless, true},
	{"same-app-two-platforms", "One app, two platforms", modHeadless, false},
}

func stageNumber(name string, fallback int) int {
	v := os.Getenv(name)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 || n > len(stages) {
		fmt.Printf("%s must be a number from 1 to %d, got %q\n", name, len(stages), v)
		os.Exit(2)
	}
	return n
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--list-json" {
		out, _ := json.MarshalIndent(stages, "", "  ")
		fmt.Println(string(out))
		return
	}

	from, upTo := 1, stageNumber("RECREATE_STAGE", len(stages))
	if n := stageNumber("RECREATE_ONLY", 0); n > 0 {
		from, upTo = n, n
	}
	c := &checks{appDir: os.Getenv("RECREATE_APP_DIR"), realRev: os.Getenv("RECREATE_REAL_GPUI")}
	if c.appDir == "" {
		c.appDir = "/app"
	}
	c.seed = os.Getenv("RECREATE_SEED")
	if c.seed == "" {
		c.seed = strconv.FormatInt(time.Now().UnixNano(), 10)
	}

	var numbers []int
	for n := from; n <= upTo; n++ {
		if c.realRev == "" || stages[n-1].real {
			numbers = append(numbers, n)
		}
	}
	if err := c.run(numbers); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
