package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

const addr = "127.0.0.1:6379"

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

// harness starts and stops the learner's program and talks to it.
type harness struct {
	appDir string
	stage  int
	cmd    *exec.Cmd
	exited chan struct{}
	conns  []net.Conn
	mu     sync.Mutex
}

func newHarness(appDir string, stage int) *harness {
	return &harness{appDir: appDir, stage: stage}
}

func (h *harness) logf(format string, args ...any) {
	h.mu.Lock()
	defer h.mu.Unlock()
	fmt.Printf("[stage %d] %s\n", h.stage, fmt.Sprintf(format, args...))
}

// start runs run.sh with the given arguments and waits until port 6379 accepts
// connections. It fails if the program exits or nothing listens within 5s.
func (h *harness) start(args ...string) error {
	h.logf("starting your program with %s", strings.TrimSpace("./run.sh "+strings.Join(args, " ")))
	cmd := exec.Command("sh", append([]string{filepath.Join(h.appDir, "run.sh")}, args...)...)
	cmd.Dir = h.appDir
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	pr, pw := io.Pipe()
	cmd.Stdout = pw
	cmd.Stderr = pw
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("could not start run.sh: %v", err)
	}
	h.cmd = cmd
	h.exited = make(chan struct{})
	go func() {
		sc := bufio.NewScanner(pr)
		for sc.Scan() {
			h.mu.Lock()
			fmt.Printf("[your program] %s\n", sc.Text())
			h.mu.Unlock()
		}
	}()
	go func() {
		cmd.Wait()
		pw.Close()
		close(h.exited)
	}()

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case <-h.exited:
			return fmt.Errorf("your program exited before it accepted a connection on port 6379")
		default:
		}
		c, err := net.DialTimeout("tcp", addr, 200*time.Millisecond)
		if err == nil {
			c.Close()
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return fmt.Errorf("nothing accepted connections on port 6379 within 5 seconds")
}

// stop kills the program and its children, and closes open connections.
func (h *harness) stop() {
	for _, c := range h.conns {
		c.Close()
	}
	h.conns = nil
	if h.cmd == nil || h.cmd.Process == nil {
		return
	}
	syscall.Kill(-h.cmd.Process.Pid, syscall.SIGKILL)
	select {
	case <-h.exited:
	case <-time.After(3 * time.Second):
	}
	h.cmd = nil
	// Give the kernel a moment to release the port before the next start.
	waitPortFree()
}

func waitPortFree() {
	for i := 0; i < 30; i++ {
		c, err := net.DialTimeout("tcp", addr, 100*time.Millisecond)
		if err != nil {
			return
		}
		c.Close()
		time.Sleep(100 * time.Millisecond)
	}
}

// client is one connection to the learner's server.
type client struct {
	h    *harness
	name string
	conn net.Conn
	r    *bufio.Reader
}

func (h *harness) connect(name string) (*client, error) {
	c, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		return nil, fmt.Errorf("%s could not connect to port 6379: %v", name, err)
	}
	h.conns = append(h.conns, c)
	return &client{h: h, name: name, conn: c, r: bufio.NewReader(c)}, nil
}

// encode turns a command into a RESP array of bulk strings.
func encode(args ...string) []byte {
	var b bytes.Buffer
	fmt.Fprintf(&b, "*%d\r\n", len(args))
	for _, a := range args {
		fmt.Fprintf(&b, "$%d\r\n%s\r\n", len(a), a)
	}
	return b.Bytes()
}

// send writes a command and checks that the reply is exactly want.
func (c *client) send(want string, args ...string) error {
	c.h.logf("%s sends %s", c.name, strings.Join(args, " "))
	c.conn.SetDeadline(time.Now().Add(3 * time.Second))
	if _, err := c.conn.Write(encode(args...)); err != nil {
		return fmt.Errorf("could not send %s: %v", strings.Join(args, " "), err)
	}
	got, err := readReply(c.r)
	if err != nil {
		if len(got) > 0 {
			return fmt.Errorf("expected %s, got %s and then: %v", quote(want), quote(got), err)
		}
		return fmt.Errorf("expected %s, but reading the reply failed: %v", quote(want), err)
	}
	if got != want {
		return fmt.Errorf("expected %s, got %s", quote(want), quote(got))
	}
	c.h.logf("%s received %s", c.name, quote(got))
	return nil
}

// readReply reads one RESP reply of the kinds this challenge uses:
// simple strings, errors, integers and bulk strings.
func readReply(r *bufio.Reader) (string, error) {
	line, err := r.ReadString('\n')
	if err != nil {
		return line, err
	}
	if !strings.HasSuffix(line, "\r\n") || len(line) < 3 {
		return line, fmt.Errorf("each reply line must end with \\r\\n")
	}
	switch line[0] {
	case '+', '-', ':':
		return line, nil
	case '$':
		var n int
		if _, err := fmt.Sscanf(line, "$%d\r\n", &n); err != nil {
			return line, fmt.Errorf("bad bulk string length in %s", quote(line))
		}
		if n < 0 {
			return line, nil
		}
		body := make([]byte, n+2)
		if _, err := io.ReadFull(r, body); err != nil {
			return line + string(body), err
		}
		return line + string(body), nil
	default:
		return line, fmt.Errorf("a reply must start with +, -, :, or $")
	}
}

func quote(s string) string {
	return fmt.Sprintf("%q", s)
}

func bulk(s string) string {
	return fmt.Sprintf("$%d\r\n%s\r\n", len(s), s)
}

const (
	pong = "+PONG\r\n"
	ok   = "+OK\r\n"
	null = "$-1\r\n"
)
