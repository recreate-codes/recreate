// Command tester checks a learner's framework, stage by stage.
//
// It runs inside the learner's Docker container. The project folder is
// mounted at /app (override with RECREATE_APP_DIR). RECREATE_STAGE says how
// many stages to run: every stage from 1 up to that number runs, so later work
// can't break earlier stages. Exit code 0 means every stage passed.
//
// The tester plays the user. It carries one small Rust app per stage in
// checks/, compiles them with the learner's framework, and runs them on a
// virtual screen. Then it looks at the window's pixels and moves the mouse.
//
// RECREATE_ONLY=<n> runs just stage n, which is handy while writing a stage.
// RECREATE_SEED=<n> repeats a run's random values.
// RECREATE_REAL_GPUI=<commit> checks the tester itself: it runs every stage
// against that commit of the real gpui crate.
package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"time"
)

type stage struct {
	Slug   string `json:"slug"`
	Title  string `json:"title"`
	Module string `json:"module"`
	run    func(*run) error
}

const (
	modCounter = "A counter on the screen"
	modButton  = "A real button"
	modTasks   = "A list of tasks"
	modLooks   = "Make it look good"
)

// mouseStage is the first stage where a box looks different under the mouse: "light-it-up".
const mouseStage = 18

// viewStage is the first stage with a view in a view: "use-a-view-twice".
const viewStage = 22

// listStage is the first stage with a list that scrolls: "scroll-the-list".
const listStage = 29

// Each stage's app is checks/<slug>.rs.
var stages = []stage{
	{"open-a-window", "Open a window", modCounter, openAWindow},
	{"close-the-window", "Close it again", modCounter, closeTheWindow},
	{"fill-the-window", "Fill it with a color", modCounter, fillTheWindow},
	{"describe-the-window", "Let the app describe it", modCounter, describeTheWindow},
	{"draw-text", "Draw text", modCounter, drawText},
	{"smooth-the-letters", "Smooth the letters", modCounter, smoothTheLetters},
	{"center-the-text", "Put it in the middle", modCounter, centerTheText},
	{"handle-a-click", "Handle a click", modCounter, handleAClick},
	{"count-the-clicks", "Count the clicks", modCounter, countTheClicks},
	{"redraw-on-notify", "Show the new count", modCounter, redrawOnNotify},
	{"write-a-listener", "Make clicks easy to write", modCounter, writeAListener},
	{"put-a-box-in-the-box", "Put a box in the box", modButton, putABoxInTheBox},
	{"give-each-its-place", "Give each its place", modButton, giveEachItsPlace},
	{"one-below-the-other", "One below the other", modButton, oneBelowTheOther},
	{"fit-the-box-to-its-text", "Fit the box to its text", modButton, fitTheBoxToItsText},
	{"round-the-corners", "Round the corners", modButton, roundTheCorners},
	{"click-only-the-button", "Click only the button", modButton, clickOnlyTheButton},
	{"light-it-up", "Light it up", modButton, lightItUp},
	{"show-the-press", "Show the press", modButton, showThePress},
	{"change-your-mind", "Change your mind", modButton, changeYourMind},
	{"add-a-minus-button", "Add a minus button", modButton, addAMinusButton},
	{"use-a-view-twice", "Use a view twice", modButton, useAViewTwice},
	{"add-them-up", "Add them up", modButton, addThemUp},
	{"show-a-list", "Show a list", modTasks, showAList},
	{"line-up-the-buttons", "Line up the buttons", modTasks, lineUpTheButtons},
	{"draw-a-checkbox", "Draw a checkbox", modTasks, drawACheckbox},
	{"cross-it-out", "Cross it out", modTasks, crossItOut},
	{"cut-off-the-rest", "Cut off the rest", modTasks, cutOffTheRest},
	{"scroll-the-list", "Scroll the list", modTasks, scrollTheList},
	{"stop-at-both-ends", "Stop at both ends", modTasks, stopAtBothEnds},
	{"click-what-you-see", "Click what you see", modTasks, clickWhatYouSee},

	{"make-a-title", "Make a title", modLooks, makeATitle},
	{"make-it-bold", "Make it bold", modLooks, makeItBold},
	{"give-it-air", "Give it air", modLooks, giveItAir},
	{"keep-it-narrow", "Keep it narrow", modLooks, keepItNarrow},
	{"lift-the-cards", "Lift the cards", modLooks, liftTheCards},
	{"fade-whats-done", "Fade what's done", modLooks, fadeWhatsDone},
	{"shorten-long-tasks", "Shorten long tasks", modLooks, shortenLongTasks},
	{"hide-the-buttons", "Hide the buttons", modLooks, hideTheButtons},
	{"switch-to-dark", "Switch to dark", modLooks, switchToDark},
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
	if err := test(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func test() error {
	from, upTo := 1, stageNumber("RECREATE_STAGE", len(stages))
	form := upTo
	if n := stageNumber("RECREATE_ONLY", 0); n > 0 {
		from, upTo = n, n
	}
	appDir := os.Getenv("RECREATE_APP_DIR")
	if appDir == "" {
		appDir = "/app"
	}
	seed := time.Now().UnixNano()
	if v := os.Getenv("RECREATE_SEED"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return fmt.Errorf("RECREATE_SEED must be a number, got %q", v)
		}
		seed = n
	}

	apps, broken, err := buildApps(appDir, os.Getenv("RECREATE_REAL_GPUI"), from, upTo, form)
	if apps != nil {
		defer apps.remove()
	}
	if err != nil {
		return err
	}
	if broken != nil {
		upTo = broken.stage - 1
	}

	if from <= upTo {
		screen, err := openScreen()
		if err != nil {
			return err
		}
		defer screen.close()
		for n := from; n <= upTo; n++ {
			s := stages[n-1]
			logf(n, "%s / %s", s.Module, s.Title)
			r := &run{
				stage:  n,
				apps:   apps,
				screen: screen,
				// Each stage has its own random values, so running one alone repeats them.
				rand: rand.New(rand.NewSource(seed + int64(n))),
			}
			err := s.run(r)
			if err != nil {
				r.savePicture(appDir)
			}
			r.stop()
			if err != nil {
				logf(n, "failed: %v", err)
				return fmt.Errorf("[stage %d] repeat these random values with RECREATE_SEED=%d", n, seed)
			}
			logf(n, "passed")
		}
	}
	if broken != nil {
		return broken.report()
	}
	return nil
}

func logf(stage int, format string, args ...any) {
	fmt.Printf("[stage %d] %s\n", stage, fmt.Sprintf(format, args...))
}
