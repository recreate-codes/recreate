package main

import (
	"errors"
	"fmt"
	"image"
	"strings"
	"time"
)

// The stages of the third module, "A list of tasks".

func showAList(r *run) error {
	background, foreground := r.colors()
	color := r.vivid(1)[0]
	count, boxes := 3+r.rand.Intn(4), 2+r.rand.Intn(5)
	words := r.words(count)
	start := func(oneByOne bool) error {
		return r.start(env("BG", background), env("FG", foreground), env("BOX", color), "WORDS="+words,
			fmt.Sprintf("BOXES=%d", boxes), fmt.Sprintf("ONE_BY_ONE=%t", oneByOne))
	}
	r.logf("> .children(...) with %d texts, and with %d boxes", count, boxes)
	if err := start(false); err != nil {
		return err
	}
	got, err := r.see(reactTime, func(p *picture) error {
		if n := len(bands(p, foreground, 0, p.height)); n != count {
			return fmt.Errorf("expected %d texts, one below the other, but there are %d", count, n)
		}
		if p.box(color).Empty() {
			return fmt.Errorf("expected %d boxes in %v, but no pixel has that color", boxes, color)
		}
		return drawn(p, background)
	})
	if err != nil {
		return err
	}
	r.logf("> the same, with .child(...) for each")
	if err := start(true); err != nil {
		return err
	}
	if _, err := r.see(reactTime, func(p *picture) error {
		if !p.equal(got) {
			return errors.New("expected the same window with .children as with .child for each, but they look different")
		}
		return nil
	}); err != nil {
		return err
	}
	r.logf("< both look the same")
	return nil
}

func lineUpTheButtons(r *run) error {
	background, foreground := r.colors()
	colors := r.vivid(3)
	count, padding := 2+r.rand.Intn(3), 10+r.rand.Intn(30)
	r.logf("> %d rows with a title with .flex_1(), and a button", count)
	if err := r.start(env("BG", background), env("FG", foreground), env("BOX", colors[0]), env("LEFT", colors[1]),
		env("RIGHT", colors[2]), "WORDS="+r.words(count), fmt.Sprintf("PADDING=%d", padding)); err != nil {
		return err
	}
	check := func(p *picture) error {
		buttons := p.box(colors[0])
		if buttons.Empty() {
			return fmt.Errorf("expected buttons in %v, but no pixel has that color", colors[0])
		}
		if d := buttons.Dx() - 40; d < -1 || d > 1 {
			return fmt.Errorf("expected the buttons in one line, 40 pixels wide, but they are spread over %d pixels", buttons.Dx())
		}
		if d := p.width - padding - buttons.Max.X; d < -1 || d > 1 {
			return fmt.Errorf("the title should take all the space that's left, so that the buttons end at x %d, but they end at x %d",
				p.width-padding, buttons.Max.X)
		}
		left, right := p.box(colors[1]), p.box(colors[2])
		if left.Empty() || right.Empty() {
			return fmt.Errorf("expected two boxes with .flex_1() in %v and %v, but at least one is missing", colors[1], colors[2])
		}
		if d := left.Dx() - right.Dx(); d < -2 || d > 2 {
			return fmt.Errorf("two boxes with .flex_1() in a row should share it equally, but they are %d and %d pixels wide",
				left.Dx(), right.Dx())
		}
		return nil
	}
	if _, err := r.see(reactTime, check); err != nil {
		return err
	}
	r.logf("< the buttons are in one line, at the right side")
	return r.resized(check)
}

