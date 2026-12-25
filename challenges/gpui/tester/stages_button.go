package main

import (
	"errors"
	"fmt"
	"image"
	"math"
	"slices"
)

// The stages of the second module, "A real button".

func putABoxInTheBox(r *run) error {
	background, foreground := r.colors()
	color := r.vivid(1)[0]
	size := 60 + r.rand.Intn(140)
	start := func(textToo bool) error {
		return r.start(env("BG", background), env("FG", foreground), env("BOX", color),
			fmt.Sprintf("SIZE=%d", size), fmt.Sprintf("TEXT_TOO=%t", textToo))
	}
	r.logf("> div().child(div().size(%d.0).bg(rgb(0x%06x)))", size, uint32(color))
	if err := start(false); err != nil {
		return err
	}
	want := image.Rect(0, 0, size, size)
	inTheCorner := func(p *picture) error {
		for y := range p.height {
			for x := range p.width {
				expected := background
				if image.Pt(x, y).In(want) {
					expected = color
				}
				if c := p.at(x, y); !c.near(expected, 2) {
					return fmt.Errorf("expected a box of %d x %d pixels in the top left corner, but the pixel at x %d, y %d is %v and not %v",
						size, size, x, y, c, expected)
				}
			}
		}
		return nil
	}
	if _, err := r.see(reactTime, inTheCorner); err != nil {
		return err
	}
	r.logf("< a box of %d x %d pixels in the corner", size, size)
	if err := r.resize(size-20, size-30, inTheCorner); err != nil {
		return fmt.Errorf("the box doesn't fit in the window anymore: %v", err)
	}
	r.logf("< the part that fits is still there")

	r.logf("> the same box, after a text")
	if err := start(true); err != nil {
		return err
	}
	if _, err := r.see(reactTime, func(p *picture) error {
		if p.box(color).Empty() {
			return fmt.Errorf("expected a box in %v, but no pixel has that color", color)
		}
		if p.box(foreground).Empty() {
			return fmt.Errorf("expected a text in %v too, but no pixel has that color", foreground)
		}
		return nil
	}); err != nil {
		return err
	}
	r.logf("< both are there")
	return nil
}

func giveEachItsPlace(r *run) error {
	background, foreground := r.colors()
	color := r.vivid(1)[0]
	size := 40 + r.rand.Intn(60)
	for _, boxFirst := range []bool{false, true} {
		first, second := "the text", "the box"
		if boxFirst {
			first, second = second, first
		}
		r.logf("> a text and a box of %d x %d, %s first", size, size, first)
		if err := r.start(env("BG", background), env("FG", foreground), env("BOX", color),
			fmt.Sprintf("SIZE=%d", size), fmt.Sprintf("BOX_FIRST=%t", boxFirst)); err != nil {
			return err
		}
		check := func(p *picture) error {
			box, text, err := boxAndText(p, color, foreground, size)
			if err != nil {
				return err
			}
			left, right := text, box
			if boxFirst {
				left, right = box, text
			}
			if left.Max.X > right.Min.X {
				return fmt.Errorf("expected %s left of %s, but %s ends at x %d and %s starts at x %d",
					first, second, first, left.Max.X, second, right.Min.X)
			}
			if right.Min.X-left.Max.X > 8 {
				return fmt.Errorf("expected %s right next to %s, but there are %d pixels between them", second, first, right.Min.X-left.Max.X)
			}
			if err := centered(p, "x", left.Min.X, right.Max.X); err != nil {
				return err
			}
			return centered(p, "y", box.Min.Y, box.Max.Y)
		}
		if _, err := r.see(reactTime, check); err != nil {
			return err
		}
		r.logf("< they are next to each other, in the middle")
		if err := r.resized(check); err != nil {
			return err
		}
	}
	return nil
}

