package main

import (
	"errors"
	"fmt"
	"image"
	"strings"
	"time"
)

func openAWindow(r *run) error {
	r.logf("> start an app that opens a window")
	if err := r.start(); err != nil {
		return err
	}
	r.logf("< a window opened")
	pause()
	if r.app.ended() {
		return errors.New("the app ended right away" + r.app.how())
	}
	if r.screen.window() == 0 {
		return errors.New("the window closed right away. Did you keep it in a field?")
	}
	r.logf("< it stays open")
	return nil
}

func closeTheWindow(r *run) error {
	r.logf("> start an app that opens a window")
	if err := r.start(); err != nil {
		return err
	}
	pause()
	if r.app.ended() {
		return errors.New("the app ended before anyone closed its window" + r.app.how())
	}
	r.logf("> close the window")
	if err := r.screen.clickClose(r.app.window); err != nil {
		return fmt.Errorf("the window was gone before the tester closed it: %v", err)
	}
	if !eventually(reactTime, r.app.ended) {
		return fmt.Errorf("the app was still running %v after its window was closed", reactTime)
	}
	if code := r.app.cmd.ProcessState.ExitCode(); code != 0 {
		return errors.New("the app should end normally when its window closes, but it failed" + r.app.how())
	}
	r.logf("< the app ended")
	return nil
}

func fillTheWindow(r *run) error {
	background, _ := r.colors()
	r.logf("> a window in rgb(0x%06x)", uint32(background))
	if err := r.start(env("BG", background)); err != nil {
		return err
	}
	filled := func(p *picture) error {
		for i, c := range p.pixels {
			if !c.near(background, 2) {
				return fmt.Errorf("expected %v everywhere, but the pixel at x %d, y %d is %v",
					background, i%p.width, i/p.width, c)
			}
		}
		return nil
	}
	p, err := r.see(reactTime, filled)
	if err != nil {
		return err
	}
	r.logf("< all %d x %d pixels are %v", p.width, p.height, background)
	return r.resized(filled)
}

func describeTheWindow(r *run) error {
	background, _ := r.colors()
	r.logf("> start an app whose render() returns another color each time")
	if err := r.start(env("BG", background)); err != nil {
		return err
	}
	// The window has to show what the last render() returned.
	matches := func(p *picture) error {
		var color rgb
		if _, err := fmt.Sscanf(r.app.last("color"), "color %d", &color); err != nil {
			return errors.New("render() was never called")
		}
		for i, c := range p.pixels {
			if !c.near(color, 2) {
				return fmt.Errorf("the last render() returned %v, but the pixel at x %d, y %d is %v",
					color, i%p.width, i/p.width, c)
			}
		}
		return nil
	}
	p, err := r.see(reactTime, matches)
	if err != nil {
		return err
	}
	r.logf("< the window shows what render() returned: %v", p.at(0, 0))
	for range 2 {
		before := r.app.count("color")
		if err := r.resize(400+r.rand.Intn(700), 300+r.rand.Intn(400), func(p *picture) error {
			if r.app.count("color") == before {
				return errors.New("the window needed a new picture, but render() wasn't called again")
			}
			return matches(p)
		}); err != nil {
			return err
		}
		r.logf("< render() was called again, and the window shows its new color")
	}
	return nil
}

func drawText(r *run) error {
	text, background, foreground, err := r.label()
	if err != nil {
		return err
	}
	letters := strings.Split(text, " ")
	p, err := r.see(reactTime, func(p *picture) error {
		if err := onBackground(p, background); err != nil {
			return err
		}
		if err := between(p, background, foreground); err != nil {
			return err
		}
		shapes := columns(p, background)
		if len(shapes) != len(letters) {
			return fmt.Errorf("expected %d letters with space between them, but there are %d separate shapes",
				len(letters), len(shapes))
		}
		if shapes[1].Dx()*10 < shapes[0].Dx()*13 {
			return fmt.Errorf("expected the \"w\" to be much wider than the \"r\", but they are %d and %d pixels wide",
				shapes[1].Dx(), shapes[0].Dx())
		}
		ink := p.ink(background)
		if ink.Min.X > 30 || ink.Min.Y > 50 {
			return fmt.Errorf("expected the text in the top left corner, but it starts at x %d, y %d", ink.Min.X, ink.Min.Y)
		}
		if h := ink.Dy(); h < 11 || h > 30 {
			return fmt.Errorf("expected text of size 30, whose small letters are about 16 pixels high, but these are %d", h)
		}
		return nil
	})
	if err != nil {
		return err
	}
	ink := p.ink(background)
	r.logf("< %d letters in %v, %d x %d pixels", len(letters), foreground, ink.Dx(), ink.Dy())

	r.logf("> make the window smaller than the text")
	if err := r.resize(ink.Max.X-10, ink.Max.Y-5, func(p *picture) error {
		return between(p, background, foreground)
	}); err != nil {
		return fmt.Errorf("the text doesn't fit in the window anymore: %v", err)
	}
	r.logf("< the part that fits is still there")
	return nil
}