func drawACheckbox(r *run) error {
	background, _ := r.colors()
	colors := r.vivid(2)
	line, fill := colors[0], colors[1]
	size, radius := 24+r.rand.Intn(30), 4+r.rand.Intn(6)
	start := func(done, around bool) error {
		return r.start(env("BG", background), env("LINE", line), env("FILL", fill), fmt.Sprintf("SIZE=%d", size),
			fmt.Sprintf("RADIUS=%d", radius), fmt.Sprintf("DONE=%t", done), fmt.Sprintf("AROUND_A_BOX=%t", around))
	}
	for _, done := range []bool{false, true} {
		r.logf("> a checkbox of %d x %d with .border_1() and .when(%t, ...)", size, size, done)
		if err := start(done, false); err != nil {
			return err
		}
		inside := background
		if done {
			inside = fill
		}
		if _, err := r.see(reactTime, func(p *picture) error {
			box := p.box(line)
			if box.Empty() {
				return fmt.Errorf("expected a line in %v, but no pixel has that color", line)
			}
			if d := box.Size().Sub(image.Pt(size, size)); d.X < -1 || d.X > 1 || d.Y < -1 || d.Y > 1 {
				return fmt.Errorf("expected a line around %d x %d pixels, but it goes around %d x %d", size, size, box.Dx(), box.Dy())
			}
			// From the middle of each side to the middle of the box.
			at := middle(box)
			for i, step := range []image.Point{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				from := []image.Point{{box.Min.X, at.Y}, {box.Max.X - 1, at.Y}, {at.X, box.Min.Y}, {at.X, box.Max.Y - 1}}[i]
				if c := p.at(from.X, from.Y); !c.near(line, 2) {
					return fmt.Errorf("the pixel at x %d, y %d is on the line, so it should be %v, but it is %v", from.X, from.Y, line, c)
				}
				for n := 2; n < size/2; n++ {
					to := from.Add(step.Mul(n))
					if c := p.at(to.X, to.Y); !c.near(inside, 2) {
						return fmt.Errorf("the pixel at x %d, y %d is inside the line, so it should be %v, but it is %v", to.X, to.Y, inside, c)
					}
				}
			}
			if c := p.at(box.Min.X, box.Min.Y); !c.near(background, 2) {
				return fmt.Errorf("the line should follow the round corners, but the pixel in the corner is %v", c)
			}
			// Halfway around a round corner, the line is still there.
			if !lineIn(p, box.Min, radius, background, inside) {
				return errors.New("the line should follow the round corners, but there is none in the top left one")
			}
			return nil
		}); err != nil {
			return err
		}
		r.logf("< a thin line, with %v in it", inside)
	}
	r.logf("> .border_1() around a box of %d x %d", size, size)
	if err := start(false, true); err != nil {
		return err
	}
	if _, err := r.see(reactTime, func(p *picture) error {
		outer, inner := p.box(line), p.box(fill)
		if outer.Empty() || inner.Empty() {
			return errors.New("expected a line and a box in it, but at least one is missing")
		}
		if inner.Dx() != size || inner.Dy() != size || outer != inner.Inset(-1) {
			return fmt.Errorf("the line needs a pixel of space on each side, so expected it at %v, but it is at %v", inner.Inset(-1), outer)
		}
		return nil
	}); err != nil {
		return err
	}
	r.logf("< the line has its own space")
	return nil
}

// lineIn says if the diagonal from a corner crosses something that is neither
// outside nor inside.
func lineIn(p *picture, corner image.Point, radius int, outside, inside rgb) bool {
	for n := range radius {
		if c := p.at(corner.X+n, corner.Y+n); !c.near(outside, 12) && !c.near(inside, 12) {
			return true
		}
	}
	return false
}

func crossItOut(r *run) error {
	background, _ := r.colors()
	colors := r.vivid(2)
	word := r.words(1)
	for _, done := range []bool{true, false} {
		crossed := map[bool]string{true: "first", false: "second"}[done]
		r.logf("> %q twice, and the %s with .line_through()", word, crossed)
		if err := r.start(env("BG", background), env("FIRST", colors[0]), env("SECOND", colors[1]), "WORD="+word,
			fmt.Sprintf("DONE=%t", done)); err != nil {
			return err
		}
		if _, err := r.see(reactTime, func(p *picture) error {
			for i, name := range []string{"first", "second"} {
				text := p.box(colors[i])
				if text.Empty() {
					return fmt.Errorf("expected a text in %v, but no pixel has that color", colors[i])
				}
				line := 0
				for y := text.Min.Y + text.Dy()/5; y < text.Max.Y-text.Dy()/5; y++ {
					if !rowHas(p, y, text.Min.X, text.Max.X, background) {
						line++
					}
				}
				if name == crossed && line == 0 {
					return fmt.Errorf("expected a line through the whole %s text, but there is none", name)
				}
				if name == crossed && line > 3 {
					return fmt.Errorf("expected a thin line through the %s text, but it is %d pixels thick", name, line)
				}
				if name != crossed && line > 0 {
					return fmt.Errorf("the %s text has no .line_through(), but there is a line through it", name)
				}
			}
			return nil
		}); err != nil {
			return err
		}
		r.logf("< only the %s is crossed out", crossed)
	}
	return nil
}

