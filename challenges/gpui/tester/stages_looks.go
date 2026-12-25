package main

import (
	"errors"
	"fmt"
	"image"
	"math"

	"github.com/jezek/xgb/xfixes"
)

// The stages of the fourth module, "Make it look good".

func makeATitle(r *run) error {
	background, foreground := r.colors()
	colors := r.vivid(2)
	word := r.words(1)
	sizes := []int{14 + r.rand.Intn(12), 45 + r.rand.Intn(30)}
	if r.rand.Intn(2) == 0 {
		sizes[0], sizes[1] = sizes[1], sizes[0]
	}
	r.logf("> %q with .text_size(%d), and in a box with .text_size(%d)", word, sizes[0], sizes[1])
	if err := r.start(env("BG", background), env("FG", foreground), env("OWN", colors[0]), env("AROUND", colors[1]),
		"WORD="+word, fmt.Sprintf("OWN_SIZE=%d", sizes[0]), fmt.Sprintf("AROUND_SIZE=%d", sizes[1])); err != nil {
		return err
	}
	if _, err := r.see(reactTime, func(p *picture) error {
		var wide [2]float64
		for i, color := range colors {
			box := p.box(color)
			if box.Empty() {
				return fmt.Errorf("expected a text in a box in %v, but no pixel has that color", color)
			}
			if want := float64(sizes[i]) * 1.618; math.Abs(float64(box.Dy())-want) > 1.5 {
				return fmt.Errorf("a line of a text of size %d should be %.0f pixels high, but its box is %d", sizes[i], want, box.Dy())
			}
			text := inkIn(p, box, color)
			if text.Dx() < box.Dx()*3/4 || text.Dy() < sizes[i]/2 {
				return fmt.Errorf("the box is ready for a text of size %d, but the letters in it only take %d x %d of its %d x %d pixels",
					sizes[i], text.Dx(), text.Dy(), box.Dx(), box.Dy())
			}
			if sticksOut(p, box, background) {
				return fmt.Errorf("the letters of the text of size %d don't fit in its box of %d x %d pixels", sizes[i], box.Dx(), box.Dy())
			}
			wide[i] = float64(box.Dx())
		}
		if got, want := wide[0]/wide[1], float64(sizes[0])/float64(sizes[1]); got < want*0.9 || got > want*1.1 {
			return fmt.Errorf("both boxes have the same text, so their widths should be %.2f to 1, like the sizes, but they are %.2f to 1", want, got)
		}
		return nil
	}); err != nil {
		return err
	}
	r.logf("< both texts have their size")
	return nil
}

func makeItBold(r *run) error {
	background, foreground := r.colors()
	colors := r.vivid(2)
	word := r.words(3)
	r.logf("> %q in a box with .font_weight(FontWeight::BOLD), and once without", word)
	if err := r.start(env("BG", background), env("FG", foreground), env("BOLD", colors[0]), env("NORMAL", colors[1]),
		"WORD="+word); err != nil {
		return err
	}
	if _, err := r.see(reactTime, func(p *picture) error {
		var ink [2]float64
		for i, color := range colors {
			name := []string{"bold", "normal"}[i]
			box := p.box(color)
			if box.Empty() {
				return fmt.Errorf("expected the %s text in a box in %v, but no pixel has that color", name, color)
			}
			text := inkIn(p, box, color)
			if text.Dx() < box.Dx()*9/10 || sticksOut(p, box, background) {
				return fmt.Errorf("the %s text and its box, which is %d pixels wide, should have the same size. "+
					"Did you use the same letters to find it?", name, box.Dx())
			}
			for y := box.Min.Y; y < box.Max.Y; y++ {
				for x := box.Min.X; x < box.Max.X; x++ {
					ink[i] += share(p.at(x, y), color, foreground)
				}
			}
		}
		if ink[0] < ink[1]*1.15 {
			return fmt.Errorf("the bold text should have thicker letters than the normal one, but it has %.2f times as much color", ink[0]/ink[1])
		}
		return nil
	}); err != nil {
		return err
	}
	r.logf("< the first is bold, and the second isn't")
	return nil
}

