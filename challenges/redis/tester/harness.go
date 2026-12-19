package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

const defaultPort = 6379

// build runs the project's build.sh once, before any stage.
func build(appDir string) error {
	script := filepath.Join(appDir, "build.sh")
	if _, err := os.Stat(script); err != nil {
		fmt.Println("[build] no build.sh, skipping")
		return nil
	}
	cmd := exec.Command("sh", script)
	cmd.Dir = appDir
	out, err := cmd.CombinedOutput()
	for _, line := range splitLines(out) {
		fmt.Printf("[build] %s\n", line)
	}
	if err != nil {
		return fmt.Errorf("build.sh exited with %v", err)
	}
	fmt.Println("[build] ok")
	return nil
}

func splitLines(b []byte) []string {
	s := strings.TrimRight(string(b), "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

// harness runs the learner's programs for one stage and talks to them.
type harness struct {
	appDir  string
	stage   int
	procs   []*proc
	closers []io.Closer
	mu      sync.Mutex
	// tmp holds directories to remove when the stage ends.
	tmp []string
}

type proc struct {
	name   string
	cmd    *exec.Cmd
	exited chan struct{}
}

func newHarness(appDir string, stage int) *harness {
	return &harness{appDir: appDir, stage: stage}
}

func (h *harness) logf(format string, args ...any) {
	h.mu.Lock()
	defer h.mu.Unlock()
	fmt.Printf("[stage %d] %s\n", h.stage, fmt.Sprintf(format, args...))
}

// portOf returns the value of --port in args, or 6379.
func portOf(args []string) int {
	for i := 0; i+1 < len(args); i++ {
		if args[i] == "--port" {
			if p, err := strconv.Atoi(args[i+1]); err == nil {
				return p
			}
		}
	}
	return defaultPort
}

func addr(port int) string { return fmt.Sprintf("127.0.0.1:%d", port) }

// start runs run.sh with args and waits until the port it should listen on
// (6379, or --port) accepts connections.
func (h *harness) start(args ...string) error {
	return h.startNamed("your program", args...)
}

func (h *harness) startNamed(name string, args ...string) error {
	port := portOf(args)
	shown := make([]string, len(args))
	for i, a := range args {
		if strings.ContainsAny(a, " \t") || a == "" {
			a = strconv.Quote(a)
		}
		shown[i] = a
	}
	h.logf("starting %s: %s", name, strings.TrimSpace("./run.sh "+strings.Join(shown, " ")))
	cmd := exec.Command("sh", append([]string{filepath.Join(h.appDir, "run.sh")}, args...)...)
	cmd.Dir = h.appDir
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	pr, pw := io.Pipe()
	cmd.Stdout = pw
	cmd.Stderr = pw
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("could not start run.sh: %v", err)
	}
	p := &proc{name: name, cmd: cmd, exited: make(chan struct{})}
	h.procs = append(h.procs, p)
	go func() {
		sc := bufio.NewScanner(pr)
		sc.Buffer(make([]byte, 64*1024), 1024*1024)
		for sc.Scan() {
			h.mu.Lock()
			fmt.Printf("[%s] %s\n", name, sc.Text())
			h.mu.Unlock()
		}
		io.Copy(io.Discard, pr)
	}()
	go func() {
		cmd.Wait()
		pw.Close()
		close(p.exited)
	}()

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case <-p.exited:
			return fmt.Errorf("%s exited before it accepted a connection on port %d", name, port)
		default:
		}
		c, err := net.DialTimeout("tcp", addr(port), 200*time.Millisecond)
		if err == nil {
			c.Close()
			return nil
		}
		time.Sleep(50 * time.Millisecond)
	}
	return fmt.Errorf("nothing accepted connections on port %d within 5 seconds", port)
}

// kill stops every program started so far, without warning.
func (h *harness) kill() {
	for _, p := range h.procs {
		if p.cmd.Process != nil {
			syscall.Kill(-p.cmd.Process.Pid, syscall.SIGKILL)
		}
	}
	for _, p := range h.procs {
		select {
		case <-p.exited:
		case <-time.After(3 * time.Second):
		}
	}
	h.procs = nil
	for _, port := range []int{6379, 6380, 6381} {
		waitPortFree(port)
	}
}

// stop ends the stage: closes connections, kills programs, removes temp dirs.
func (h *harness) stop() {
	for _, c := range h.closers {
		c.Close()
	}
	h.closers = nil
	h.kill()
	for _, d := range h.tmp {
		os.RemoveAll(d)
	}
	h.tmp = nil
}

func waitPortFree(port int) {
	for i := 0; i < 30; i++ {
		c, err := net.DialTimeout("tcp", addr(port), 100*time.Millisecond)
		if err != nil {
			return
		}
		c.Close()
		time.Sleep(100 * time.Millisecond)
	}
}

func (h *harness) tempDir() (string, error) {
	d, err := os.MkdirTemp("", "redis-test-")
	if err != nil {
		return "", fmt.Errorf("tester could not create a temp directory: %v", err)
	}
	h.tmp = append(h.tmp, d)
	return d, nil
}

// client is one connection to a server.
type client struct {
	h    *harness
	name string
	conn net.Conn
	r    *countingReader
}

func (h *harness) connect(name string) (*client, error) {
	return h.connectPort(name, defaultPort)
}