// rowHas says if a row of pixels has one in this color.
func rowHas(p *picture, y, from, to int, color rgb) bool {
	for x := from; x < to; x++ {
		if p.at(x, y).near(color, 2) {
			return true
		}
	}
	return false
}

func cutOffTheRest(r *run) error {
	background, foreground := r.colors()
	colors := r.vivid(2)
	gap, size := 20+r.rand.Intn(20), 60+r.rand.Intn(60)
	start := func(nested bool) error {
		return r.start(env("BG", background), env("FG", foreground), env("LEFT", colors[0]), env("RIGHT", colors[1]),
			"TITLE="+r.words(40), fmt.Sprintf("GAP=%d", gap), fmt.Sprintf("SIZE=%d", size), fmt.Sprintf("NESTED=%t", nested))
	}
	r.logf("> a long title with .overflow_hidden(), between two boxes")
	if err := start(false); err != nil {
		return err
	}
	check := func(p *picture) error {
		left, right := p.box(colors[0]), p.box(colors[1])
		if left.Dx() != 40 {
			return fmt.Errorf("the box before the title should be 40 pixels wide, but it is %d", left.Dx())
		}
		if d := right.Max.X - (p.width - 20); right.Dx() != 40 || d < -1 || d > 1 {
			return fmt.Errorf("the box after the title should go from x %d to x %d, but it goes from x %d to x %d",
				p.width-60, p.width-20, right.Min.X, right.Max.X)
		}
		title := image.Rect(left.Max.X+gap, 0, right.Min.X-gap, p.height)
		seen := false
		for y := range p.height {
			for x := range p.width {
				if at := image.Pt(x, y); at.In(left) || at.In(right) || p.at(x, y).near(background, 2) {
					continue
				} else if !at.In(title.Inset(-1)) {
					return fmt.Errorf("the title ends at x %d, but there is a part of it at x %d, y %d", title.Max.X, x, y)
				}
				seen = seen || x > title.Max.X-20
			}
		}
		if !seen {
			return errors.New("expected the start of the title in all the space between the boxes, but there is nothing at its end")
		}
		return nil
	}
	if _, err := r.see(reactTime, check); err != nil {
		return err
	}
	r.logf("< the title ends where its box ends")
	if err := r.resized(check); err != nil {
		return err
	}
	r.logf("> a big box in one of 150 x 150, in one of %d x %d, both with .overflow_hidden(), and a small box with a text", size, size)
	if err := start(true); err != nil {
		return err
	}
	if _, err := r.see(reactTime, func(p *picture) error {
		want := image.Rect(20, 20, 20+size, 20+size)
		if box := p.box(colors[0]); box != want {
			return fmt.Errorf("expected to see only %d x %d pixels of the big box, but %d x %d are there", size, size, box.Dx(), box.Dy())
		}
		small := image.Rect(20, 20+size, 40, 40+size)
		if text := p.ink(background); !text.In(want.Union(small)) {
			return fmt.Errorf("expected nothing below y %d, but there is something at y %d. Is the line through the text cut off, too?",
				small.Max.Y, text.Max.Y-1)
		}
		return nil
	}); err != nil {
		return err
	}
	r.logf("< only what fits in both")
	return nil
}

func scrollTheList(r *run) error {
	l := r.list(30)
	if err := l.start(); err != nil {
		return err
	}
	if err := l.firstAt(0); err != nil {
		return err
	}
	r.logf("< the rows that fit, and both boxes")
	l.wheel(2)
	down, err := l.moved(0, 1)
	if err != nil {
		return err
	}
	l.wheel(-1)
	_, err = l.moved(down, -1)
	return err
}