func giveItAir(r *run) error {
	background, _ := r.colors()
	colors := r.vivid(3)
	size, px, py := 40+r.rand.Intn(40), 20+r.rand.Intn(40), 5+r.rand.Intn(12)
	r.logf("> a box with .px(%d).py(%d), and one with only .px(%d)", px, py, px)
	if err := r.start(env("BG", background), env("BOTH", colors[0]), env("SIDES", colors[1]), env("CONTENT", colors[2]),
		fmt.Sprintf("SIZE=%d", size), fmt.Sprintf("PX=%d", px), fmt.Sprintf("PY=%d", py)); err != nil {
		return err
	}
	if _, err := r.see(reactTime, func(p *picture) error {
		for i, y := range []int{py, 0} {
			name := []string{"with .px and .py", "with only .px"}[i]
			box := p.box(colors[i])
			if want := image.Pt(size+2*px, size+2*y); box.Size() != want {
				return fmt.Errorf("the box %s should be %d x %d pixels, but it is %d x %d", name, want.X, want.Y, box.Dx(), box.Dy())
			}
			for _, at := range []image.Point{{px, y}, {px + size - 1, y + size - 1}} {
				if c := p.at(box.Min.X+at.X, box.Min.Y+at.Y); !c.near(colors[2], 2) {
					return fmt.Errorf("the box %s should have %d pixels of space at its left and right side, and %d above and below", name, px, y)
				}
			}
		}
		return nil
	}); err != nil {
		return err
	}
	r.logf("< each side has its own space")
	return nil
}

func keepItNarrow(r *run) error {
	background, _ := r.colors()
	color := r.vivid(1)[0]
	most := 300 + r.rand.Intn(200)
	r.logf("> a box with .flex_1().max_w(%d)", most)
	if err := r.start(env("BG", background), env("COLUMN", color), fmt.Sprintf("MAX=%d", most)); err != nil {
		return err
	}
	for _, width := range []int{most + 200 + r.rand.Intn(300), most - 100 - r.rand.Intn(50)} {
		want := min(most, width-40)
		if err := r.resize(width, 400, func(p *picture) error {
			box := p.box(color)
			if d := box.Dx() - want; d < -1 || d > 1 {
				return fmt.Errorf("the window is %d wide, so the box should be %d, but it is %d", width, want, box.Dx())
			}
			if d := box.Min.X - (width - box.Max.X); d < -2 || d > 2 {
				return fmt.Errorf("the box should be in the middle, but it goes from x %d to x %d", box.Min.X, box.Max.X)
			}
			return nil
		}); err != nil {
			return err
		}
		r.logf("< %d pixels wide in a window of %d", want, width)
	}
	return nil
}

func liftTheCards(r *run) error {
	background := rgb(0xe0e0e0 + r.rand.Intn(32)*0x010101)
	colors := r.vivid(2)
	size, radius := 100+r.rand.Intn(80), 4+r.rand.Intn(12)
	r.logf("> two boxes of %d x %d, and the first with .shadow_md()", size, size)
	if err := r.start(env("BG", background), env("CARD", colors[0]), env("FLAT", colors[1]),
		fmt.Sprintf("SIZE=%d", size), fmt.Sprintf("RADIUS=%d", radius)); err != nil {
		return err
	}
	if _, err := r.see(reactTime, func(p *picture) error {
		card, flat := p.box(colors[0]), p.box(colors[1])
		for i, box := range []image.Rectangle{card, flat} {
			if box.Size() != image.Pt(size, size) {
				return fmt.Errorf("expected a box of %d x %d pixels in %v, but it is %d x %d", size, size, colors[i], box.Dx(), box.Dy())
			}
		}
		// How dark it is this far from the middle of a side, from 0 to 1.
		dark := func(box image.Rectangle, side image.Point, far int) float64 {
			at := middle(box).Add(side.Mul(size/2 + far))
			return share(p.at(at.X, at.Y), background, 0)
		}
		up, down, left, right := image.Pt(0, -1), image.Pt(0, 1), image.Pt(-1, 0), image.Pt(1, 0)
		for _, side := range []image.Point{up, down, left, right} {
			for far := 2; far < 20; far++ {
				if dark(flat, side, far) > 0.01 {
					return errors.New("the second box has no .shadow_md(), but there is a shadow around it")
				}
			}
			if dark(card, side, 25) > 0.01 {
				return errors.New("the shadow should end close to the box, but it is still there 25 pixels away")
			}
		}
		if d := dark(card, down, 2); d < 0.04 {
			return errors.New("expected a shadow below the first box, but there is none")
		} else if d > 0.3 {
			return fmt.Errorf("the shadow should be light, but it is %.0f%% black below the box", d*100)
		}
		if dark(card, left, 2) < 0.01 || dark(card, right, 2) < 0.01 {
			return errors.New("the shadow should be a bit wider than the box, but there is none at its sides")
		}
		if dark(card, down, 2) <= dark(card, up, 2)+0.01 {
			return errors.New("the shadow should be further down than the box, but it is as dark above it as below")
		}
		steps := 0
		for far := 2; far < 25; far++ {
			before, now := dark(card, down, far), dark(card, down, far+1)
			if now > before+0.01 {
				return fmt.Errorf("the shadow should get lighter further away from the box, but it gets darker %d pixels below it", far+1)
			}
			if now < before {
				steps++
			}
		}
		if steps < 4 {
			return errors.New("the shadow should fade out softly, but it has a hard edge")
		}
		return nil
	}); err != nil {
		return err
	}
	r.logf("< a soft shadow around the first box, and more of it below")
	return nil
}

