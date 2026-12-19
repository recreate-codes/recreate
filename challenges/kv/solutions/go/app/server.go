package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// ---- Pub/Sub ----

func (s *server) subscribe(c *client, args []string) []byte {
	if c.subs == nil {
		c.subs = map[string]bool{}
	}
	var out []byte
	for _, ch := range args[1:] {
		c.subs[ch] = true
		if s.channels[ch] == nil {
			s.channels[ch] = map[*client]bool{}
		}
		s.channels[ch][c] = true
		out = append(out, array(bulk("subscribe"), bulk(ch), integer(int64(len(c.subs))))...)
	}
	return out
}

func (s *server) unsubscribe(c *client, args []string) []byte {
	chs := args[1:]
	if len(chs) == 0 {
		for ch := range c.subs {
			chs = append(chs, ch)
		}
	}
	var out []byte
	for _, ch := range chs {
		delete(c.subs, ch)
		delete(s.channels[ch], c)
		out = append(out, array(bulk("unsubscribe"), bulk(ch), integer(int64(len(c.subs))))...)
	}
	return out
}

func (s *server) publish(args []string) []byte {
	if len(args) != 3 {
		return errArgs(args[0])
	}
	msg := array(bulk("message"), bulk(args[1]), bulk(args[2]))
	for c := range s.channels[args[1]] {
		c.write(msg)
	}
	return integer(int64(len(s.channels[args[1]])))
}

// ---- Authentication ----

type user struct {
	nopass    bool
	passwords []string // SHA-256, hex
}

func (s *server) acl(c *client, args []string) []byte {
	if len(args) < 2 {
		return errArgs(args[0])
	}
	switch strings.ToUpper(args[1]) {
	case "WHOAMI":
		return bulk(c.user)
	case "GETUSER":
		if len(args) != 3 {
			return errArgs("acl|getuser")
		}
		u := s.users[args[2]]
		if u == nil {
			return nullBulk
		}
		flags := []string{}
		if u.nopass {
			flags = append(flags, "nopass")
		}
		return array(bulk("flags"), bulks(flags...), bulk("passwords"), bulks(u.passwords...))
	case "SETUSER":
		if len(args) < 3 {
			return errArgs("acl|setuser")
		}
		u := s.users[args[2]]
		if u == nil {
			u = &user{}
			s.users[args[2]] = u
		}
		for _, rule := range args[3:] {
			switch {
			case strings.HasPrefix(rule, ">"):
				sum := sha256.Sum256([]byte(rule[1:]))
				u.passwords = append(u.passwords, hex.EncodeToString(sum[:]))
				u.nopass = false
			case rule == "nopass":
				u.nopass, u.passwords = true, nil
			}
		}
		return ok
	}
	return errSyntax
}

func (s *server) auth(c *client, args []string) []byte {
	name, pass := "default", ""
	switch len(args) {
	case 2:
		pass = args[1]
	case 3:
		name, pass = args[1], args[2]
	default:
		return errArgs(args[0])
	}
	u := s.users[name]
	if u != nil {
		sum := sha256.Sum256([]byte(pass))
		h := hex.EncodeToString(sum[:])
		valid := u.nopass
		for _, p := range u.passwords {
			valid = valid || p == h
		}
		if valid {
			c.authed, c.user = true, name
			return ok
		}
	}
	return errReply("WRONGPASS invalid username-password pair or user is disabled.")
}

// ---- Replication: master side ----

func (s *server) info() []byte {
	role := "master"
	if s.cfg.replicaof != "" {
		role = "slave"
	}
	return bulk(fmt.Sprintf("# Replication\r\nrole:%s\r\nconnected_slaves:%d\r\nmaster_replid:%s\r\nmaster_repl_offset:%d\r\n",
		role, len(s.replicas), s.replid, s.offset))
}

func (s *server) replconf(c *client, args []string) []byte {
	if len(args) >= 3 && strings.EqualFold(args[1], "ACK") {
		if n, err := strconv.ParseInt(args[2], 10, 64); err == nil {
			c.ackOff = n
			close(s.ackSignal)
			s.ackSignal = make(chan struct{})
		}
		return nil // ACKs get no reply
	}
	return ok
}

