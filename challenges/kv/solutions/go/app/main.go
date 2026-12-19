// A Redis server: the reference solution for every stage of the challenge.
package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net"
	"os"
	"strings"
	"sync"
	"time"
)

type config struct {
	port           string
	dir            string
	dbfilename     string
	replicaof      string
	appendonly     string
	appenddirname  string
	appendfilename string
	appendfsync    string
}

// server holds everything shared between connections. mu guards all of it.
type server struct {
	mu  sync.Mutex
	cfg config

	db       map[string]*item
	versions map[string]uint64 // bumped on every write, for WATCH
	version  uint64
	changed  chan struct{} // closed and replaced on every write
	blpops   map[string][]*popWaiter

	channels map[string]map[*client]bool
	users    map[string]*user

	replid    string
	offset    int64 // bytes sent to replicas so far
	replicas  []*client
	ackSignal chan struct{}

	aof *aofLog
}

type client struct {
	conn net.Conn
	wmu  sync.Mutex

	authed   bool
	user     string
	inMulti  bool
	queue    [][]string
	watched  map[string]uint64
	subs     map[string]bool
	replica  bool  // this connection is one of our replicas
	ackOff   int64 // the offset it last acknowledged
	internal bool  // commands from our master or the AOF: no replies
}

func (c *client) write(b []byte) {
	if c.conn == nil {
		return
	}
	c.wmu.Lock()
	c.conn.Write(b)
	c.wmu.Unlock()
}

func parseFlags(args []string) config {
	cwd, _ := os.Getwd()
	cfg := config{
		port: "6379", dir: cwd, dbfilename: "dump.rdb",
		appendonly: "no", appenddirname: "appendonlydir", appendfilename: "appendonly.aof", appendfsync: "everysec",
	}
	for i := 0; i+1 < len(args); i += 2 {
		v := args[i+1]
		switch args[i] {
		case "--port":
			cfg.port = v
		case "--dir":
			cfg.dir = v
		case "--dbfilename":
			cfg.dbfilename = v
		case "--replicaof":
			cfg.replicaof = v
		case "--appendonly":
			cfg.appendonly = v
		case "--appenddirname":
			cfg.appenddirname = v
		case "--appendfilename":
			cfg.appendfilename = v
		case "--appendfsync":
			cfg.appendfsync = v
		}
	}
	return cfg
}

func (cfg config) get(name string) (string, bool) {
	switch name {
	case "port":
		return cfg.port, true
	case "dir":
		return cfg.dir, true
	case "dbfilename":
		return cfg.dbfilename, true
	case "appendonly":
		return cfg.appendonly, true
	case "appenddirname":
		return cfg.appenddirname, true
	case "appendfilename":
		return cfg.appendfilename, true
	case "appendfsync":
		return cfg.appendfsync, true
	}
	return "", false
}

func main() {
	s := &server{
		cfg:       parseFlags(os.Args[1:]),
		db:        map[string]*item{},
		versions:  map[string]uint64{},
		changed:   make(chan struct{}),
		blpops:    map[string][]*popWaiter{},
		channels:  map[string]map[*client]bool{},
		users:     map[string]*user{"default": {nopass: true}},
		ackSignal: make(chan struct{}),
	}
	id := make([]byte, 20)
	rand.Read(id)
	s.replid = hex.EncodeToString(id)

	if err := s.loadRDB(); err != nil {
		fmt.Println("could not load the RDB file:", err)
	}
	if s.cfg.appendonly == "yes" {
		if err := s.openAOF(); err != nil {
			fmt.Println("could not open the AOF:", err)
			os.Exit(1)
		}
	}

	l, err := net.Listen("tcp", "0.0.0.0:"+s.cfg.port)
	if err != nil {
		fmt.Println("failed to bind to port", s.cfg.port, err)
		os.Exit(1)
	}
	fmt.Println("listening on port", s.cfg.port)
	if s.cfg.replicaof != "" {
		go s.followMaster()
	}
	for {
		conn, err := l.Accept()
		if err != nil {
			continue
		}
		go s.serve(conn)
	}
}

func (s *server) serve(conn net.Conn) {
	defer conn.Close()
	c := &client{conn: conn, user: "default"}
	s.mu.Lock()
	c.authed = s.users["default"].nopass
	s.mu.Unlock()
	defer s.disconnect(c)
	r := newReader(conn)
	for {
		args, err := r.command()
		if err != nil {
			return
		}
		if len(args) == 0 {
			continue
		}
		if reply := s.handle(c, args); reply != nil {
			c.write(reply)
		}
	}
}

func (s *server) disconnect(c *client) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for ch := range c.subs {
		delete(s.channels[ch], c)
	}
	for i, r := range s.replicas {
		if r == c {
			s.replicas = append(s.replicas[:i], s.replicas[i+1:]...)
			break
		}
	}
}