func stopAtBothEnds(r *run) error {
	l := r.list(24 + r.rand.Intn(6))
	if err := l.start(); err != nil {
		return err
	}
	if err := l.firstAt(0); err != nil {
		return err
	}
	l.wheel(60)
	end := l.rows*l.pitch() - rowGap - l.height()
	if err := l.firstAt(end); err != nil {
		return fmt.Errorf("the last row should stop at the bottom of the list: %v", err)
	}
	r.logf("< the last row is at the bottom")
	l.wheel(-1)
	if _, err := l.moved(end, -1); err != nil {
		return fmt.Errorf("after too many turns down, one turn up should move the list right away: %v", err)
	}
	l.wheel(60)
	if err := l.firstAt(end); err != nil {
		return err
	}
	r.logf("> click on the last row, which removes it")
	r.clickAt(image.Pt(l.row/2, l.size.Y-bottomSize-l.row/2))
	l.rows--
	if err := l.firstAt(end - l.pitch()); err != nil {
		return fmt.Errorf("the row before it should be the last now, at the bottom of the list: %v", err)
	}
	r.logf("< the row before it is at the bottom now")
	l.wheel(-80)
	if err := l.firstAt(0); err != nil {
		return fmt.Errorf("the first row should stop at the top of the list: %v", err)
	}
	r.logf("< the first row is at the top")
	l.wheel(1)
	if _, err := l.moved(0, 1); err != nil {
		return fmt.Errorf("after too many turns up, one turn down should move the list right away: %v", err)
	}

	l.rows = 2
	r.logf("> a list with only %d rows", l.rows)
	if err := l.start(); err != nil {
		return err
	}
	l.wheel(3)
	if err := l.firstAt(0); err != nil {
		return fmt.Errorf("everything fits, so nothing should move: %v", err)
	}
	r.logf("< it stays where it is")
	return nil
}

func clickWhatYouSee(r *run) error {
	l := r.list(30)
	if err := l.start(); err != nil {
		return err
	}
	if err := l.firstAt(0); err != nil {
		return err
	}
	l.wheel(4)
	by, err := l.moved(0, 1)
	if err != nil {
		return err
	}
	x := 4 + r.rand.Intn(l.row-8)
	for _, box := range []struct {
		name     string
		from, to int
	}{{"above", 0, l.top}, {"below", l.size.Y - bottomSize, l.size.Y}} {
		// Every few pixels, so that some would be on a row that is cut off.
		r.logf("> click on the box %s the list", box.name)
		for y := box.from + 3; y < box.to-1; y += 9 {
			r.clickAt(image.Pt(x, y))
		}
		if line := r.app.next("clicked", quietTime); line != "" {
			return fmt.Errorf("the click was on the box %s the list, but the app says %q, and that row is cut off there", box.name, line)
		}
		if r.app.ended() {
			return errors.New("the app ended" + r.app.how())
		}
		r.logf("< nothing happens")
	}
	for _, y := range r.rand.Perm(l.height() - 4)[:12] {
		y += 2
		row, in := (by+y)/l.pitch(), (by+y)%l.pitch()
		if in < 2 || in >= l.row-2 {
			continue // between two rows
		}
		r.logf("> click on row %d", row)
		r.clickAt(image.Pt(x, l.top+y))
		want := fmt.Sprintf("clicked row %d", row)
		if line := r.app.next("clicked", reactTime); line == "" {
			return r.notCalled()
		} else if line != want {
			return fmt.Errorf("expected %q, but the app says %q", want, line)
		}
		if line := r.app.next("clicked", 20*time.Millisecond); line != "" {
			return fmt.Errorf("one click was on two rows: %q and %q", want, line)
		}
		r.logf("< %s", want)
	}
	return nil
}

const (
	// rowGap is the space between two rows.
	rowGap = 8
	// bottomSize is how high the box below the list is.
	bottomSize = 60
)

// list is an app with a list between two boxes.
type list struct {
	r          *run
	background rgb
	colors     []rgb
	rows       int
	row        int // how high a row is
	top        int // how high the box above the list is
	size       image.Point
}

func (r *run) list(rows int) *list {
	background, _ := r.colors()
	return &list{
		r: r, background: background, colors: r.vivid(2), rows: rows,
		row: 36 + r.rand.Intn(20), top: 60 + r.rand.Intn(40),
		size: image.Pt(400+r.rand.Intn(300), 400+r.rand.Intn(200)),
	}
}

// height is how much space there is for the list.
func (l *list) height() int { return l.size.Y - l.top - bottomSize }

// pitch is how far it is from one row to the next.
func (l *list) pitch() int { return l.row + rowGap }

func (l *list) start() error {
	l.r.logf("> %d rows with .overflow_y_scroll(), between two boxes", l.rows)
	if err := l.r.start(env("BG", l.background), env("TOP_COLOR", l.colors[0]), env("BOTTOM_COLOR", l.colors[1]),
		fmt.Sprintf("ROWS=%d", l.rows), fmt.Sprintf("ROW=%d", l.row), fmt.Sprintf("TOP=%d", l.top)); err != nil {
		return err
	}
	return l.r.resize(l.size.X, l.size.Y, func(p *picture) error { _, err := l.look(p); return err })
}

