package main

import (
	"errors"
	"fmt"
	"image"
	"slices"
	"strings"
)

// The stages of the third module, "Two counters and a total".

// pair is an app with two counters, and what they show now.
type pair struct {
	r           *run
	background  rgb
	colors      []string
	left, right int
	// Where the buttons of the counters are.
	leftAt, rightAt image.Point
	leftColor       rgb
	rightColor      rgb
}

func (r *run) pair() *pair {
	background, foreground := r.colors()
	colors := r.vivid(2)
	return &pair{
		r: r, background: background, leftColor: colors[0], rightColor: colors[1],
		colors: []string{env("BG", background), env("FG", foreground), env("LEFT_COLOR", colors[0]),
			env("RIGHT_COLOR", colors[1]), fmt.Sprintf("GAP=%d", 40+r.rand.Intn(80))},
		left: 10 + r.rand.Intn(40), right: 60 + r.rand.Intn(30),
	}
}

// start starts the app with the counts that the pair has now.
func (p *pair) start(more ...string) error {
	p.r.screen.moveMouse(1, 1)
	return p.r.start(slices.Concat(p.colors, []string{fmt.Sprintf("LEFT=%d", p.left), fmt.Sprintf("RIGHT=%d", p.right)}, more)...)
}

// find waits until both counters are there, side by side.
func (p *pair) find() error {
	pause()
	_, err := p.r.see(reactTime, func(pic *picture) error {
		left, right := pic.box(p.leftColor), pic.box(p.rightColor)
		if left.Empty() || right.Empty() {
			return fmt.Errorf("expected two counters, one with a button in %v and one in %v, but at least one is missing", p.leftColor, p.rightColor)
		}
		if left.Min.Y != right.Min.Y || left.Max.X >= right.Min.X {
			return fmt.Errorf("expected the counters side by side, but their buttons are at x %d, y %d and at x %d, y %d",
				left.Min.X, left.Min.Y, right.Min.X, right.Min.Y)
		}
		p.leftAt, p.rightAt = middle(left), middle(right)
		return nil
	})
	return err
}

func middle(box image.Rectangle) image.Point { return box.Min.Add(box.Size().Div(2)) }

// click clicks the button of one counter.
func (p *pair) click(name string) {
	p.r.logf("> click on the %s counter", name)
	at := p.leftAt
	if name == "right" {
		at = p.rightAt
	}
	p.r.clickAt(at)
	p.r.moveTo(image.Pt(1, 1))
}

// looksLike checks that the window looks as if the app had just started with
// these counts.
func (p *pair) looksLike(what string, more ...string) error {
	pause()
	got, err := p.r.see(reactTime, func(pic *picture) error { return onBackground(pic, p.background) })
	if err != nil {
		return err
	}
	if err := p.start(more...); err != nil {
		return err
	}
	if err := p.find(); err != nil {
		return err
	}
	if _, err := p.r.see(reactTime, func(pic *picture) error {
		if !pic.equal(got) {
			return fmt.Errorf("expected the window to show %s, like an app that starts with that", what)
		}
		return nil
	}); err != nil {
		return err
	}
	p.r.logf("< the window shows %s", what)
	return nil
}

// button finds another button by its color.
func (p *pair) button(color rgb) (image.Point, error) {
	box, err := p.r.findButton(color)
	return middle(box), err
}

// showed waits until the last thing the view rendered is this number.
func (r *run) showed(name string, want int) error {
	line := fmt.Sprintf("%s %d", name, want)
	last := ""
	if !eventually(reactTime, func() bool {
		last = r.app.last(name + " ")
		return last == line || r.app.ended()
	}) || last != line {
		if r.app.ended() {
			return errors.New("the app ended" + r.app.how())
		}
		return fmt.Errorf("expected the view to show %q, but it shows %q", line, last)
	}
	r.logf("< %s", line)
	return nil
}

// lines returns every line with this prefix that the app says after a click,
// without the prefix.
func (p *program) lines(prefix string) []string {
	pause()
	var lines []string
	for {
		line := p.next(prefix, 0)
		if line == "" {
			return lines
		}
		lines = append(lines, strings.TrimPrefix(line, prefix))
	}
}

// hears checks which lines with this prefix the app says after a click. The
// order doesn't matter.
func (r *run) hears(prefix string, want ...string) error {
	got := r.app.lines(prefix)
	if r.app.ended() {
		return errors.New("the app ended" + r.app.how())
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		return fmt.Errorf("expected calls for %s, but got %s", list(want), list(got))
	}
	r.logf("< called for %s", list(want))
	return nil
}

func list(items []string) string {
	if len(items) == 0 {
		return "nothing"
	}
	return fmt.Sprintf("%q", items)
}