func fadeWhatsDone(r *run) error {
	background, _ := r.colors()
	colors := r.vivid(2)
	text := rgb(0xffffff)
	opacity, inner := 0.3+0.1*float64(r.rand.Intn(4)), 0.3+0.1*float64(r.rand.Intn(4))
	r.logf("> a box with .opacity(%.1f), and in it two boxes and a text. The second box has .opacity(%.1f)", opacity, inner)
	if err := r.start(env("BG", background), env("OUTER", colors[0]), env("INNER", colors[1]), env("TEXT", text),
		fmt.Sprintf("OPACITY=%.1f", opacity), fmt.Sprintf("INNER_OPACITY=%.1f", inner)); err != nil {
		return err
	}
	outer := blend(background, colors[0], opacity)
	if _, err := r.see(reactTime, func(p *picture) error {
		for _, part := range []struct {
			name string
			y    int
			want rgb
		}{
			{"the box", 30, outer},
			{"the first box in it", 70, blend(outer, colors[1], opacity)},
			{"the second box in it", 150, blend(outer, colors[1], opacity*inner)},
		} {
			if c := p.at(60, part.y); !c.near(part.want, 4) {
				return fmt.Errorf("%s should be %v, but it is %v", part.name, part.want, c)
			}
		}
		letter := image.Rect(40, 210, 300, 340)
		faded := blend(outer, text, opacity)
		found := false
		for y := letter.Min.Y; y < letter.Max.Y; y++ {
			for x := letter.Min.X; x < letter.Max.X; x++ {
				c := p.at(x, y)
				if share(c, outer, text) > opacity+0.05 {
					return fmt.Errorf("the text should be faded to %v, but there is a pixel in %v", faded, c)
				}
				found = found || c.near(faded, 4)
			}
		}
		if !found {
			return fmt.Errorf("expected a letter in %v, but no pixel has that color", faded)
		}
		return nil
	}); err != nil {
		return err
	}
	r.logf("< everything in the box is faded")
	return nil
}

func shortenLongTasks(r *run) error {
	background, foreground := r.colors()
	color := r.vivid(1)[0]
	size := 20 + r.rand.Intn(20)
	start := func(title string, truncate bool) error {
		return r.start(env("BG", background), env("FG", foreground), env("RIGHT", color), "TITLE="+title,
			fmt.Sprintf("SIZE=%d", size), fmt.Sprintf("TRUNCATE=%t", truncate))
	}
	r.logf("> a long title with .truncate(), before another box")
	if err := start(r.words(40), true); err != nil {
		return err
	}
	check := func(p *picture) error {
		right := p.box(color)
		if right.Dx() != 40 || right.Max.X != p.width-20 {
			return fmt.Errorf("the box after the title should go from x %d to x %d, but it goes from x %d to x %d",
				p.width-60, p.width-20, right.Min.X, right.Max.X)
		}
		title := inkIn(p, image.Rect(0, 0, right.Min.X, p.height), background)
		if title.Empty() {
			return errors.New("expected the start of the title, but there is nothing")
		}
		if left := right.Min.X - title.Max.X; left > size*2 {
			return fmt.Errorf("the title could be longer: there are %d pixels left after it", left)
		}
		if title.Dy() > size*3/2 {
			return errors.New("the title should stay on one line")
		}
		if !dots(p, title, background, size) {
			return errors.New("the title doesn't fit, so it should end in \"…\", but it doesn't")
		}
		return nil
	}
	if _, err := r.see(reactTime, check); err != nil {
		return err
	}
	r.logf("< the title ends in \"…\"")
	if err := r.resized(check); err != nil {
		return err
	}
	short := r.words(2)
	r.logf("> %q, with and without .truncate()", short)
	if err := start(short, false); err != nil {
		return err
	}
	whole, err := r.see(reactTime, func(p *picture) error {
		if inkIn(p, image.Rect(0, 0, p.width-60, p.height), background).Empty() {
			return errors.New("expected a title, but there is none")
		}
		return drawn(p, background)
	})
	if err != nil {
		return err
	}
	if err := start(short, true); err != nil {
		return err
	}
	if _, err := r.see(reactTime, func(p *picture) error {
		if !p.equal(whole) {
			return fmt.Errorf("%q fits, so .truncate() should change nothing, but it looks different", short)
		}
		return nil
	}); err != nil {
		return err
	}
	r.logf("< a title that fits stays as it is")
	return nil
}

