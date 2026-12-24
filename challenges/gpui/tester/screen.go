package main

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"io"
	"log"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
	"github.com/jezek/xgb/xtest"
)

const (
	screenWidth  = 1280
	screenHeight = 800
)

// screen is an X11 display that exists only in memory. The apps can't tell
// the difference.
type screen struct {
	display string
	server  *exec.Cmd
	conn    *xgb.Conn
	root    xproto.Window
}

func openScreen() (*screen, error) {
	reader, writer, err := os.Pipe()
	if err != nil {
		return nil, fmt.Errorf("tester could not make a pipe: %v", err)
	}
	defer reader.Close()
	// Xvfb picks a free display number and writes it to file 3, once it is
	// ready for connections.
	server := exec.Command("Xvfb", "-displayfd", "3", "-nolisten", "tcp", "-dpi", "96",
		"-screen", "0", fmt.Sprintf("%dx%dx24", screenWidth, screenHeight))
	server.ExtraFiles = []*os.File{writer}
	err = server.Start()
	writer.Close()
	if errors.Is(err, exec.ErrNotFound) {
		return nil, errors.New("Xvfb, the virtual screen, isn't installed in this image. Did the Dockerfile change?")
	} else if err != nil {
		return nil, fmt.Errorf("tester could not start the virtual screen: %v", err)
	}
	xgb.Logger = log.New(io.Discard, "", 0)
	s := &screen{server: server}
	number, err := bufio.NewReader(reader).ReadString('\n')
	if err != nil {
		s.close()
		return nil, errors.New("the virtual screen did not start")
	}
	s.display = ":" + strings.TrimSpace(number)
	if s.conn, err = xgb.NewConnDisplay(s.display); err == nil {
		err = xtest.Init(s.conn)
	}
	if err != nil {
		s.close()
		return nil, fmt.Errorf("tester could not connect to the virtual screen: %v", err)
	}
	s.root = xproto.Setup(s.conn).DefaultScreen(s.conn).Root
	return s, nil
}

func (s *screen) close() {
	if s.conn != nil {
		s.conn.Close()
	}
	s.server.Process.Kill()
	s.server.Wait()
}

// window returns the window on the screen, or 0 if there is none. Libraries
// also make tiny windows that nobody sees, for messages.
func (s *screen) window() xproto.Window {
	tree, err := xproto.QueryTree(s.conn, s.root).Reply()
	if err != nil {
		return 0
	}
	for _, w := range tree.Children {
		attributes, err := xproto.GetWindowAttributes(s.conn, w).Reply()
		if err != nil || attributes.MapState != xproto.MapStateViewable || attributes.Class != xproto.WindowClassInputOutput {
			continue
		}
		if g, err := xproto.GetGeometry(s.conn, xproto.Drawable(w)).Reply(); err == nil && g.Width > 10 && g.Height > 10 {
			return w
		}
	}
	return 0
}

// picture reads the window's pixels.
func (s *screen) picture(w xproto.Window) (*picture, error) {
	g, err := xproto.GetGeometry(s.conn, xproto.Drawable(w)).Reply()
	if err != nil {
		return nil, err
	}
	// Only the part on the screen has pixels.
	width := min(int(g.Width), screenWidth-int(g.X))
	height := min(int(g.Height), screenHeight-int(g.Y))
	reply, err := xproto.GetImage(s.conn, xproto.ImageFormatZPixmap, xproto.Drawable(w), 0, 0,
		uint16(width), uint16(height), 0xffffffff).Reply()
	if err != nil {
		return nil, err
	}
	p := &picture{width: width, height: height, pixels: make([]rgb, width*height)}
	for i := range p.pixels {
		p.pixels[i] = rgb(binary.LittleEndian.Uint32(reply.Data[i*4:]) & 0xffffff)
	}
	return p, nil
}