func useAViewTwice(r *run) error {
	p := r.pair()
	r.logf("> show a view with two counters in it, at %d and %d", p.left, p.right)
	if err := p.start(); err != nil {
		return err
	}
	if err := p.find(); err != nil {
		return err
	}
	r.logf("< two counters, side by side")
	for _, name := range []string{"left", "right"} {
		if name == "left" {
			p.left++
		} else {
			p.right++
		}
		p.click(name)
		want := fmt.Sprintf("%s is now %d", name, map[string]int{"left": p.left, "right": p.right}[name])
		if got := r.app.next("", reactTime); got != want {
			if got == "" {
				return r.notCalled()
			}
			return fmt.Errorf("expected %q, but %q", want, got)
		}
		if err := p.looksLike(fmt.Sprintf("%d and %d", p.left, p.right)); err != nil {
			return err
		}
	}
	return nil
}

func addThemUp(r *run) error {
	p := r.pair()
	r.logf("> two counters at %d and %d, and their total", p.left, p.right)
	if err := p.start(); err != nil {
		return err
	}
	if err := p.find(); err != nil {
		return err
	}
	if err := r.showed("total", p.left+p.right); err != nil {
		return err
	}
	for _, name := range []string{"right", "left", "left"} {
		if name == "left" {
			p.left++
		} else {
			p.right++
		}
		p.click(name)
		if err := r.showed("total", p.left+p.right); err != nil {
			return err
		}
	}
	return p.looksLike(fmt.Sprintf("%d, %d and \"Total: %d\"", p.left, p.right, p.left+p.right))
}

func countEveryClick(r *run) error {
	p := r.pair()
	clicks := 100 + r.rand.Intn(100)
	show := func() string { return fmt.Sprintf("CLICKS=%d", clicks) }
	r.logf("> two counters, and a view that observes both and has counted %d clicks", clicks)
	if err := p.start(show(), "NOTIFY_EVERY=1"); err != nil {
		return err
	}
	if err := p.find(); err != nil {
		return err
	}
	if err := r.showed("clicks", clicks); err != nil {
		return err
	}
	r.logf("> move the mouse")
	for i := range 5 {
		r.moveTo(image.Pt(20+10*i, 20))
	}
	if err := r.showed("clicks", clicks); err != nil {
		return err
	}
	for _, name := range []string{"right", "left", "right"} {
		p.click(name)
		clicks++
		if name == "left" {
			p.left++
			if err := r.hears("observed ", "left"); err != nil {
				return err
			}
			if r.app.count("also left") != 1 {
				return fmt.Errorf("two observers watch the left counter, but the second one was called %d times", r.app.count("also left"))
			}
		} else {
			p.right++
			if err := r.hears("observed ", "right"); err != nil {
				return err
			}
		}
		if err := r.showed("clicks", clicks); err != nil {
			return err
		}
	}
	if err := p.looksLike(fmt.Sprintf("\"Clicks: %d\"", clicks), show(), "NOTIFY_EVERY=1"); err != nil {
		return err
	}
	r.logf("> the same app, but the counters call notify() only when their count is even")
	p.left = p.left / 2 * 2
	if err := p.start(show(), "NOTIFY_EVERY=2"); err != nil {
		return err
	}
	if err := p.find(); err != nil {
		return err
	}
	p.click("left")
	if err := r.hears("observed "); err != nil {
		return fmt.Errorf("nobody called notify(): %v", err)
	}
	p.click("left")
	return r.hears("observed ", "left")
}

func rememberTheHighest(r *run) error {
	p := r.pair()
	highest := p.left + p.right
	show := func() string { return fmt.Sprintf("HIGHEST=%d", highest) }
	r.logf("> two counters at %d and %d, and the highest total. The left one goes up, and the right one goes down", p.left, p.right)
	if err := p.start(show()); err != nil {
		return err
	}
	if err := p.find(); err != nil {
		return err
	}
	for _, name := range []string{"left", "left", "right", "right", "right", "left", "left", "left"} {
		if name == "left" {
			p.left++
		} else {
			p.right--
		}
		highest = max(highest, p.left+p.right)
		p.click(name)
		if err := r.hears("observed ", fmt.Sprint(p.left+p.right)); err != nil {
			return fmt.Errorf("the observer reads the total when it's called: %v", err)
		}
		if err := r.showed("highest", highest); err != nil {
			return err
		}
	}
	return p.looksLike(fmt.Sprintf("\"Highest: %d\"", highest), show())
}