func (h *harness) connectPort(name string, port int) (*client, error) {
	c, err := net.DialTimeout("tcp", addr(port), 2*time.Second)
	if err != nil {
		return nil, fmt.Errorf("%s could not connect to port %d: %v", name, port, err)
	}
	h.closers = append(h.closers, c)
	return &client{h: h, name: name, conn: c, r: newReader(c)}, nil
}

// connectN opens n clients named "client 1".."client n".
func (h *harness) connectN(n int) ([]*client, error) {
	var cs []*client
	for i := 1; i <= n; i++ {
		c, err := h.connect(fmt.Sprintf("client %d", i))
		if err != nil {
			return nil, err
		}
		cs = append(cs, c)
	}
	return cs, nil
}

func show(args []string) string {
	parts := make([]string, len(args))
	for i, a := range args {
		if a == "" || strings.ContainsAny(a, " \t\r\n\"") || !isPrintable(a) {
			a = strconv.Quote(a)
		}
		parts[i] = a
	}
	return strings.Join(parts, " ")
}

func isPrintable(s string) bool {
	for _, r := range s {
		if r < 32 || r > 126 {
			return false
		}
	}
	return true
}

// send writes a command without waiting for the reply.
func (c *client) send(args ...string) error {
	c.h.logf("%s: > %s", c.name, show(args))
	c.conn.SetWriteDeadline(time.Now().Add(3 * time.Second))
	if _, err := c.conn.Write(command(args...)); err != nil {
		return fmt.Errorf("%s could not send %s: %v", c.name, show(args), err)
	}
	return nil
}

// recv reads one reply, waiting up to 3 seconds.
func (c *client) recv() (value, error) {
	return c.recvWithin(3 * time.Second)
}

func (c *client) recvWithin(d time.Duration) (value, error) {
	c.conn.SetReadDeadline(time.Now().Add(d))
	v, err := c.r.read()
	if err != nil {
		var ne net.Error
		if errors.As(err, &ne) && ne.Timeout() {
			return v, fmt.Errorf("%s got no reply within %v", c.name, d.Round(time.Millisecond))
		}
		if err == io.EOF {
			return v, fmt.Errorf("%s: the server closed the connection instead of replying", c.name)
		}
		return v, fmt.Errorf("%s could not read the reply: %v", c.name, err)
	}
	c.h.logf("%s: < %s", c.name, v)
	return v, nil
}

// do sends a command and returns its reply.
func (c *client) do(args ...string) (value, error) {
	if err := c.send(args...); err != nil {
		return value{}, err
	}
	return c.recv()
}

// expect sends a command and checks the reply is exactly want.
func (c *client) expect(want value, args ...string) error {
	if err := c.send(args...); err != nil {
		return err
	}
	return c.expectReply(want, args...)
}

// expectReply reads a reply to a command sent earlier and compares it.
func (c *client) expectReply(want value, args ...string) error {
	got, err := c.recv()
	if err != nil {
		return fmt.Errorf("%s: expected %s, but %v", show(args), want, err)
	}
	if !got.equal(want) {
		return fmt.Errorf("%s: expected %s, got %s", show(args), want, got)
	}
	return nil
}

// check sends a command and runs fn on the reply.
func (c *client) check(fn func(v value) error, args ...string) error {
	got, err := c.do(args...)
	if err != nil {
		return fmt.Errorf("%s: %v", show(args), err)
	}
	if err := fn(got); err != nil {
		return fmt.Errorf("%s: %v", show(args), err)
	}
	return nil
}

// expectErr checks the reply is an error that starts with prefix.
func (c *client) expectErr(prefix string, args ...string) error {
	return c.check(func(v value) error {
		if v.kind != '-' {
			return fmt.Errorf("expected an error starting with %q, got %s", prefix, v)
		}
		if !strings.HasPrefix(v.str, prefix) {
			return fmt.Errorf("expected an error starting with %q, got %s", prefix, v)
		}
		return nil
	}, args...)
}

// expectSet checks the reply is an array of bulk strings holding exactly
// these strings, in any order.
func (c *client) expectSet(want []string, args ...string) error {
	return c.check(func(v value) error { return sameSet(v, want) }, args...)
}

func sameSet(v value, want []string) error {
	got, ok := v.asStrings()
	if !ok {
		return fmt.Errorf("expected an array of bulk strings %s (any order), got %s", bulks(want...).short(), v)
	}
	a := append([]string{}, got...)
	b := append([]string{}, want...)
	sort.Strings(a)
	sort.Strings(b)
	if strings.Join(a, "\x00") != strings.Join(b, "\x00") || len(a) != len(b) {
		return fmt.Errorf("expected %s (any order), got %s", bulks(want...).short(), v.short())
	}
	return nil
}

// expectSilence checks that nothing arrives for d, for example while a
// command should still be blocked.
func (c *client) expectSilence(d time.Duration, why string) error {
	c.conn.SetReadDeadline(time.Now().Add(d))
	v, err := c.r.read()
	if err == nil {
		return fmt.Errorf("%s got %s, but expected no reply yet: %s", c.name, v, why)
	}
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		c.h.logf("%s: no reply after %v, as expected", c.name, d)
		return nil
	}
	return fmt.Errorf("%s: %v", c.name, err)
}

func (c *client) close() { c.conn.Close() }
