package main

import (
	"bufio"
	"errors"
	"fmt"
	"image"
	"image/png"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/jezek/xgb/xproto"
)

const (
	// startTime is how long an app may take to show its window.
	startTime = 10 * time.Second
	// reactTime is how long it may take to react to the user.
	reactTime = 3 * time.Second
	// quietTime is how long the tester waits to see that nothing happens.
	quietTime = 300 * time.Millisecond
	// mark starts every line that the test apps print themselves. Other lines
	// come from the learner's code.
	mark = "\x1f"
)

// run is one stage being tested. It has at most one app open at a time.
type run struct {
	stage  int
	apps   *apps
	screen *screen
	rand   *rand.Rand
	app    *program
}

func (r *run) logf(format string, args ...any) { logf(r.stage, format, args...) }

// program is a running test app.
type program struct {
	cmd    *exec.Cmd
	window xproto.Window
	done   chan struct{} // closed when the app has ended
	mu     sync.Mutex
	said   []string
	heard  int // how many lines of said the test has read
}

// start starts this stage's app and waits for its window. env tells the app
// what to show.
func (r *run) start(env ...string) error {
	r.stop()
	cmd := exec.Command(r.apps.binary, fmt.Sprint(r.stage))
	cmd.Dir = r.apps.appDir
	if r.apps.realRev != "" {
		cmd.Dir = r.apps.dir
	}
	cmd.Env = append(os.Environ(), "DISPLAY="+r.screen.display, "WAYLAND_DISPLAY=")
	cmd.Env = append(cmd.Env, env...)
	reader, writer, err := os.Pipe()
	if err != nil {
		return fmt.Errorf("tester could not make a pipe: %v", err)
	}
	cmd.Stdout, cmd.Stderr = writer, writer
	err = cmd.Start()
	writer.Close()
	if err != nil {
		return fmt.Errorf("tester could not start the app: %v", err)
	}
	p := &program{cmd: cmd, done: make(chan struct{})}
	r.app = p
	go func() {
		p.read(reader)
		reader.Close()
		cmd.Wait()
		close(p.done)
	}()

	if !eventually(startTime, func() bool {
		p.window = r.screen.window()
		return p.window != 0 || p.ended()
	}) {
		return fmt.Errorf("no window opened within %v", startTime)
	}
	if p.window == 0 {
		return errors.New("the app ended before it opened a window" + p.how())
	}
	return nil
}

func (p *program) read(from *os.File) {
	const maxLines = 200
	count := 0
	lines := bufio.NewReader(from)
	for {
		line, err := lines.ReadString('\n')
		line = strings.TrimRight(line, "\n")
		if own, ok := strings.CutPrefix(line, mark); ok {
			p.mu.Lock()
			p.said = append(p.said, own)
			p.mu.Unlock()
		} else if line != "" {
			if count++; count <= maxLines {
				fmt.Printf("[your code] %s\n", line)
			}
		}
		if err != nil {
			return
		}
	}
}

func (p *program) ended() bool {
	select {
	case <-p.done:
		return true
	default:
		return false
	}
}

// how explains the end of an app that ended.
func (p *program) how() string {
	switch code := p.cmd.ProcessState.ExitCode(); code {
	case 0:
		return ""
	case 101:
		return ": it panicked (see the message above)"
	default:
		return fmt.Sprintf(" (%v)", p.cmd.ProcessState)
	}
}

// next returns the next line that the app said and that starts with prefix, or
// "" if it doesn't say one in time.
func (p *program) next(prefix string, limit time.Duration) string {
	found := ""
	eventually(limit, func() bool {
		ended := p.ended()
		p.mu.Lock()
		defer p.mu.Unlock()
		for p.heard < len(p.said) {
			line := p.said[p.heard]
			p.heard++
			if strings.HasPrefix(line, prefix) {
				found = line
				return true
			}
		}
		return ended
	})
	return found
}

// last returns the last line that the app said and that starts with prefix, or
// "" if there is none.
func (p *program) last(prefix string) string {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, said := range slices.Backward(p.said) {
		if strings.HasPrefix(said, prefix) {
			return said
		}
	}
	return ""
}

// count says how many lines that start with prefix the app said.
func (p *program) count(prefix string) int {
	p.mu.Lock()
	defer p.mu.Unlock()
	n := 0
	for _, said := range p.said {
		if strings.HasPrefix(said, prefix) {
			n++
		}
	}
	return n
}

// stop ends the app, if there is one, and waits until its window is gone.
func (r *run) stop() {
	if r.app == nil {
		return
	}
	r.app.cmd.Process.Kill()
	<-r.app.done
	r.app = nil
	eventually(reactTime, func() bool { return r.screen.window() == 0 })
}

// see waits until check accepts what the window shows. If it never does, see
// returns the last complaint.
func (r *run) see(limit time.Duration, check func(*picture) error) (*picture, error) {
	var last *picture
	var complaint error
	eventually(limit, func() bool {
		if r.app.ended() {
			complaint = errors.New("the app ended" + r.app.how())
			return true
		}
		p, err := r.screen.picture(r.app.window)
		if err != nil {
			complaint = fmt.Errorf("could not read the window's pixels: %v", err)
			return false
		}
		last, complaint = p, check(p)
		return complaint == nil
	})
	return last, complaint
}

// click clicks somewhere in the window.
func (r *run) click(button byte) {
	r.screen.moveMouse(40+r.rand.Intn(300), 40+r.rand.Intn(300))
	r.screen.press(button)
	r.screen.release(button)
}

// clickAt clicks a point in the window with the left button.
func (r *run) clickAt(at image.Point) {
	r.screen.moveMouse(at.X, at.Y)
	r.screen.press(leftButton)
	r.screen.release(leftButton)
}

// moveTo moves the mouse to a point in the window.
func (r *run) moveTo(at image.Point) { r.screen.moveMouse(at.X, at.Y) }

// savePicture writes what the window shows now into the learner's project.
func (r *run) savePicture(appDir string) {
	if r.app == nil || r.app.window == 0 || r.app.ended() {
		return
	}
	p, err := r.screen.picture(r.app.window)
	if err != nil {
		return
	}
	name := filepath.Join(".recreate", "window.png")
	f, err := os.Create(filepath.Join(appDir, name))
	if err != nil {
		return
	}
	defer f.Close()
	if png.Encode(f, p.image()) == nil {
		r.logf("this is what the window shows now: %s", name)
	}
}