func hideTheButtons(r *run) error {
	background, _ := r.colors()
	colors := r.vivid(4)
	rows, button, inside := colors[:2], colors[2], colors[3]
	size := 100 + r.rand.Intn(100)
	r.logf("> two boxes with .group(\"row\"), each with a button that only shows with .group_hover(\"row\", ...)")
	if err := r.start(env("BG", background), env("FIRST", rows[0]), env("SECOND", rows[1]), env("BUTTON", button),
		env("INSIDE", inside), fmt.Sprintf("SIZE=%d", size)); err != nil {
		return err
	}
	// Where the box starts that has the mouse on it, or -1.
	check := func(row int) func(*picture) error {
		return func(p *picture) error {
			for i, color := range rows {
				if box := p.box(color); box.Size() != image.Pt(size, size) {
					return fmt.Errorf("expected a box of %d x %d pixels in %v, but it is %d x %d", size, size, color, box.Dx(), box.Dy())
				}
				corner := image.Pt(40, 40+i*(size+20))
				for _, part := range []struct {
					name  string
					at    int
					color rgb
				}{{"button", 5, button}, {"box in the button", 20, inside}} {
					c := p.at(corner.X+part.at, corner.Y+part.at)
					if i == row && !c.near(part.color, 2) {
						return fmt.Errorf("the mouse is on box %d, so its %s should be there in %v, but the pixel is %v", i+1, part.name, part.color, c)
					}
					if i != row && !c.near(color, 2) {
						return fmt.Errorf("the mouse isn't on box %d, so its %s should be invisible, but the pixel is %v", i+1, part.name, c)
					}
				}
			}
			return nil
		}
	}
	at := func(row int) image.Point {
		return image.Pt(20+60+r.rand.Intn(size-70), 20+row*(size+20)+5+r.rand.Intn(size-10))
	}
	first := r.rand.Intn(2)
	for _, step := range []struct {
		where string
		at    image.Point
		row   int
	}{
		{"away from both boxes", image.Pt(20+size+100, 100), -1},
		{fmt.Sprintf("to box %d", first+1), at(first), first},
		{fmt.Sprintf("to box %d", 2-first), at(1 - first), 1 - first},
		{"to its button", image.Pt(60, 60+(1-first)*(size+20)), 1 - first},
		{"away again", image.Pt(20+size+100, 100), -1},
	} {
		r.logf("> move the mouse %s", step.where)
		r.moveTo(step.at)
		if _, err := r.see(reactTime, check(step.row)); err != nil {
			return err
		}
	}
	r.logf("< only the box with the mouse shows its button")
	return nil
}

func switchToDark(r *run) error {
	background, _ := r.colors()
	colors := r.vivid(3)
	r.logf("> a button with .cursor_pointer(), and a box without")
	if err := r.start(env("BG", background), env("BUTTON", colors[0]), env("INSIDE", colors[1]), env("OTHER", colors[2])); err != nil {
		return err
	}
	if _, err := r.see(reactTime, func(p *picture) error {
		for i, name := range []string{"button", "box in the button", "other box"} {
			if p.box(colors[i]).Empty() {
				return fmt.Errorf("expected the %s in %v, but no pixel has that color", name, colors[i])
			}
		}
		return nil
	}); err != nil {
		return err
	}
	outside := image.Pt(230+r.rand.Intn(100), 200+r.rand.Intn(100))
	button := image.Pt(45+r.rand.Intn(90), 45+r.rand.Intn(10))
	r.logf("> move the mouse next to both, and then on the button")
	r.moveTo(outside)
	pause()
	before, err := r.screen.cursor()
	if err != nil {
		return err
	}
	r.moveTo(button)
	hand := before
	if !eventually(reactTime, func() bool {
		hand, err = r.screen.cursor()
		return err == nil && hand != before
	}) {
		if r.app.ended() {
			return errors.New("the app ended" + r.app.how())
		}
		return errors.New("the mouse is on the button, so it should be a hand, but it still looks as usual")
	}
	r.logf("< it looks different there")
	for _, step := range []struct {
		where string
		at    image.Point
		hand  bool
	}{
		{"next to both", outside, false},
		{"on the button", button, true},
		{"on the other box", image.Pt(185+r.rand.Intn(90), 45+r.rand.Intn(90)), false},
		{"on the box in the button", image.Pt(65+r.rand.Intn(30), 65+r.rand.Intn(30)), true},
		{"next to both", outside, false},
	} {
		r.logf("> move the mouse %s", step.where)
		r.moveTo(step.at)
		if !eventually(reactTime, func() bool {
			now, err := r.screen.cursor()
			return err == nil && (now == hand) == step.hand
		}) {
			if r.app.ended() {
				return errors.New("the app ended" + r.app.how())
			}
			if step.hand {
				return fmt.Errorf("the mouse is %s, so it should be the same hand as before, but it isn't", step.where)
			}
			return fmt.Errorf("the mouse is %s, so it should look different than on the button, but it doesn't", step.where)
		}
		r.logf("< %s", map[bool]string{true: "a hand", false: "the usual arrow"}[step.hand])
	}
	return nil
}

