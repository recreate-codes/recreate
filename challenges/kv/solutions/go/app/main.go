// Reference solution for the key-value challenge. Passes all 8 stages.
// Used by CI to check the tester. Not shipped to learners.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

type entry struct {
	value   string
	expires time.Time
}

var (
	mu    sync.Mutex
	store = map[string]entry{}
	logf  *os.File
)

func readCommand(r *bufio.Reader) ([]string, error) {
	line, err := r.ReadString('\n')
	if err != nil {
		return nil, err
	}
	n, err := strconv.Atoi(strings.TrimSpace(line[1:]))
	if err != nil {
		return nil, err
	}
	args := make([]string, n)
	for i := range args {
		l, err := r.ReadString('\n')
		if err != nil {
			return nil, err
		}
		size, _ := strconv.Atoi(strings.TrimSpace(l[1:]))
		buf := make([]byte, size+2)
		if _, err := io.ReadFull(r, buf); err != nil {
			return nil, err
		}
		args[i] = string(buf[:size])
	}
	return args, nil
}

func bulk(v string, found bool) string {
	if !found {
		return "$-1\r\n"
	}
	return fmt.Sprintf("$%d\r\n%s\r\n", len(v), v)
}

func set(args []string) {
	e := entry{value: args[2]}
	if len(args) >= 5 && strings.EqualFold(args[3], "PX") {
		ms, _ := strconv.Atoi(args[4])
		e.expires = time.Now().Add(time.Duration(ms) * time.Millisecond)
	}
	store[args[1]] = e
}

func handle(c net.Conn) {
	defer c.Close()
	r := bufio.NewReader(c)
	for {
		args, err := readCommand(r)
		if err != nil || len(args) == 0 {
			return
		}
		var reply string
		switch strings.ToUpper(args[0]) {
		case "PING":
			reply = "+PONG\r\n"
		case "ECHO":
			reply = bulk(args[1], true)
		case "SET":
			mu.Lock()
			set(args)
			if logf != nil && len(args) == 3 {
				fmt.Fprintf(logf, "%s %s\n", strconv.Quote(args[1]), strconv.Quote(args[2]))
				logf.Sync()
			}
			mu.Unlock()
			reply = "+OK\r\n"
		case "GET":
			mu.Lock()
			e, found := store[args[1]]
			if found && !e.expires.IsZero() && time.Now().After(e.expires) {
				delete(store, args[1])
				found = false
			}
			mu.Unlock()
			reply = bulk(e.value, found)
		default:
			reply = "-ERR unknown command\r\n"
		}
		c.Write([]byte(reply))
	}
}

func main() {
	dir := flag.String("dir", "", "data directory")
	flag.Parse()
	if *dir != "" {
		path := filepath.Join(*dir, "kv.log")
		if f, err := os.Open(path); err == nil {
			sc := bufio.NewScanner(f)
			for sc.Scan() {
				var k, v string
				fmt.Sscanf(sc.Text(), "%q %q", &k, &v)
				set([]string{"SET", k, v})
			}
			f.Close()
		}
		var err error
		logf, err = os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			panic(err)
		}
	}
	ln, err := net.Listen("tcp", "0.0.0.0:6379")
	if err != nil {
		panic(err)
	}
	fmt.Println("listening on 6379")
	for {
		c, err := ln.Accept()
		if err != nil {
			continue
		}
		go handle(c)
	}
}