func smoothTheLetters(r *run) error {
	_, background, foreground, err := r.label()
	if err != nil {
		return err
	}
	_, err = r.see(reactTime, func(p *picture) error {
		if err := onBackground(p, background); err != nil {
			return err
		}
		if err := between(p, background, foreground); err != nil {
			return err
		}
		mixed, solid := 0, 0
		for _, c := range p.pixels {
			switch {
			case c.near(foreground, 8):
				solid++
			case !c.near(background, 8):
				mixed++
			}
		}
		if mixed*4 < solid {
			return fmt.Errorf("expected many pixels at the edges of the letters to mix the two colors, but there are %d, next to %d in the text color",
				mixed, solid)
		}
		return nil
	})
	if err != nil {
		return err
	}
	r.logf("< the edges mix %v and %v", background, foreground)
	return nil
}

// label starts an app that shows random letters with spaces between them.
func (r *run) label() (text string, background, foreground rgb, err error) {
	// A narrow and a wide letter first, and then random ones.
	letters := []string{"r", "w"}
	for range 2 + r.rand.Intn(5) {
		letters = append(letters, r.letter())
	}
	background, foreground = r.colors()
	text = strings.Join(letters, " ")
	r.logf("> div().bg(rgb(0x%06x)).text_color(rgb(0x%06x)).child(%q)",
		uint32(background), uint32(foreground), text)
	err = r.start(env("BG", background), env("FG", foreground), "TEXT="+text)
	return text, background, foreground, err
}

func centerTheText(r *run) error {
	background, foreground := r.colors()
	text := r.letter() + r.letter() + r.letter() + r.letter()
	start := func(itemsCenter bool) error {
		more := ""
		if itemsCenter {
			more = ".items_center()"
		}
		r.logf("> div().justify_center()%s ... .child(%q)", more, text)
		return r.start(env("BG", background), env("FG", foreground), "TEXT="+text,
			fmt.Sprintf("ITEMS_CENTER=%t", itemsCenter))
	}
	text1 := func(p *picture) (image.Rectangle, error) {
		if err := onBackground(p, background); err != nil {
			return image.Rectangle{}, err
		}
		ink := p.ink(background)
		left, right := ink.Min.X, p.width-ink.Max.X
		if d := left - right; d < -6 || d > 6 {
			return ink, fmt.Errorf("expected as much space left of the text as right of it, but there are %d and %d pixels", left, right)
		}
		return ink, nil
	}
	if err := start(false); err != nil {
		return err
	}
	if _, err := r.see(reactTime, func(p *picture) error {
		ink, err := text1(p)
		if err == nil && ink.Min.Y > 50 {
			err = fmt.Errorf("expected the text at the top, because only justify_center() was called, but it starts at y %d", ink.Min.Y)
		}
		return err
	}); err != nil {
		return err
	}
	r.logf("< the text is in the middle of the top")

	if err := start(true); err != nil {
		return err
	}
	inTheMiddle := func(p *picture) error {
		ink, err := text1(p)
		if err != nil {
			return err
		}
		above, below := ink.Min.Y, p.height-ink.Max.Y
		if d := above - below; d < -24 || d > 24 {
			return fmt.Errorf("expected about as much space above the text as below it, but there are %d and %d pixels", above, below)
		}
		return nil
	}
	if _, err := r.see(reactTime, inTheMiddle); err != nil {
		return err
	}
	r.logf("< the text is in the middle")
	return r.resized(inTheMiddle)
}