func (s *server) psync(c *client, args []string) []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	c.write(simple(fmt.Sprintf("FULLRESYNC %s %d", s.replid, s.offset)))
	rdb := emptyRDB()
	c.write(append([]byte(fmt.Sprintf("$%d\r\n", len(rdb))), rdb...))
	c.replica = true
	c.ackOff = s.offset
	s.replicas = append(s.replicas, c)
	return nil
}

// propagate sends an encoded command to every replica. Called with s.mu held.
func (s *server) propagate(enc []byte) {
	if len(s.replicas) == 0 {
		return
	}
	for _, r := range s.replicas {
		r.write(enc)
	}
	s.offset += int64(len(enc))
}

// wait handles WAIT numreplicas timeout-ms.
func (s *server) wait(args []string) []byte {
	if len(args) != 3 {
		return errArgs(args[0])
	}
	want, err1 := strconv.Atoi(args[1])
	ms, err2 := strconv.Atoi(args[2])
	if err1 != nil || err2 != nil {
		return errNotInt
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	target := s.offset
	acked := func() int {
		n := 0
		for _, r := range s.replicas {
			if r.ackOff >= target {
				n++
			}
		}
		return n
	}
	if n := acked(); n >= want {
		return integer(int64(n))
	}
	if target > 0 {
		s.propagate(encodeCommand([]string{"REPLCONF", "GETACK", "*"}))
	}
	var deadline <-chan time.Time
	if ms > 0 {
		t := time.NewTimer(time.Duration(ms) * time.Millisecond)
		defer t.Stop()
		deadline = t.C
	}
	for {
		sig := s.ackSignal
		s.mu.Unlock()
		select {
		case <-sig:
			s.mu.Lock()
			if n := acked(); n >= want {
				return integer(int64(n))
			}
		case <-deadline:
			s.mu.Lock()
			return integer(int64(acked()))
		}
	}
}

// ---- Replication: replica side ----

// followMaster connects to the master, runs the handshake, loads its RDB and
// then applies the commands it sends.
func (s *server) followMaster() {
	host, port, _ := strings.Cut(s.cfg.replicaof, " ")
	conn, err := net.Dial("tcp", net.JoinHostPort(host, port))
	if err != nil {
		fmt.Println("could not reach the master:", err)
		return
	}
	r := newReader(conn)
	steps := [][]string{
		{"PING"},
		{"REPLCONF", "listening-port", s.cfg.port},
		{"REPLCONF", "capa", "psync2"},
		{"PSYNC", "?", "-1"},
	}
	for _, step := range steps {
		conn.Write(encodeCommand(step))
		if _, err := r.reply(); err != nil {
			fmt.Println("handshake failed:", err)
			return
		}
	}
	rdb, err := r.rdb()
	if err != nil {
		fmt.Println("could not read the RDB from the master:", err)
		return
	}
	s.mu.Lock()
	s.loadRDBBytes(rdb)
	s.mu.Unlock()

	master := &client{authed: true, user: "default", internal: true}
	start := r.n
	for {
		before := r.n
		args, err := r.command()
		if err != nil {
			return
		}
		if len(args) >= 2 && strings.EqualFold(args[0], "REPLCONF") && strings.EqualFold(args[1], "GETACK") {
			conn.Write(encodeCommand([]string{"REPLCONF", "ACK", strconv.FormatInt(before-start, 10)}))
			continue
		}
		s.handle(master, args)
	}
}

// ---- RDB files ----

func emptyRDB() []byte {
	b, _ := hex.DecodeString("524544495330303131fa0972656469732d76657205372e322e30fa0a72656469732d62697473c040fa056374696d65c26d08bc65fa08757365642d6d656dc2b0c41000fa08616f662d62617365c000fff06e3bfec0ff5aa2")
	return b
}

func (s *server) loadRDB() error {
	data, err := os.ReadFile(filepath.Join(s.cfg.dir, s.cfg.dbfilename))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.loadRDBBytes(data)
}

// loadRDBBytes reads string keys from an RDB file. Called with s.mu held.
func (s *server) loadRDBBytes(data []byte) error {
	r := bufio.NewReader(bytes.NewReader(data))
	header := make([]byte, 9)
	if _, err := io.ReadFull(r, header); err != nil || string(header[:5]) != "REDIS" {
		return fmt.Errorf("not an RDB file")
	}
	var expireAt time.Time
	for {
		op, err := r.ReadByte()
		if err != nil {
			return err
		}
		switch op {
		case 0xFF:
			return nil
		case 0xFA: // aux field
			if _, err := rdbString(r); err != nil {
				return err
			}
			if _, err := rdbString(r); err != nil {
				return err
			}
		case 0xFE: // select db
			if _, _, err := rdbLength(r); err != nil {
				return err
			}
		case 0xFB: // hash table sizes
			rdbLength(r)
			rdbLength(r)
		case 0xFC:
			var ms uint64
			binary.Read(r, binary.LittleEndian, &ms)
			expireAt = time.UnixMilli(int64(ms))
		case 0xFD:
			var sec uint32
			binary.Read(r, binary.LittleEndian, &sec)
			expireAt = time.Unix(int64(sec), 0)
		case 0x00: // string value
			k, err := rdbString(r)
			if err != nil {
				return err
			}
			v, err := rdbString(r)
			if err != nil {
				return err
			}
			if expireAt.IsZero() || time.Now().Before(expireAt) {
				s.db[k] = &item{kind: "string", str: v, expireAt: expireAt}
			}
			expireAt = time.Time{}
		default:
			return fmt.Errorf("unsupported RDB value type %#x", op)
		}
	}
}

// rdbLength reads a length. special is set for the C0-C3 string encodings.
func rdbLength(r *bufio.Reader) (n int, special bool, err error) {
	b, err := r.ReadByte()
	if err != nil {
		return 0, false, err
	}
	switch b >> 6 {
	case 0:
		return int(b & 0x3F), false, nil
	case 1:
		b2, err := r.ReadByte()
		return int(b&0x3F)<<8 | int(b2), false, err
	case 2:
		var n32 uint32
		err := binary.Read(r, binary.BigEndian, &n32)
		return int(n32), false, err
	}
	return int(b & 0x3F), true, nil
}

func rdbString(r *bufio.Reader) (string, error) {
	n, special, err := rdbLength(r)
	if err != nil {
		return "", err
	}
	if special {
		switch n {
		case 0:
			b, err := r.ReadByte()
			return strconv.Itoa(int(int8(b))), err
		case 1:
			var v int16
			err := binary.Read(r, binary.LittleEndian, &v)
			return strconv.Itoa(int(v)), err
		case 2:
			var v int32
			err := binary.Read(r, binary.LittleEndian, &v)
			return strconv.Itoa(int(v)), err
		}
		return "", fmt.Errorf("compressed strings are not supported")
	}
	buf := make([]byte, n)
	_, err = io.ReadFull(r, buf)
	return string(buf), err
}

// ---- AOF ----

type aofLog struct {
	f      *os.File
	always bool
}

func (a *aofLog) append(enc []byte) {
	a.f.Write(enc)
	if a.always {
		a.f.Sync()
	}
}

// openAOF creates or reads the append-only directory, file and manifest,
// replays what's there, and opens the file for new writes.
func (s *server) openAOF() error {
	dir := filepath.Join(s.cfg.dir, s.cfg.appenddirname)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	manifest := filepath.Join(dir, s.cfg.appendfilename+".manifest")
	incr := s.cfg.appendfilename + ".1.incr.aof"
	if data, err := os.ReadFile(manifest); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			f := strings.Fields(line)
			if len(f) >= 6 && f[0] == "file" && f[4] == "type" && f[5] == "i" {
				incr = f[1]
			}
		}
	} else {
		if err := os.WriteFile(manifest, []byte("file "+incr+" seq 1 type i\n"), 0o644); err != nil {
			return err
		}
	}
	path := filepath.Join(dir, incr)
	if data, err := os.ReadFile(path); err == nil {
		s.replay(data)
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	s.aof = &aofLog{f: f, always: s.cfg.appendfsync == "always"}
	return nil
}

func (s *server) replay(data []byte) {
	r := newReader(bytes.NewReader(data))
	c := &client{authed: true, user: "default", internal: true}
	for {
		args, err := r.command()
		if err != nil || len(args) == 0 {
			return
		}
		s.mu.Lock()
		s.dispatch(c, strings.ToUpper(args[0]), args)
		s.mu.Unlock()
	}
}