func oneBelowTheOther(r *run) error {
	background, foreground := r.colors()
	color := r.vivid(1)[0]
	size := 40 + r.rand.Intn(40)
	gap := r.rand.Intn(10)
	gaps := [2]int{gap, gap + 15 + r.rand.Intn(20)}
	var seen [2]int
	for i, gap := range gaps {
		r.logf("> a text and a box with .flex_col().gap(%d.0)", gap)
		if err := r.start(env("BG", background), env("FG", foreground), env("BOX", color),
			fmt.Sprintf("SIZE=%d", size), fmt.Sprintf("GAP=%d", gap)); err != nil {
			return err
		}
		check := func(p *picture) error {
			box, text, err := boxAndText(p, color, foreground, size)
			if err != nil {
				return err
			}
			if text.Max.Y > box.Min.Y {
				return fmt.Errorf("expected the text above the box, but it ends at y %d and the box starts at y %d", text.Max.Y, box.Min.Y)
			}
			if err := centered(p, "x", text.Min.X, text.Max.X); err != nil {
				return fmt.Errorf("the text: %v", err)
			}
			if err := centered(p, "x", box.Min.X, box.Max.X); err != nil {
				return fmt.Errorf("the box: %v", err)
			}
			// The line of the text has some empty space above the letters.
			if d := text.Min.Y - (p.height - box.Max.Y); d < 0 || d > 30 {
				return fmt.Errorf("expected about as much space above the text as below the box, but there are %d and %d pixels",
					text.Min.Y, p.height-box.Max.Y)
			}
			seen[i] = box.Min.Y - text.Max.Y
			return nil
		}
		if _, err := r.see(reactTime, check); err != nil {
			return err
		}
		r.logf("< the text is above the box")
		if i == 1 {
			if err := r.resized(check); err != nil {
				return err
			}
		}
	}
	if d := (seen[1] - seen[0]) - (gaps[1] - gaps[0]); d < -2 || d > 2 {
		return fmt.Errorf("a gap of %d should put the box %d pixels further away than a gap of %d, but it is %d pixels",
			gaps[1], gaps[1]-gaps[0], gaps[0], seen[1]-seen[0])
	}
	r.logf("< the gaps are right")
	return nil
}

func fitTheBoxToItsText(r *run) error {
	background, foreground := r.colors()
	colors := r.vivid(2)
	color, labelColor := colors[0], colors[1]
	padding := 6 + r.rand.Intn(12)
	word := r.letter() + r.letter()
	for _, t := range []struct {
		label    string
		padding  int
		ownColor bool
	}{
		{word, padding, true},
		{word + r.letter() + r.letter() + r.letter(), padding + 10, true},
		{word, padding, false},
	} {
		want, more := foreground, ""
		if t.ownColor {
			want, more = labelColor, fmt.Sprintf(".text_color(rgb(0x%06x))", uint32(labelColor))
		}
		r.logf("> div().p(%d.0)%s.child(%q) in the window", t.padding, more, t.label)
		if err := r.start(env("BG", background), env("FG", foreground), env("BOX", color), env("LABEL_COLOR", labelColor),
			fmt.Sprintf("PADDING=%d", t.padding), "LABEL="+t.label, fmt.Sprintf("OWN_COLOR=%t", t.ownColor)); err != nil {
			return err
		}
		if _, err := r.see(reactTime, func(p *picture) error {
			box := p.box(color)
			if box.Empty() {
				return fmt.Errorf("expected a box in %v around the text, but no pixel has that color", color)
			}
			text := p.box(want)
			if text.Empty() {
				return fmt.Errorf("expected the text %q in %v, but no pixel has that color", t.label, want)
			}
			if !text.In(box) {
				return fmt.Errorf("expected the text inside its box, but the text is at %v and the box at %v", text, box)
			}
			if d := box.Dx() - text.Dx() - 2*t.padding; d < -2 || d > 9 {
				return fmt.Errorf("the text is %d pixels wide and the padding is %d, so the box should be about %d wide, but it is %d",
					text.Dx(), t.padding, text.Dx()+2*t.padding, box.Dx())
			}
			// A line of text of size 30 is 48.54 high.
			if d := box.Dy() - 49 - 2*t.padding; d < -2 || d > 2 {
				return fmt.Errorf("a line of text is about 49 pixels high and the padding is %d, so the box should be about %d high, but it is %d",
					t.padding, 49+2*t.padding, box.Dy())
			}
			if d := (text.Min.X - box.Min.X) - (box.Max.X - text.Max.X); d < -6 || d > 6 {
				return fmt.Errorf("expected as much space left of the text as right of it, but there are %d and %d pixels",
					text.Min.X-box.Min.X, box.Max.X-text.Max.X)
			}
			if err := centered(p, "x", box.Min.X, box.Max.X); err != nil {
				return fmt.Errorf("the box: %v", err)
			}
			return centered(p, "y", box.Min.Y, box.Max.Y)
		}); err != nil {
			return err
		}
		r.logf("< the box fits its text")
	}
	return nil
}