func handleAClick(r *run) error {
	background, foreground := r.colors()
	r.logf("> div().child(\"Click me\").on_click(...)")
	if err := r.start(env("BG", background), env("FG", foreground)); err != nil {
		return err
	}
	if err := r.shown(background); err != nil {
		return err
	}
	if line := r.app.next("clicked", quietTime); line != "" {
		return errors.New("the listener was called before anyone clicked")
	}
	for range 2 + r.rand.Intn(3) {
		r.logf("> click")
		r.click(leftButton)
		if r.app.next("clicked", reactTime) == "" {
			return r.notCalled()
		}
		if r.app.next("clicked", quietTime) != "" {
			return errors.New("one click called the listener twice")
		}
		r.logf("< the listener was called")
	}
	return nil
}

func countTheClicks(r *run) error {
	background, foreground := r.colors()
	count := 2 + r.rand.Intn(50)
	r.logf("> start a counter at %d", count)
	if err := r.start(env("BG", background), env("FG", foreground), fmt.Sprintf("COUNT=%d", count)); err != nil {
		return err
	}
	if err := r.shown(background); err != nil {
		return err
	}
	for range 2 + r.rand.Intn(3) {
		count++
		r.logf("> click")
		r.click(leftButton)
		if err := r.counted(count); err != nil {
			return err
		}
	}
	return nil
}

func redrawOnNotify(r *run) error {
	c, err := r.counter()
	if err != nil {
		return err
	}
	if err := c.clicksShow(); err != nil {
		return err
	}
	first := c.first
	r.logf("> do nothing for a moment")
	before := r.app.count("render")
	pause()
	if n := r.app.count("render") - before; n > 2 {
		return fmt.Errorf("nothing changed, but the view was rendered %d more times", n)
	}
	r.logf("< the view isn't rendered again")

	if r.apps.realRev != "" || r.apps.form >= mouseStage {
		// Once a box can react to the mouse, the window also needs a new picture
		// when the mouse does something.
		return nil
	}
	r.logf("> start a counter at %d that calls notify() only when the count is even", first)
	if err := c.start(first, 2); err != nil {
		return err
	}
	r.logf("> click")
	r.click(leftButton)
	if err := r.counted(first + 1); err != nil {
		return err
	}
	pause()
	if _, err := r.see(0, c.shows(first)); err != nil {
		return fmt.Errorf("nobody called notify(), so the window should still show \"Count: %d\"", first)
	}
	r.logf("< the window still shows \"Count: %d\"", first)
	r.logf("> click")
	r.click(leftButton)
	if err := r.counted(first + 2); err != nil {
		return err
	}
	if _, err := r.see(reactTime, c.shows(first+2)); err != nil {
		return err
	}
	r.logf("< the window shows \"Count: %d\"", first+2)
	return nil
}

func writeAListener(r *run) error {
	c, err := r.counter()
	if err != nil {
		return err
	}
	return c.clicksShow()
}

// counter is a counter app, and what it should look like at three numbers.
type counter struct {
	*run
	background, foreground rgb
	first                  int // an even number
	pictures               map[int]*picture
}

// counter opens the app at three numbers in a row, to learn what they look like.
func (r *run) counter() (*counter, error) {
	c := &counter{run: r, first: 2*r.rand.Intn(20) + 2, pictures: map[int]*picture{}}
	c.background, c.foreground = r.colors()
	for i := range 3 {
		if err := c.start(c.first+i, 1); err != nil {
			return nil, err
		}
		p, err := r.see(reactTime, func(p *picture) error { return onBackground(p, c.background) })
		if err != nil {
			return nil, err
		}
		c.pictures[c.first+i] = p
	}
	if c.pictures[c.first].equal(c.pictures[c.first+1]) {
		return nil, fmt.Errorf("a counter at %d looks the same as one at %d", c.first, c.first+1)
	}
	return c, nil
}

func (c *counter) start(count, notifyEvery int) error {
	if err := c.run.start(env("BG", c.background), env("FG", c.foreground), fmt.Sprintf("COUNT=%d", count),
		fmt.Sprintf("NOTIFY_EVERY=%d", notifyEvery)); err != nil {
		return err
	}
	return c.shown(c.background)
}

func (c *counter) shows(count int) func(*picture) error {
	return func(p *picture) error {
		if !p.equal(c.pictures[count]) {
			return fmt.Errorf("expected the window to show \"Count: %d\", like an app that starts at %d", count, count)
		}
		return nil
	}
}

// clicksShow clicks twice, and expects to see each new number.
func (c *counter) clicksShow() error {
	c.logf("> start a counter at %d", c.first)
	if err := c.start(c.first, 1); err != nil {
		return err
	}
	for i := 1; i <= 2; i++ {
		c.logf("> click")
		c.click(leftButton)
		if err := c.counted(c.first + i); err != nil {
			return err
		}
		if _, err := c.see(reactTime, c.shows(c.first+i)); err != nil {
			return err
		}
		c.logf("< the window shows \"Count: %d\"", c.first+i)
	}
	return nil
}