// cursor returns what the mouse looks like now. Two that look the same are
// equal.
func (s *screen) cursor() (string, error) {
	if err := xfixes.Init(s.conn); err != nil {
		return "", fmt.Errorf("tester could not look at the mouse: %v", err)
	}
	if _, err := xfixes.QueryVersion(s.conn, 5, 0).Reply(); err != nil {
		return "", fmt.Errorf("tester could not look at the mouse: %v", err)
	}
	reply, err := xfixes.GetCursorImage(s.conn).Reply()
	if err != nil {
		return "", fmt.Errorf("tester could not look at the mouse: %v", err)
	}
	return fmt.Sprint(reply.Width, reply.Height, reply.Xhot, reply.Yhot, reply.CursorImage), nil
}

// drawn says if the end of the window has its color. The picture arrives in
// parts, so one that is compared with another has to be complete.
func drawn(p *picture, background rgb) error {
	if c := p.at(p.width-1, p.height-1); !c.near(background, 2) {
		return fmt.Errorf("the last pixel of the window should be %v, but it is %v", background, c)
	}
	return nil
}

// inkIn returns the smallest rectangle around everything in a box that doesn't
// have its color.
func inkIn(p *picture, box image.Rectangle, color rgb) image.Rectangle {
	var ink image.Rectangle
	for y := box.Min.Y; y < box.Max.Y; y++ {
		for x := box.Min.X; x < box.Max.X; x++ {
			if !p.at(x, y).near(color, 8) {
				ink = ink.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return ink
}

// sticksOut says if there is something to the right of a box.
func sticksOut(p *picture, box image.Rectangle, background rgb) bool {
	return !inkIn(p, image.Rect(box.Max.X+1, box.Min.Y, p.width, box.Max.Y), background).Empty()
}

// share says how much of the way it is from one color to another, from 0 to 1.
func share(c, from, to rgb) float64 {
	a, b, m := from.parts(), to.parts(), c.parts()
	most, at := 0, 0.0
	for i := range a {
		if d := b[i] - a[i]; max(d, -d) > most {
			most, at = max(d, -d), float64(m[i]-a[i])/float64(d)
		}
	}
	return min(max(at, 0), 1)
}

// blend returns the color of a box in over with this opacity, on top of under.
func blend(under, over rgb, opacity float64) rgb {
	a, b := under.parts(), over.parts()
	var c rgb
	for i := range a {
		c = c<<8 | rgb(math.Round(float64(a[i])*(1-opacity)+float64(b[i])*opacity))
	}
	return c
}

// dots says if a line of text ends in three dots.
func dots(p *picture, text image.Rectangle, background rgb, size int) bool {
	x := text.Max.X - 1
	bottom := 0
	for i := range 3 {
		var dot image.Rectangle
		for ; x >= text.Min.X; x-- {
			column := inkIn(p, image.Rect(x, text.Min.Y, x+1, text.Max.Y), background)
			if column.Empty() {
				if dot.Empty() {
					continue
				}
				break
			}
			dot = dot.Union(column)
		}
		if dot.Empty() || dot.Dx() > size/4+2 || dot.Dy() > size/4+2 {
			return false
		}
		if i > 0 && dot.Max.Y != bottom {
			return false
		}
		bottom = dot.Max.Y
	}
	return true
}