// wheel turns the mouse wheel over the list: down, or up if turns is below 0.
func (l *list) wheel(turns int) {
	button, way := byte(5), "down"
	if turns < 0 {
		button, way, turns = 4, "up", -turns
	}
	l.r.logf("> turn the mouse wheel %s, %d times", way, turns)
	l.r.moveTo(image.Pt(l.size.X/2, l.top+l.height()/2))
	for range turns {
		l.r.screen.press(button)
		l.r.screen.release(button)
	}
}

// look checks everything in the window and returns how far the list is
// scrolled down.
func (l *list) look(p *picture) (int, error) {
	top, bottom := image.Rect(0, 0, l.top, l.top), image.Rect(0, l.size.Y-bottomSize, bottomSize, l.size.Y)
	for i, want := range []image.Rectangle{top, bottom} {
		name := []string{"above", "below"}[i]
		box := p.box(l.colors[i])
		if box != want {
			return 0, fmt.Errorf("expected the box %s the list at %v, but it is at %v", name, want, box)
		}
		for y := want.Min.Y; y < want.Max.Y; y++ {
			if c := p.at(l.row/2, y); !c.near(l.colors[i], 2) {
				return 0, fmt.Errorf("a row should be cut off at the end of the list, but it covers the box %s it, at y %d", name, y)
			}
		}
	}
	scrolled, known := 0, false
	for y := l.top; y < l.size.Y-bottomSize; y++ {
		row, ok := rowIn(p.at(l.row/2, y))
		if !ok {
			continue
		}
		if !known {
			if y == l.top {
				// The top of this row may be cut off, so count from its end.
				end := y
				for end < l.size.Y-bottomSize {
					if other, ok := rowIn(p.at(l.row/2, end)); !ok || other != row {
						break
					}
					end++
				}
				scrolled = row*l.pitch() + l.row - (end - l.top)
			} else {
				scrolled = row*l.pitch() - (y - l.top)
			}
			known = true
			continue
		}
		at := scrolled + y - l.top
		if d := at - row*l.pitch(); d < -2 || d > l.row+1 {
			return 0, fmt.Errorf("the rows should move together, but row %d is not where it should be, at y %d", row, y)
		}
	}
	if !known {
		return 0, errors.New("expected rows between the boxes, but there are none")
	}
	return scrolled, nil
}

// rowIn says which row has this color.
func rowIn(c rgb) (int, bool) {
	row := (c.parts()[1] + 4) / 8
	return row, c.near(rgb(0xc8003c+row*8<<8), 2)
}

// firstAt waits until the list is scrolled down this far.
func (l *list) firstAt(want int) error {
	pause()
	_, err := l.r.see(reactTime, func(p *picture) error {
		got, err := l.look(p)
		if d := got - want; err == nil && (d < -2 || d > 2) {
			err = fmt.Errorf("expected the list %d pixels down, but it is %d pixels down", want, got)
		}
		return err
	})
	return err
}

// moved waits until the list has moved from where it was: down if way is 1, or
// up if it is -1. It returns how far the list is scrolled down now.
func (l *list) moved(from, way int) (int, error) {
	pause()
	now := 0
	_, err := l.r.see(reactTime, func(p *picture) error {
		var err error
		if now, err = l.look(p); err != nil {
			return err
		}
		if (now-from)*way < 5 {
			return fmt.Errorf("expected the list to move %s, but it was %d pixels down before, and now it is %d",
				map[int]string{1: "further down", -1: "back up"}[way], from, now)
		}
		return nil
	})
	if err == nil {
		l.r.logf("< the list is %d pixels down, and the boxes stay in place", now)
	}
	return now, err
}

// words returns random words with spaces between them.
func (r *run) words(n int) string {
	var words []string
	for range n {
		words = append(words, r.letter()+r.letter()+r.letter()+r.letter())
	}
	return strings.Join(words, " ")
}

// bands returns where the rows start that have a pixel in this color, with
// empty rows between them.
func bands(p *picture, color rgb, from, to int) []int {
	var starts []int
	inside := false
	for y := from; y < to; y++ {
		has := rowHas(p, y, 0, p.width, color)
		if has && !inside {
			starts = append(starts, y)
		}
		inside = has
	}
	return starts
}