// resized makes the window bigger and then smaller, and checks what it shows.
func (r *run) resized(check func(*picture) error) error {
	for _, size := range [][2]int{
		{900 + r.rand.Intn(300), 640 + r.rand.Intn(150)},
		{300 + r.rand.Intn(300), 200 + r.rand.Intn(300)},
	} {
		if err := r.resize(size[0], size[1], check); err != nil {
			return fmt.Errorf("after the window changed size: %v", err)
		}
		r.logf("< still right")
	}
	return nil
}

func (r *run) resize(width, height int, check func(*picture) error) error {
	r.logf("> make the window %d x %d", width, height)
	r.screen.resize(r.app.window, width, height)
	// Until the app draws again, a smaller window shows a part of the old picture.
	pause()
	_, err := r.see(reactTime, func(p *picture) error {
		if p.width != width || p.height != height {
			return fmt.Errorf("the window is still %d x %d", p.width, p.height)
		}
		return check(p)
	})
	return err
}

func pause() { time.Sleep(quietTime) }

// shown waits until the window has drawn something.
func (r *run) shown(background rgb) error {
	_, err := r.see(reactTime, func(p *picture) error { return onBackground(p, background) })
	return err
}

// counted waits until the app says that a click changed its count.
func (r *run) counted(count int) error {
	want := fmt.Sprintf("count is now %d", count)
	switch line := r.app.next("count", reactTime); line {
	case want:
		r.logf("< %s", line)
		return nil
	case "":
		return r.notCalled()
	default:
		return fmt.Errorf("expected %q, but the listener said %q", want, line)
	}
}

func (r *run) notCalled() error {
	if r.app.ended() {
		return errors.New("the app ended" + r.app.how())
	}
	return errors.New("the listener passed to on_click wasn't called")
}

func env(name string, c rgb) string { return fmt.Sprintf("%s=%d", name, uint32(c)) }

// colors returns a dark and a light color. Their red, green and blue differ, so
// mixing them up shows.
func (r *run) colors() (background, foreground rgb) {
	order := r.rand.Perm(3)
	for _, part := range order {
		background = background<<8 | rgb(10+40*part+r.rand.Intn(20))
		foreground = foreground<<8 | rgb(170+30*(2-part)+r.rand.Intn(20))
	}
	return background, foreground
}

// letter returns a random small letter whose pixels are all next to each other.
func (r *run) letter() string {
	const letters = "aceomnrsuvwxz"
	return string(letters[r.rand.Intn(len(letters))])
}

// onBackground checks that there is something on the background.
func onBackground(p *picture, background rgb) error {
	if c := p.mostCommon(); !c.near(background, 2) {
		return fmt.Errorf("expected the background to be %v, but most pixels are %v", background, c)
	}
	if p.ink(background).Empty() {
		return fmt.Errorf("expected text, but every pixel is %v", background)
	}
	return nil
}

// between checks that every pixel is a mix of the two colors, and that some are
// completely in the text's color.
func between(p *picture, background, foreground rgb) error {
	solid := false
	back, fore := background.parts(), foreground.parts()
	for i, c := range p.pixels {
		solid = solid || c.near(foreground, 8)
		for j, part := range c.parts() {
			if part < min(back[j], fore[j])-2 || part > max(back[j], fore[j])+2 {
				return fmt.Errorf("the pixel at x %d, y %d is %v, which isn't a mix of the background %v and the text color %v",
					i%p.width, i/p.width, c, background, foreground)
			}
		}
	}
	if !solid {
		return fmt.Errorf("expected letters in %v, but no pixel has that color", foreground)
	}
	return nil
}

// columns returns the shapes that have empty columns between them.
func columns(p *picture, background rgb) []image.Rectangle {
	var shapes []image.Rectangle
	inside := false
	for x := range p.width {
		empty := true
		for y := range p.height {
			if !p.at(x, y).near(background, 2) {
				empty = false
				break
			}
		}
		if !empty && !inside {
			shapes = append(shapes, image.Rect(x, 0, x+1, p.height))
		} else if !empty {
			shapes[len(shapes)-1].Max.X = x + 1
		}
		inside = !empty
	}
	return shapes
}