func roundTheCorners(r *run) error {
	color := r.vivid(1)[0]
	radius := 8 + r.rand.Intn(17)
	r.logf("> div().p(24.0).rounded(%d.0)", radius)
	box, background, err := r.button(color, 24, fmt.Sprintf("RADIUS=%d", radius))
	if err != nil {
		return err
	}
	_, err = r.see(reactTime, func(p *picture) error {
		mixed := 0
		for y := box.Min.Y; y < box.Max.Y; y++ {
			for x := box.Min.X; x < box.Max.X; x++ {
				// How far the pixel is from the nearest sides.
				fromSide := math.Min(float64(x-box.Min.X), float64(box.Max.X-1-x)) + 0.5
				fromEnd := math.Min(float64(y-box.Min.Y), float64(box.Max.Y-1-y)) + 0.5
				if fromSide >= float64(radius) || fromEnd >= float64(radius) {
					if fromSide > 1 && fromSide < 20 && !p.at(x, y).near(color, 2) {
						return fmt.Errorf("the pixel at x %d, y %d isn't in a corner, so it should be %v, but it is %v", x, y, color, p.at(x, y))
					}
					continue
				}
				outside := math.Hypot(float64(radius)-fromSide, float64(radius)-fromEnd) - float64(radius)
				switch c := p.at(x, y); {
				case outside > 1.2 && !c.near(background, 2):
					return fmt.Errorf("the pixel at x %d, y %d is outside the round corner, so it should be %v, but it is %v", x, y, background, c)
				case outside < -1.2 && !c.near(color, 2):
					return fmt.Errorf("the pixel at x %d, y %d is inside the round corner, so it should be %v, but it is %v", x, y, color, c)
				case !c.near(color, 8) && !c.near(background, 8):
					mixed++
				}
			}
		}
		if mixed < 2*radius {
			return fmt.Errorf("expected smooth corners, with pixels that mix %v and %v, but there are only %d", color, background, mixed)
		}
		return nil
	})
	if err != nil {
		return err
	}
	r.logf("< the corners are round and smooth")
	return nil
}

func clickOnlyTheButton(r *run) error {
	r.logf("> a text and a button with on_click")
	box, _, err := r.button(r.vivid(1)[0], 10+r.rand.Intn(20))
	if err != nil {
		return err
	}
	for _, i := range r.rand.Perm(4) {
		in, out := box.Inset(4), box.Inset(-4)
		inside := []image.Point{in.Min, in.Max, {in.Min.X, in.Max.Y}, {in.Max.X, in.Min.Y}}[i]
		middle := box.Min.Add(box.Size().Div(2))
		outside := []image.Point{{out.Min.X, middle.Y}, {out.Max.X, middle.Y}, {middle.X, out.Min.Y}, {middle.X, out.Max.Y}}[i]
		r.logf("> click on the button")
		r.clickAt(inside)
		if err := r.clicked(); err != nil {
			return err
		}
		r.logf("> click next to it, at x %d, y %d", outside.X, outside.Y)
		r.clickAt(outside)
		if err := r.notClicked("the click wasn't on the button"); err != nil {
			return err
		}
	}
	return nil
}

func lightItUp(r *run) error {
	colors := r.vivid(2)
	color, hover := colors[0], colors[1]
	r.logf("> a button in %v with .hover(|style| style.bg(rgb(0x%06x)))", color, uint32(hover))
	box, _, err := r.button(color, 10+r.rand.Intn(20), env("HOVER", hover))
	if err != nil {
		return err
	}
	for _, away := range []struct {
		how string
		at  image.Point
	}{
		{"next to it", image.Pt(box.Min.X-5, box.Min.Y+5)},
		{"out of the window", image.Pt(screenWidth-2, screenHeight-2)},
	} {
		if away.at.X > box.Max.X {
			if r.apps.realRev != "" {
				// GPUI keeps the color on this screen until the mouse comes back.
				break
			}
			// The button is still in the window, but the mouse can get out of it.
			r.screen.resize(r.app.window, 600, 400)
			if box, err = r.findButton(color); err != nil {
				return err
			}
		}
		r.logf("> move the mouse on the button")
		r.moveTo(box.Min.Add(image.Pt(5, 5)))
		if err := r.buttonIs(box, hover); err != nil {
			return err
		}
		r.logf("> move it %s", away.how)
		r.moveTo(away.at)
		if err := r.buttonIs(box, color); err != nil {
			return err
		}
	}
	return nil
}

func showThePress(r *run) error {
	colors := r.vivid(3)
	color, hover, active := colors[0], colors[1], colors[2]
	r.logf("> a button in %v, with %v for hover and %v for active", color, hover, active)
	box, _, err := r.button(color, 10+r.rand.Intn(20), env("HOVER", hover), env("ACTIVE", active))
	if err != nil {
		return err
	}
	on, beside := box.Min.Add(image.Pt(5, 5)), box.Min.Add(image.Pt(-5, 5))
	for range 2 {
		r.logf("> press the button, and hold it")
		r.moveTo(on)
		r.screen.press(leftButton)
		if err := r.buttonIs(box, active); err != nil {
			return err
		}
		r.logf("> let go")
		r.screen.release(leftButton)
		if err := r.buttonIs(box, hover); err != nil {
			return err
		}
	}
	r.logf("> press next to the button, and hold it")
	r.moveTo(beside)
	r.screen.press(leftButton)
	pause()
	err = r.buttonIs(box, color)
	r.screen.release(leftButton)
	return err
}