func (s *screen) resize(w xproto.Window, width, height int) {
	xproto.ConfigureWindow(s.conn, w, xproto.ConfigWindowWidth|xproto.ConfigWindowHeight,
		[]uint32{uint32(width), uint32(height)})
	s.conn.Sync()
}

// clickClose does what the close button in a title bar does.
func (s *screen) clickClose(w xproto.Window) error {
	atom := func(name string) xproto.Atom {
		reply, err := xproto.InternAtom(s.conn, false, uint16(len(name)), name).Reply()
		if err != nil {
			return 0
		}
		return reply.Atom
	}
	message := xproto.ClientMessageEvent{
		Format: 32,
		Window: w,
		Type:   atom("WM_PROTOCOLS"),
		Data:   xproto.ClientMessageDataUnionData32New([]uint32{uint32(atom("WM_DELETE_WINDOW")), 0, 0, 0, 0}),
	}
	return xproto.SendEventChecked(s.conn, false, w, 0, string(message.Bytes())).Check()
}

const leftButton = 1

func (s *screen) moveMouse(x, y int) {
	xtest.FakeInput(s.conn, xproto.MotionNotify, 0, 0, s.root, int16(x), int16(y), 0)
	s.conn.Sync()
}

func (s *screen) press(button byte) {
	xtest.FakeInput(s.conn, xproto.ButtonPress, button, 0, s.root, 0, 0, 0)
	s.conn.Sync()
}

func (s *screen) release(button byte) {
	xtest.FakeInput(s.conn, xproto.ButtonRelease, button, 0, s.root, 0, 0, 0)
	s.conn.Sync()
}

// rgb is a color as 0xrrggbb.
type rgb uint32

func (c rgb) String() string { return fmt.Sprintf("#%06x", uint32(c)) }

func (c rgb) parts() [3]int { return [3]int{int(c >> 16 & 0xff), int(c >> 8 & 0xff), int(c & 0xff)} }

// near says whether two colors look the same. Drawing on a GPU may round a
// little differently.
func (c rgb) near(other rgb, tolerance int) bool {
	a, b := c.parts(), other.parts()
	for i := range a {
		if d := a[i] - b[i]; d > tolerance || d < -tolerance {
			return false
		}
	}
	return true
}

type picture struct {
	width, height int
	pixels        []rgb
}

func (p *picture) at(x, y int) rgb { return p.pixels[y*p.width+x] }

func (p *picture) equal(other *picture) bool {
	if p.width != other.width || p.height != other.height {
		return false
	}
	for i := range p.pixels {
		if !p.pixels[i].near(other.pixels[i], 2) {
			return false
		}
	}
	return true
}

// mostCommon returns the color that most pixels have.
func (p *picture) mostCommon() rgb {
	counts := map[rgb]int{}
	var best rgb
	for _, c := range p.pixels {
		counts[c]++
		if counts[c] > counts[best] {
			best = c
		}
	}
	return best
}

// ink returns the smallest rectangle around everything that isn't background.
func (p *picture) ink(background rgb) image.Rectangle {
	var box image.Rectangle
	for y := range p.height {
		for x := range p.width {
			if !p.at(x, y).near(background, 2) {
				box = box.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return box
}

// box returns the smallest rectangle around the pixels in a color.
func (p *picture) box(color rgb) image.Rectangle {
	var box image.Rectangle
	for y := range p.height {
		for x := range p.width {
			if p.at(x, y).near(color, 2) {
				box = box.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return box
}

func (p *picture) image() image.Image {
	out := image.NewRGBA(image.Rect(0, 0, p.width, p.height))
	for i, c := range p.pixels {
		parts := c.parts()
		out.SetRGBA(i%p.width, i/p.width, color.RGBA{uint8(parts[0]), uint8(parts[1]), uint8(parts[2]), 255})
	}
	return out
}

// eventually polls until ok returns true, and says whether it did.
func eventually(limit time.Duration, ok func() bool) bool {
	for deadline := time.Now().Add(limit); ; time.Sleep(20 * time.Millisecond) {
		if ok() {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
	}
}