func startAgain(r *run) error {
	p := r.pair()
	color := r.other(p)
	highest := p.left + p.right
	more := func() []string { return []string{fmt.Sprintf("HIGHEST=%d", highest), env("RESET", color)} }
	r.logf("> two counters at %d and %d, the highest total, and a button that sets both to 0", p.left, p.right)
	if err := p.start(more()...); err != nil {
		return err
	}
	if err := p.find(); err != nil {
		return err
	}
	reset, err := p.button(color)
	if err != nil {
		return err
	}
	p.click("left")
	p.left++
	highest++
	if err := r.hears("observed ", fmt.Sprint(highest)); err != nil {
		return err
	}
	for range 2 {
		r.logf("> click on the button that resets them")
		r.clickAt(reset)
		r.moveTo(image.Pt(1, 1))
		p.left, p.right = 0, 0
		pause()
		if r.app.ended() {
			return errors.New("the app ended" + r.app.how())
		}
		var observed []string
		finished := false
		for _, line := range r.app.lines("") {
			if line == "reset" {
				finished = true
			} else if total, ok := strings.CutPrefix(line, "observed "); ok {
				if !finished {
					return errors.New("an observer was called while the listener of the button was still running")
				}
				observed = append(observed, total)
			}
		}
		if !finished {
			return r.notCalled()
		}
		if !slices.Equal(observed, []string{"0", "0"}) {
			return fmt.Errorf("both observers should run after the listener, when the total is 0, but the totals they saw are %s", list(observed))
		}
		r.logf("< both observers were called afterwards")
		if err := r.showed("highest", highest); err != nil {
			return err
		}
		if err := p.looksLike(fmt.Sprintf("0, 0 and \"Highest: %d\"", highest), more()...); err != nil {
			return err
		}
		p.click("right")
		p.right++
		if err := r.hears("observed ", "1"); err != nil {
			return err
		}
	}
	return nil
}

func sayWhatHappened(r *run) error {
	p := r.pair()
	color := r.other(p)
	clicks, by := 100+r.rand.Intn(100), 3+2*r.rand.Intn(4)
	more := func() []string {
		return []string{fmt.Sprintf("CLICKS=%d", clicks), fmt.Sprintf("BY=%d", by), env("RESET", color)}
	}
	r.logf("> two counters that go up by %d and emit an event, and a view that has counted %d clicks", by, clicks)
	if err := p.start(more()...); err != nil {
		return err
	}
	if err := p.find(); err != nil {
		return err
	}
	reset, err := p.button(color)
	if err != nil {
		return err
	}
	for _, name := range []string{"left", "right", "left"} {
		count := &p.left
		if name == "right" {
			count = &p.right
		}
		*count += by
		clicks++
		p.click(name)
		want := []string{fmt.Sprintf("clicked %d", by), "changed"}
		if *count%2 == 0 {
			want = append(want, "even")
		}
		if err := r.hears("event ", want...); err != nil {
			return err
		}
		if err := r.showed("clicks", clicks); err != nil {
			return err
		}
	}
	r.logf("> click on the button that resets them")
	r.clickAt(reset)
	r.moveTo(image.Pt(1, 1))
	p.left, p.right = 0, 0
	if err := r.hears("event ", "changed", "changed"); err != nil {
		return err
	}
	if err := r.showed("clicks", clicks); err != nil {
		return err
	}
	return p.looksLike(fmt.Sprintf("0, 0 and \"Clicks: %d\"", clicks), more()...)
}

func stopListening(r *run) error {
	p := r.pair()
	color := r.other(p)
	clicks := 100 + r.rand.Intn(100)
	more := func() []string { return []string{fmt.Sprintf("CLICKS=%d", clicks), env("PAUSE", color)} }
	r.logf("> two counters, a view that has counted %d clicks, and a button that pauses counting", clicks)
	if err := p.start(more()...); err != nil {
		return err
	}
	if err := p.find(); err != nil {
		return err
	}
	button, err := p.button(color)
	if err != nil {
		return err
	}
	counting := true
	for range 4 {
		for _, name := range []string{"left", "right"} {
			if name == "left" {
				p.left++
			} else {
				p.right++
			}
			p.click(name)
			// The other listener is detached, so it's always called.
			want := []string{"changed"}
			if counting {
				clicks++
				want = append(want, "clicked")
			}
			if err := r.hears("event ", want...); err != nil {
				return err
			}
			if err := r.showed("clicks", clicks); err != nil {
				return err
			}
		}
		if counting {
			r.logf("> pause: drop the subscriptions")
		} else {
			r.logf("> subscribe again")
		}
		counting = !counting
		r.clickAt(button)
		r.moveTo(image.Pt(1, 1))
		pause()
	}
	return p.looksLike(fmt.Sprintf("\"Clicks: %d\"", clicks), more()...)
}

// other returns a color for one more button.
func (r *run) other(p *pair) rgb {
	for {
		if c := r.vivid(1)[0]; !c.near(p.leftColor, 30) && !c.near(p.rightColor, 30) {
			return c
		}
	}
}