func changeYourMind(r *run) error {
	r.logf("> a button with on_click")
	box, _, err := r.button(r.vivid(1)[0], 10+r.rand.Intn(20))
	if err != nil {
		return err
	}
	on, beside := box.Min.Add(image.Pt(5, 5)), box.Min.Add(image.Pt(-5, 5))
	drag := func(path ...image.Point) {
		r.moveTo(path[0])
		r.screen.press(leftButton)
		for _, at := range path[1:] {
			r.moveTo(at)
			pause()
		}
		r.screen.release(leftButton)
	}
	r.logf("> click on the button")
	drag(on)
	if err := r.clicked(); err != nil {
		return err
	}
	r.logf("> press the button, move away, and let go")
	drag(on, beside)
	if err := r.notClicked("the mouse wasn't on the button anymore"); err != nil {
		return err
	}
	r.logf("> press next to the button, move onto it, and let go")
	drag(beside, on)
	if err := r.notClicked("the button wasn't the one that was pressed"); err != nil {
		return err
	}
	r.logf("> press the button, move away, come back, and let go")
	drag(on, beside, on)
	return r.clicked()
}

func addAMinusButton(r *run) error {
	background, foreground := r.colors()
	colors := r.vivid(2)
	minus, plus := colors[0], colors[1]
	count, width, gap := 5+r.rand.Intn(40), 60+r.rand.Intn(40), 10+r.rand.Intn(20)
	r.logf("> a counter at %d, with two buttons with .w(%d.0) in a box with .gap(%d.0)", count, width, gap)
	start := func(count int) error {
		if err := r.start(env("BG", background), env("FG", foreground), env("MINUS", minus), env("PLUS", plus),
			fmt.Sprintf("COUNT=%d", count), fmt.Sprintf("WIDTH=%d", width), fmt.Sprintf("GAP=%d", gap)); err != nil {
			return err
		}
		r.moveTo(image.Pt(1, 1))
		return r.shown(background)
	}
	pictures := map[int]*picture{}
	for _, n := range []int{count - 1, count, count + 1} {
		if err := start(n); err != nil {
			return err
		}
		var err error
		if pictures[n], err = r.see(reactTime, func(p *picture) error { return onBackground(p, background) }); err != nil {
			return err
		}
	}
	if err := start(count); err != nil {
		return err
	}
	var left, right image.Rectangle
	if _, err := r.see(reactTime, func(p *picture) error {
		left, right = p.box(minus), p.box(plus)
		if left.Empty() || right.Empty() {
			return fmt.Errorf("expected a button in %v and one in %v, but at least one is missing", minus, plus)
		}
		for _, box := range []image.Rectangle{left, right} {
			if d := box.Dx() - width; d < -1 || d > 1 {
				return fmt.Errorf("expected buttons that are %d pixels wide, but one is %d", width, box.Dx())
			}
		}
		if left.Min.Y != right.Min.Y {
			return fmt.Errorf("expected the buttons side by side, but one starts at y %d and the other at y %d", left.Min.Y, right.Min.Y)
		}
		if d := right.Min.X - left.Max.X - gap; d < -1 || d > 1 {
			return fmt.Errorf("expected %d pixels between the buttons, but there are %d", gap, right.Min.X-left.Max.X)
		}
		if err := centered(p, "x", left.Min.X, right.Max.X); err != nil {
			return fmt.Errorf("the two buttons: %v", err)
		}
		return nil
	}); err != nil {
		return err
	}
	r.logf("< two buttons, side by side")
	middle := func(box image.Rectangle) image.Point { return box.Min.Add(image.Pt(5, box.Dy()/2)) }
	for _, step := range []struct {
		name string
		at   image.Point
		by   int
	}{{"+", middle(right), 1}, {"-", middle(left), -1}, {"-", middle(left), -1}} {
		count += step.by
		r.logf("> click on %q", step.name)
		r.clickAt(step.at)
		if err := r.counted(count); err != nil {
			return err
		}
		if r.app.next("count", quietTime) != "" {
			return errors.New("one click called more than one listener")
		}
		r.moveTo(image.Pt(1, 1))
		if _, err := r.see(reactTime, func(p *picture) error {
			if !p.equal(pictures[count]) {
				return fmt.Errorf("expected the window to show \"Count: %d\", like an app that starts at %d", count, count)
			}
			return nil
		}); err != nil {
			return err
		}
	}
	r.logf("> click between the buttons")
	r.clickAt(image.Pt((left.Max.X+right.Min.X)/2, middle(left).Y))
	if r.app.next("count", quietTime) != "" {
		return errors.New("a listener was called, but the click was between the buttons")
	}
	r.logf("< nothing happens")
	return nil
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

// button starts this stage's app, which has one button, and finds it.
func (r *run) button(color rgb, padding int, more ...string) (box image.Rectangle, background rgb, err error) {
	background, foreground := r.colors()
	// The mouse starts away from the button.
	r.screen.moveMouse(1, 1)
	if err := r.start(append(more, env("BG", background), env("FG", foreground), env("BOX", color),
		fmt.Sprintf("PADDING=%d", padding))...); err != nil {
		return box, background, err
	}
	box, err = r.findButton(color)
	return box, background, err
}

// findButton waits until there is a button, and says where.
func (r *run) findButton(color rgb) (box image.Rectangle, err error) {
	pause()
	_, err = r.see(reactTime, func(p *picture) error {
		box = p.box(color)
		if box.Dx() < 30 || box.Dy() < 30 {
			return fmt.Errorf("expected a button in %v, but %d x %d pixels have that color", color, box.Dx(), box.Dy())
		}
		return nil
	})
	return box, err
}

// buttonIs waits until the button has a color. It looks near its corner, where
// the text isn't.
func (r *run) buttonIs(box image.Rectangle, color rgb) error {
	_, err := r.see(reactTime, func(p *picture) error {
		at := box.Min.Add(image.Pt(3, 3))
		if c := p.at(at.X, at.Y); !c.near(color, 2) {
			return fmt.Errorf("expected the button to be %v now, but it is %v", color, c)
		}
		return nil
	})
	if err == nil {
		r.logf("< the button is %v", color)
	}
	return err
}

func (r *run) clicked() error {
	if r.app.next("clicked", reactTime) == "" {
		return r.notCalled()
	}
	if r.app.next("clicked", quietTime) != "" {
		return errors.New("one click called the listener twice")
	}
	r.logf("< the listener was called")
	return nil
}

func (r *run) notClicked(why string) error {
	if r.app.next("clicked", quietTime) != "" {
		return errors.New("the listener was called, but " + why)
	}
	if r.app.ended() {
		return errors.New("the app ended" + r.app.how())
	}
	r.logf("< nothing happens")
	return nil
}

// boxAndText finds a square box without anything in it, and a text next to it.
func boxAndText(p *picture, color, textColor rgb, size int) (box, text image.Rectangle, err error) {
	box, text = p.box(color), p.box(textColor)
	if box.Empty() {
		return box, text, fmt.Errorf("expected a box in %v, but no pixel has that color", color)
	}
	if text.Empty() {
		return box, text, fmt.Errorf("expected a text in %v, but no pixel has that color", textColor)
	}
	if d := box.Size().Sub(image.Pt(size, size)); d.X < -1 || d.X > 1 || d.Y < -1 || d.Y > 1 {
		return box, text, fmt.Errorf("expected a box of %d x %d pixels, but it is %d x %d", size, size, box.Dx(), box.Dy())
	}
	return box, text, nil
}

// centered checks that something from start to end is in the middle of the
// window, along x or y.
func centered(p *picture, axis string, start, end int) error {
	length, before, after := p.width, "left of", "right of"
	if axis == "y" {
		length, before, after = p.height, "above", "below"
	}
	if d := start - (length - end); d < -8 || d > 8 {
		return fmt.Errorf("expected as much space %s it as %s it, but there are %d and %d pixels", before, after, start, length-end)
	}
	return nil
}

// vivid returns random bright colors. One part of each is much darker than in
// the colors that colors returns, so mixing those can't give one of these.
func (r *run) vivid(n int) []rgb {
	parts := [3]int{0, 120, 235}
	var colors []rgb
	for _, i := range r.rand.Perm(6)[:n] {
		order := [6][3]int{{0, 1, 2}, {0, 2, 1}, {1, 0, 2}, {1, 2, 0}, {2, 0, 1}, {2, 1, 0}}[i]
		var c rgb
		for _, part := range order {
			c = c<<8 | rgb(parts[part]+r.rand.Intn(6))
		}
		colors = append(colors, c)
	}
	return colors
}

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
