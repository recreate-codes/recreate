package main

import (
	"encoding/hex"
	"errors"
	"fmt"
	"math/rand"
	"net"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// emptyRDB is an RDB file with no keys, as Redis 7.2 writes it.
var emptyRDB, _ = hex.DecodeString("524544495330303131fa0972656469732d76657205372e322e30fa0a72656469732d62697473c040fa056374696d65c26d08bc65fa08757365642d6d656dc2b0c41000fa08616f662d62617365c000fff06e3bfec0ff5aa2")

const replicaPort = 6380

// infoField returns the value of "name:value" in an INFO reply.
func infoField(v value, name string) (string, error) {
	if v.kind != '$' || v.null {
		return "", fmt.Errorf("expected INFO to reply with a bulk string, got %s", v)
	}
	for _, line := range strings.Split(v.str, "\n") {
		line = strings.TrimRight(line, "\r")
		if k, val, ok := strings.Cut(line, ":"); ok && k == name {
			return val, nil
		}
	}
	return "", fmt.Errorf("expected the INFO reply to have a line %s:<value>, got %q", name, v.str)
}

func checkInfo(name, want string) func(value) error {
	return func(v value) error {
		got, err := infoField(v, name)
		if err != nil {
			return err
		}
		if got != want {
			return fmt.Errorf("expected %s:%s, got %s:%s", name, want, name, got)
		}
		return nil
	}
}

func stageCustomPort(h *harness) error {
	port := replicaPort + rand.Intn(2)
	if err := h.start("--port", strconv.Itoa(port)); err != nil {
		return err
	}
	c, err := h.connectPort(fmt.Sprintf("client on port %d", port), port)
	if err != nil {
		return err
	}
	return c.expect(pongv, "PING")
}

func stageInfo(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	return c.check(checkInfo("role", "master"), "INFO", "replication")
}

var replidRe = regexp.MustCompile(`^[0-9a-zA-Z]{40}$`)

func stageReplID(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	return c.check(func(v value) error {
		id, err := infoField(v, "master_replid")
		if err != nil {
			return err
		}
		if !replidRe.MatchString(id) {
			return fmt.Errorf("expected master_replid to be 40 letters and digits, got %q", id)
		}
		return checkInfo("master_repl_offset", "0")(v)
	}, "INFO", "replication")
}

// ---- The tester as a master, the learner's program as a replica ----

type peer struct {
	h    *harness
	name string
	conn net.Conn
	r    *countingReader
	// base is the reader position right after the RDB file.
	base int64
	// fromMaster is set on the tester's replicas, which skip the PING and
	// SELECT a real master sends at any time.
	fromMaster bool
}

func (p *peer) write(b []byte, what string) error {
	p.h.logf("%s: > %s", p.name, what)
	p.conn.SetWriteDeadline(time.Now().Add(3 * time.Second))
	if _, err := p.conn.Write(b); err != nil {
		return fmt.Errorf("%s could not send %s: %v", p.name, what, err)
	}
	return nil
}

func (p *peer) sendCommand(args ...string) error { return p.write(command(args...), show(args)) }

func (p *peer) readWithin(d time.Duration) (value, error) {
	p.conn.SetReadDeadline(time.Now().Add(d))
	v, err := p.r.read()
	if err != nil {
		var ne net.Error
		if errors.As(err, &ne) && ne.Timeout() {
			return v, fmt.Errorf("%s received nothing within %v", p.name, d)
		}
		return v, fmt.Errorf("%s: %v", p.name, err)
	}
	p.h.logf("%s: < %s", p.name, v)
	return v, nil
}

// readCommand reads the next command, skipping PING and SELECT, which a real
// master may send to replicas at any time.
func (p *peer) readCommand() ([]string, error) {
	for {
		v, err := p.readWithin(3 * time.Second)
		if err != nil {
			return nil, err
		}
		ss, ok := v.asStrings()
		if !ok || len(ss) == 0 {
			return nil, fmt.Errorf("%s expected a command (an array of bulk strings), got %s", p.name, v)
		}
		if p.fromMaster && (strings.EqualFold(ss[0], "PING") || strings.EqualFold(ss[0], "SELECT")) {
			continue
		}
		return ss, nil
	}
}

func (p *peer) expectCommand(want ...string) error {
	got, err := p.readCommand()
	if err != nil {
		return fmt.Errorf("expected %s: %v", show(want), err)
	}
	if len(got) != len(want) {
		return fmt.Errorf("%s expected %s, got %s", p.name, show(want), show(got))
	}
	for i := range got {
		if !strings.EqualFold(got[i], want[i]) && (i == 0 || got[i] != want[i]) {
			return fmt.Errorf("%s expected %s, got %s", p.name, show(want), show(got))
		}
	}
	return nil
}

// fakeMaster listens on 6379 and returns the replica's connection.
func fakeMaster(h *harness) (net.Listener, error) {
	l, err := net.Listen("tcp", fmt.Sprintf(":%d", defaultPort))
	if err != nil {
		return nil, fmt.Errorf("tester could not listen on port %d as the master: %v", defaultPort, err)
	}
	h.closers = append(h.closers, l)
	h.logf("master (the tester) is listening on port %d", defaultPort)
	return l, nil
}

func acceptReplica(h *harness, l net.Listener) (*peer, error) {
	type res struct {
		c   net.Conn
		err error
	}
	ch := make(chan res, 1)
	go func() {
		c, err := l.Accept()
		ch <- res{c, err}
	}()
	select {
	case r := <-ch:
		if r.err != nil {
			return nil, r.err
		}
		h.closers = append(h.closers, r.c)
		h.logf("your replica connected to the master")
		return &peer{h: h, name: "master", conn: r.c, r: newReader(r.c)}, nil
	case <-time.After(3 * time.Second):
		return nil, fmt.Errorf("your replica did not connect to the master at localhost:%d within 3 seconds", defaultPort)
	}
}

func startReplica(h *harness) (*peer, error) {
	l, err := fakeMaster(h)
	if err != nil {
		return nil, err
	}
	if err := h.start("--port", strconv.Itoa(replicaPort), "--replicaof", fmt.Sprintf("localhost %d", defaultPort)); err != nil {
		return nil, err
	}
	return acceptReplica(h, l)
}

const (
	stepPing = iota
	stepReplconf
	stepPsync
)

// handshake plays the master's side of the handshake up to and including step.
func (m *peer) handshake(upTo int) error {
	if err := m.expectCommand("PING"); err != nil {
		return err
	}
	if err := m.write([]byte("+PONG\r\n"), "+PONG"); err != nil {
		return err
	}
	if upTo == stepPing {
		return nil
	}
	if err := m.expectCommand("REPLCONF", "listening-port", strconv.Itoa(replicaPort)); err != nil {
		return err
	}
	if err := m.write([]byte("+OK\r\n"), "+OK"); err != nil {
		return err
	}
	capa, err := m.readCommand()
	if err != nil {
		return fmt.Errorf("expected REPLCONF capa psync2: %v", err)
	}
	if len(capa) < 3 || !strings.EqualFold(capa[0], "REPLCONF") || !strings.EqualFold(capa[1], "capa") || !containsCapa(capa, "psync2") {
		return fmt.Errorf("master expected REPLCONF capa psync2, got %s", show(capa))
	}
	if err := m.write([]byte("+OK\r\n"), "+OK"); err != nil {
		return err
	}
	if upTo == stepReplconf {
		return nil
	}
	if err := m.expectCommand("PSYNC", "?", "-1"); err != nil {
		return err
	}
	id := "8371b4fb1155b71f4a04d3e1bc3e18c4a990aeeb"
	if err := m.write([]byte("+FULLRESYNC "+id+" 0\r\n"), "+FULLRESYNC "+id+" 0"); err != nil {
		return err
	}
	if err := m.write(append([]byte(fmt.Sprintf("$%d\r\n", len(emptyRDB))), emptyRDB...), fmt.Sprintf("an empty RDB file (%d bytes)", len(emptyRDB))); err != nil {
		return err
	}
	return nil
}

func containsCapa(args []string, want string) bool {
	for i := 1; i+1 < len(args); i++ {
		if strings.EqualFold(args[i], "capa") && strings.EqualFold(args[i+1], want) {
			return true
		}
	}
	return false
}

func stageInfoReplica(h *harness) error {
	m, err := startReplica(h)
	if err != nil {
		return err
	}
	// Answer whatever the replica sends, so it doesn't matter how far its
	// handshake goes yet.
	go func() {
		for {
			v, err := m.r.read()
			if err != nil {
				return
			}
			switch {
			case v.isCommand("PING"):
				m.conn.Write([]byte("+PONG\r\n"))
			case v.isCommand("REPLCONF"):
				m.conn.Write([]byte("+OK\r\n"))
			case v.isCommand("PSYNC"):
				m.conn.Write([]byte("+FULLRESYNC 8371b4fb1155b71f4a04d3e1bc3e18c4a990aeeb 0\r\n"))
				m.conn.Write(append([]byte(fmt.Sprintf("$%d\r\n", len(emptyRDB))), emptyRDB...))
			}
		}
	}()
	c, err := h.connectPort("client", replicaPort)
	if err != nil {
		return err
	}
	return c.check(checkInfo("role", "slave"), "INFO", "replication")
}

func stageHandshakePing(h *harness) error {
	m, err := startReplica(h)
	if err != nil {
		return err
	}
	return m.handshake(stepPing)
}

func stageHandshakeReplconf(h *harness) error {
	m, err := startReplica(h)
	if err != nil {
		return err
	}
	return m.handshake(stepReplconf)
}

func stageHandshakePsync(h *harness) error {
	m, err := startReplica(h)
	if err != nil {
		return err
	}
	if err := m.handshake(stepPsync); err != nil {
		return err
	}
	c, err := h.connectPort("client", replicaPort)
	if err != nil {
		return err
	}
	return c.expect(pongv, "PING")
}

// syncedReplica starts the learner's program as a replica and completes the
// handshake. Offsets count from the end of the RDB file.
func syncedReplica(h *harness) (*peer, error) {
	m, err := startReplica(h)
	if err != nil {
		return nil, err
	}
	if err := m.handshake(stepPsync); err != nil {
		return nil, err
	}
	return m, nil
}

// expectNoReply checks the replica stays quiet towards the master, apart
// from REPLCONF ACK, which a real replica sends on its own every second.
func (m *peer) expectNoReply(d time.Duration, why string) error {
	deadline := time.Now().Add(d)
	for {
		left := time.Until(deadline)
		if left <= 0 {
			return nil
		}
		m.conn.SetReadDeadline(time.Now().Add(left))
		v, err := m.r.read()
		if err != nil {
			var ne net.Error
			if errors.As(err, &ne) && ne.Timeout() {
				m.h.logf("%s: no reply from the replica, as expected", m.name)
				return nil
			}
			return fmt.Errorf("%s: %v", m.name, err)
		}
		if ss, ok := v.asStrings(); ok && len(ss) == 3 && strings.EqualFold(ss[0], "REPLCONF") && strings.EqualFold(ss[1], "ACK") {
			continue
		}
		return fmt.Errorf("%s received %s, but %s", m.name, v, why)
	}
}

// expectAck sends REPLCONF GETACK * and waits for REPLCONF ACK <want>.
func (m *peer) expectAck(sent *int64, want int64) error {
	getack := command("REPLCONF", "GETACK", "*")
	if err := m.write(getack, "REPLCONF GETACK *"); err != nil {
		return err
	}
	*sent += int64(len(getack))
	deadline := time.Now().Add(2 * time.Second)
	var last []string
	for time.Now().Before(deadline) {
		v, err := m.readWithin(time.Until(deadline))
		if err != nil {
			break
		}
		ss, ok := v.asStrings()
		if !ok || len(ss) != 3 || !strings.EqualFold(ss[0], "REPLCONF") || !strings.EqualFold(ss[1], "ACK") {
			return fmt.Errorf("master expected REPLCONF ACK %d, got %s", want, v)
		}
		last = ss
		if ss[2] == strconv.FormatInt(want, 10) {
			return nil
		}
	}
	if last != nil {
		return fmt.Errorf("master expected REPLCONF ACK %d (the bytes of commands processed before this GETACK), got %s", want, show(last))
	}
	return fmt.Errorf("master expected REPLCONF ACK %d within 2 seconds, got nothing", want)
}

func stageReplicaApplies(h *harness) error {
	m, err := syncedReplica(h)
	if err != nil {
		return err
	}
	a, b, l := key("a"), key("b"), key("list")
	cmds := [][]string{{"SET", a, "123"}, {"SET", b, "456"}, {"RPUSH", l, "x", "y"}, {"SET", a, "789"}}
	var batch []byte
	var shown []string
	for _, c := range cmds {
		batch = append(batch, command(c...)...)
		shown = append(shown, show(c))
	}
	if err := m.write(batch, strings.Join(shown, "; ")); err != nil {
		return err
	}
	if err := m.expectNoReply(300*time.Millisecond, "a replica must not reply to commands from its master"); err != nil {
		return err
	}
	c, err := h.connectPort("client", replicaPort)
	if err != nil {
		return err
	}
	if err := c.expect(bulkv("789"), "GET", a); err != nil {
		return err
	}
	if err := c.expect(bulkv("456"), "GET", b); err != nil {
		return err
	}
	return c.expect(bulks("x", "y"), "LRANGE", l, "0", "-1")
}

func stageAckZero(h *harness) error {
	m, err := syncedReplica(h)
	if err != nil {
		return err
	}
	var sent int64
	return m.expectAck(&sent, 0)
}

func stageAckWrites(h *harness) error {
	m, err := syncedReplica(h)
	if err != nil {
		return err
	}
	var sent int64
	if err := m.expectAck(&sent, 0); err != nil {
		return err
	}
	send := func(args ...string) error {
		b := command(args...)
		sent += int64(len(b))
		return m.write(b, show(args))
	}
	if err := send("PING"); err != nil {
		return err
	}
	if err := m.expectAck(&sent, sent); err != nil {
		return err
	}
	if err := send("SET", key("k"), word()); err != nil {
		return err
	}
	if err := send("SET", key("k"), word()); err != nil {
		return err
	}
	return m.expectAck(&sent, sent)
}

// ---- The learner's program as a master, the tester as replicas ----

// connectReplica connects to the master and runs the replica's side of the
// handshake, up to and including step.
func connectReplica(h *harness, name string, port int, upTo int) (*peer, error) {
	conn, err := net.DialTimeout("tcp", addr(defaultPort), 2*time.Second)
	if err != nil {
		return nil, fmt.Errorf("%s could not connect to the master on port %d: %v", name, defaultPort, err)
	}
	h.closers = append(h.closers, conn)
	r := &peer{h: h, name: name, conn: conn, r: newReader(conn)}
	expect := func(want value, args ...string) error {
		if err := r.sendCommand(args...); err != nil {
			return err
		}
		got, err := r.readWithin(3 * time.Second)
		if err != nil {
			return fmt.Errorf("%s: expected %s, but %v", show(args), want, err)
		}
		if !got.equal(want) {
			return fmt.Errorf("%s: expected %s, got %s", show(args), want, got)
		}
		return nil
	}
	if err := expect(pongv, "PING"); err != nil {
		return nil, err
	}
	if err := expect(okv, "REPLCONF", "listening-port", strconv.Itoa(port)); err != nil {
		return nil, err
	}
	if err := expect(okv, "REPLCONF", "capa", "psync2"); err != nil {
		return nil, err
	}
	if upTo == stepReplconf {
		return r, nil
	}
	if err := r.sendCommand("PSYNC", "?", "-1"); err != nil {
		return nil, err
	}
	v, err := r.readWithin(3 * time.Second)
	if err != nil {
		return nil, fmt.Errorf("PSYNC ? -1: expected +FULLRESYNC <replid> 0, but %v", err)
	}
	parts := strings.Fields(v.str)
	if v.kind != '+' || len(parts) != 3 || parts[0] != "FULLRESYNC" || !replidRe.MatchString(parts[1]) || parts[2] != "0" {
		return nil, fmt.Errorf("PSYNC ? -1: expected a simple string FULLRESYNC <40-character replication ID> 0, got %s", v)
	}
	if upTo == stepPing {
		return r, nil
	}
	r.conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	rdb, err := r.r.readRDB()
	if err != nil {
		return nil, fmt.Errorf("%s expected an RDB file after FULLRESYNC: %v", name, err)
	}
	if len(rdb) < 9 || string(rdb[:5]) != "REDIS" {
		return nil, fmt.Errorf("%s expected the RDB file to start with REDIS and a version, got %q", name, rdb)
	}
	h.logf("%s: < an RDB file of %d bytes", name, len(rdb))
	r.base = r.r.n
	r.fromMaster = true
	return r, nil
}

// stepPing doubles as "stop after FULLRESYNC" on the replica side.
const stepFullresync = stepPing

func stageAcceptReplconf(h *harness) error {
	if err := h.start(); err != nil {
		return err
	}
	_, err := connectReplica(h, "replica", replicaPort, stepReplconf)
	return err
}

func stageAcceptPsync(h *harness) error {
	if err := h.start(); err != nil {
		return err
	}
	_, err := connectReplica(h, "replica", replicaPort, stepFullresync)
	return err
}

func stageSendRDB(h *harness) error {
	if err := h.start(); err != nil {
		return err
	}
	_, err := connectReplica(h, "replica", replicaPort, stepPsync)
	return err
}

func startReplicas(h *harness, n int) ([]*peer, *client, error) {
	if err := h.start(); err != nil {
		return nil, nil, err
	}
	var rs []*peer
	for i := 0; i < n; i++ {
		name := "replica"
		if n > 1 {
			name = fmt.Sprintf("replica %d", i+1)
		}
		r, err := connectReplica(h, name, replicaPort+i, stepPsync)
		if err != nil {
			return nil, nil, err
		}
		rs = append(rs, r)
	}
	c, err := h.connect("client")
	return rs, c, err
}

func propagate(h *harness, n int) error {
	rs, c, err := startReplicas(h, n)
	if err != nil {
		return err
	}
	ks := []string{key("a"), key("b"), key("c")}
	var writes [][]string
	for i, k := range ks {
		w := []string{"SET", k, strconv.Itoa(i + 1)}
		writes = append(writes, w)
		if err := c.expect(okv, w...); err != nil {
			return err
		}
		// Reads are not sent to replicas.
		if err := c.expect(bulkv(strconv.Itoa(i+1)), "GET", k); err != nil {
			return err
		}
	}
	l := []string{"RPUSH", key("list"), "x"}
	writes = append(writes, l)
	if err := c.expect(integer(1), l...); err != nil {
		return err
	}
	for _, r := range rs {
		for _, w := range writes {
			if err := r.expectCommand(w...); err != nil {
				return err
			}
		}
	}
	return nil
}

func stagePropagateOne(h *harness) error  { return propagate(h, 1) }
func stagePropagateMany(h *harness) error { return propagate(h, 3) }

func stageWaitNoReplicas(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	start := time.Now()
	if err := c.expect(integer(0), "WAIT", "0", "60000"); err != nil {
		return err
	}
	if took := time.Since(start); took > time.Second {
		return fmt.Errorf("WAIT 0 should reply at once, but took %v", took.Round(time.Millisecond))
	}
	start = time.Now()
	if err := c.expect(integer(0), "WAIT", "1", "300"); err != nil {
		return err
	}
	if took := time.Since(start); took < 250*time.Millisecond {
		return fmt.Errorf("WAIT 1 300 with no replicas should wait out its 300 ms timeout, but replied after %v", took.Round(time.Millisecond))
	}
	return nil
}

func stageWaitNoWrites(h *harness) error {
	n := 2 + rand.Intn(3)
	_, c, err := startReplicas(h, n)
	if err != nil {
		return err
	}
	for _, want := range []string{strconv.Itoa(n), "1"} {
		start := time.Now()
		if err := c.expect(integer(int64(n)), "WAIT", want, "2000"); err != nil {
			return err
		}
		if took := time.Since(start); took > time.Second {
			return fmt.Errorf("with no writes every replica is up to date, so WAIT should reply at once, but it took %v", took.Round(time.Millisecond))
		}
	}
	return nil
}

func (r *peer) ack() error {
	off := r.r.n - r.base - int64(len(command("REPLCONF", "GETACK", "*")))
	return r.sendCommand("REPLCONF", "ACK", strconv.FormatInt(off, 10))
}

func stageWaitAcks(h *harness) error {
	rs, c, err := startReplicas(h, 3)
	if err != nil {
		return err
	}
	round := func(set []string, wait []string, acks int) error {
		if err := c.expect(okv, set...); err != nil {
			return err
		}
		if err := c.send(wait...); err != nil {
			return err
		}
		for i, r := range rs {
			if err := r.expectCommand(set...); err != nil {
				return err
			}
			if err := r.expectCommand("REPLCONF", "GETACK", "*"); err != nil {
				return err
			}
			if i < acks {
				if err := r.ack(); err != nil {
					return err
				}
			} else {
				h.logf("%s: does not send an ACK", r.name)
			}
		}
		return nil
	}
	start := time.Now()
	if err := round([]string{"SET", key("a"), "1"}, []string{"WAIT", "1", "2000"}, 1); err != nil {
		return err
	}
	if err := c.expectReply(integer(1), "WAIT", "1", "2000"); err != nil {
		return err
	}
	if took := time.Since(start); took > 1500*time.Millisecond {
		return fmt.Errorf("WAIT 1 should reply as soon as one replica acknowledges, but took %v", took.Round(time.Millisecond))
	}
	start = time.Now()
	if err := round([]string{"SET", key("b"), "2"}, []string{"WAIT", "3", "500"}, 2); err != nil {
		return err
	}
	if err := c.expectReply(integer(2), "WAIT", "3", "500"); err != nil {
		return err
	}
	if took := time.Since(start); took < 450*time.Millisecond {
		return fmt.Errorf("only 2 of 3 replicas acknowledged, so WAIT 3 500 should wait out its timeout, but replied after %v", took.Round(time.Millisecond))
	}
	return nil
}