// handle runs one command from a client and returns the bytes to send back.
// Commands that may wait (BLPOP, XREAD BLOCK, WAIT) run without the lock held.
func (s *server) handle(c *client, args []string) []byte {
	name := strings.ToUpper(args[0])

	if !c.authed && name != "AUTH" {
		return errReply("NOAUTH Authentication required.")
	}
	if c.inMulti {
		switch name {
		case "EXEC", "DISCARD", "MULTI", "WATCH":
		default:
			c.queue = append(c.queue, args)
			return simple("QUEUED")
		}
	}
	if len(c.subs) > 0 {
		switch name {
		case "SUBSCRIBE", "UNSUBSCRIBE", "PSUBSCRIBE", "PUNSUBSCRIBE", "PING", "QUIT", "RESET":
		default:
			return errReply(fmt.Sprintf("ERR Can't execute '%s': only (P|S)SUBSCRIBE / (P|S)UNSUBSCRIBE / PING / QUIT / RESET are allowed in this context", strings.ToLower(name)))
		}
	}

	switch name {
	case "BLPOP":
		return s.blpop(c, args)
	case "XREAD":
		return s.xread(args)
	case "WAIT":
		return s.wait(args)
	case "PSYNC":
		return s.psync(c, args)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	switch name {
	case "MULTI":
		if c.inMulti {
			return errReply("ERR MULTI calls can not be nested")
		}
		c.inMulti, c.queue = true, nil
		return ok
	case "EXEC":
		return s.exec(c)
	case "DISCARD":
		if !c.inMulti {
			return errReply("ERR DISCARD without MULTI")
		}
		c.inMulti, c.queue, c.watched = false, nil, nil
		return ok
	case "WATCH":
		if c.inMulti {
			return errReply("ERR WATCH inside MULTI is not allowed")
		}
		if c.watched == nil {
			c.watched = map[string]uint64{}
		}
		for _, k := range args[1:] {
			c.watched[k] = s.versions[k]
		}
		return ok
	case "UNWATCH":
		c.watched = nil
		return ok
	}
	return s.run(c, args)
}

// exec runs a transaction's queued commands, unless a watched key changed.
func (s *server) exec(c *client) []byte {
	if !c.inMulti {
		return errReply("ERR EXEC without MULTI")
	}
	queue, watched := c.queue, c.watched
	c.inMulti, c.queue, c.watched = false, nil, nil
	for k, v := range watched {
		if s.versions[k] != v {
			return nullArray
		}
	}
	replies := make([][]byte, len(queue))
	for i, args := range queue {
		replies[i] = s.run(c, args)
	}
	return array(replies...)
}

// isWrite lists the commands that change data. They are logged to the AOF
// and sent to replicas.
var isWrite = map[string]bool{
	"SET": true, "INCR": true, "RPUSH": true, "LPUSH": true, "LPOP": true, "XADD": true,
	"ZADD": true, "ZREM": true, "GEOADD": true, "SETBIT": true, "BITOP": true, "DEL": true,
}

// run executes a command with s.mu held. Writes that succeed are sent to
// replicas and the AOF.
func (s *server) run(c *client, args []string) []byte {
	name := strings.ToUpper(args[0])
	reply := s.dispatch(c, name, args)
	if isWrite[name] && (len(reply) == 0 || reply[0] != '-') {
		s.afterWrite(args)
	}
	return reply
}

// afterWrite sends a write to replicas and the AOF. Called with s.mu held.
func (s *server) afterWrite(args []string) {
	enc := encodeCommand(args)
	s.propagate(enc)
	if s.aof != nil {
		s.aof.append(enc)
	}
}

func (s *server) dispatch(c *client, name string, args []string) []byte {
	switch name {
	case "PING":
		if len(c.subs) > 0 {
			msg := ""
			if len(args) > 1 {
				msg = args[1]
			}
			return bulks("pong", msg)
		}
		if len(args) > 1 {
			return bulk(args[1])
		}
		return simple("PONG")
	case "ECHO":
		if len(args) != 2 {
			return errArgs(name)
		}
		return bulk(args[1])
	case "CONFIG":
		if len(args) == 3 && strings.EqualFold(args[1], "GET") {
			if v, found := s.cfg.get(strings.ToLower(args[2])); found {
				return bulks(strings.ToLower(args[2]), v)
			}
			return bulks()
		}
		return errSyntax
	case "INFO":
		return s.info()
	case "REPLCONF":
		return s.replconf(c, args)
	case "ACL":
		return s.acl(c, args)
	case "AUTH":
		return s.auth(c, args)
	case "SUBSCRIBE":
		return s.subscribe(c, args)
	case "UNSUBSCRIBE":
		return s.unsubscribe(c, args)
	case "PUBLISH":
		return s.publish(args)
	}
	if fn, found := dataCommands[name]; found {
		return fn(s, args)
	}
	return errReply(fmt.Sprintf("ERR unknown command '%s'", args[0]))
}

// notify wakes everything waiting for data to change. Called with s.mu held.
func (s *server) notify() {
	close(s.changed)
	s.changed = make(chan struct{})
}

// waitChange releases the lock until data changes or the deadline passes.
// A zero deadline waits forever. It returns false on timeout.
func (s *server) waitChange(deadline time.Time) bool {
	ch := s.changed
	s.mu.Unlock()
	defer s.mu.Lock()
	if deadline.IsZero() {
		<-ch
		return true
	}
	d := time.Until(deadline)
	if d <= 0 {
		return false
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ch:
		return true
	case <-t.C:
		return false
	}
}
