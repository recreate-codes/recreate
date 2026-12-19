package main

import (
	"path"
	"sort"
	"strconv"
	"strings"
	"time"
)

type item struct {
	kind     string // string, list, stream, zset
	str      string
	list     []string
	stream   *stream
	zset     map[string]float64
	expireAt time.Time
}

// get returns a live key, deleting it if it has expired. Called with s.mu held.
func (s *server) get(k string) *item {
	it := s.db[k]
	if it == nil {
		return nil
	}
	if !it.expireAt.IsZero() && time.Now().After(it.expireAt) {
		delete(s.db, k)
		return nil
	}
	return it
}

// touch records a write to k, for WATCH and for blocked readers.
func (s *server) touch(k string) {
	s.version++
	s.versions[k] = s.version
	s.notify()
}

// typed returns the key if it holds kind, nil if it's missing, or an error.
func (s *server) typed(k, kind string) (*item, []byte) {
	it := s.get(k)
	if it != nil && it.kind != kind {
		return nil, errWrongType
	}
	return it, nil
}

type command func(s *server, args []string) []byte

var dataCommands map[string]command

func init() {
	dataCommands = map[string]command{
		"SET": cmdSet, "GET": cmdGet, "DEL": cmdDel, "INCR": cmdIncr, "KEYS": cmdKeys, "TYPE": cmdType,
		"RPUSH": cmdPush, "LPUSH": cmdPush, "LRANGE": cmdLrange, "LLEN": cmdLlen, "LPOP": cmdLpop,
		"XADD": cmdXadd, "XRANGE": cmdXrange,
		"ZADD": cmdZadd, "ZRANK": cmdZrank, "ZRANGE": cmdZrange, "ZCARD": cmdZcard, "ZSCORE": cmdZscore, "ZREM": cmdZrem,
		"GEOADD": cmdGeoadd, "GEOPOS": cmdGeopos, "GEODIST": cmdGeodist, "GEOSEARCH": cmdGeosearch,
		"SETBIT": cmdSetbit, "GETBIT": cmdGetbit, "STRLEN": cmdStrlen, "BITCOUNT": cmdBitcount, "BITOP": cmdBitop,
	}
}

// ---- Strings ----

func cmdSet(s *server, args []string) []byte {
	if len(args) < 3 {
		return errArgs(args[0])
	}
	it := &item{kind: "string", str: args[2]}
	for i := 3; i < len(args); i++ {
		opt := strings.ToUpper(args[i])
		if (opt == "PX" || opt == "EX") && i+1 < len(args) {
			n, err := strconv.ParseInt(args[i+1], 10, 64)
			if err != nil || n <= 0 {
				return errNotInt
			}
			unit := time.Millisecond
			if opt == "EX" {
				unit = time.Second
			}
			it.expireAt = time.Now().Add(time.Duration(n) * unit)
			i++
		} else {
			return errSyntax
		}
	}
	s.db[args[1]] = it
	s.touch(args[1])
	return ok
}

func cmdGet(s *server, args []string) []byte {
	if len(args) != 2 {
		return errArgs(args[0])
	}
	it, e := s.typed(args[1], "string")
	if e != nil {
		return e
	}
	if it == nil {
		return nullBulk
	}
	return bulk(it.str)
}

func cmdDel(s *server, args []string) []byte {
	n := 0
	for _, k := range args[1:] {
		if s.get(k) != nil {
			delete(s.db, k)
			s.touch(k)
			n++
		}
	}
	return integer(int64(n))
}

func cmdIncr(s *server, args []string) []byte {
	if len(args) != 2 {
		return errArgs(args[0])
	}
	it, e := s.typed(args[1], "string")
	if e != nil {
		return e
	}
	var n int64
	if it != nil {
		var err error
		if n, err = strconv.ParseInt(it.str, 10, 64); err != nil {
			return errNotInt
		}
	} else {
		it = &item{kind: "string"}
		s.db[args[1]] = it
	}
	n++
	it.str = strconv.FormatInt(n, 10)
	s.touch(args[1])
	return integer(n)
}

func cmdKeys(s *server, args []string) []byte {
	if len(args) != 2 {
		return errArgs(args[0])
	}
	var keys []string
	for k := range s.db {
		if s.get(k) == nil {
			continue
		}
		if matched, _ := path.Match(args[1], k); matched {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	return bulks(keys...)
}

func cmdType(s *server, args []string) []byte {
	if len(args) != 2 {
		return errArgs(args[0])
	}
	it := s.get(args[1])
	if it == nil {
		return simple("none")
	}
	return simple(it.kind)
}

// ---- Lists ----

// popWaiter is a client blocked in BLPOP.
type popWaiter struct {
	keys []string
	got  chan [2]string // key, element
	done bool
}

func cmdPush(s *server, args []string) []byte {
	if len(args) < 3 {
		return errArgs(args[0])
	}
	k := args[1]
	it, e := s.typed(k, "list")
	if e != nil {
		return e
	}
	if it == nil {
		it = &item{kind: "list"}
		s.db[k] = it
	}
	for _, v := range args[2:] {
		if strings.EqualFold(args[0], "LPUSH") {
			it.list = append([]string{v}, it.list...)
		} else {
			it.list = append(it.list, v)
		}
	}
	n := len(it.list)
	s.touch(k)
	s.serveWaiters(k, it)
	return integer(int64(n))
}

// serveWaiters hands elements to blocked BLPOP clients, longest-waiting first.
func (s *server) serveWaiters(k string, it *item) {
	for len(it.list) > 0 && len(s.blpops[k]) > 0 {
		w := s.blpops[k][0]
		s.blpops[k] = s.blpops[k][1:]
		if w.done {
			continue
		}
		w.done = true
		w.got <- [2]string{k, it.list[0]}
		it.list = it.list[1:]
		s.afterWrite([]string{"LPOP", k})
	}
	if len(it.list) == 0 {
		delete(s.db, k)
	}
}

// listRange turns LRANGE-style start and stop into slice bounds.
func listRange(n int, startArg, stopArg string) (int, int, bool) {
	start, err1 := strconv.Atoi(startArg)
	stop, err2 := strconv.Atoi(stopArg)
	if err1 != nil || err2 != nil {
		return 0, 0, false
	}
	if start < 0 {
		start += n
	}
	if stop < 0 {
		stop += n
	}
	if start < 0 {
		start = 0
	}
	if stop >= n {
		stop = n - 1
	}
	if start > stop {
		return 0, 0, true
	}
	return start, stop + 1, true
}

func cmdLrange(s *server, args []string) []byte {
	if len(args) != 4 {
		return errArgs(args[0])
	}
	it, e := s.typed(args[1], "list")
	if e != nil {
		return e
	}
	if it == nil {
		return bulks()
	}
	a, b, valid := listRange(len(it.list), args[2], args[3])
	if !valid {
		return errNotInt
	}
	return bulks(it.list[a:b]...)
}

func cmdLlen(s *server, args []string) []byte {
	it, e := s.typed(args[1], "list")
	if e != nil {
		return e
	}
	if it == nil {
		return integer(0)
	}
	return integer(int64(len(it.list)))
}

func cmdLpop(s *server, args []string) []byte {
	if len(args) < 2 || len(args) > 3 {
		return errArgs(args[0])
	}
	it, e := s.typed(args[1], "list")
	if e != nil {
		return e
	}
	count := 1
	if len(args) == 3 {
		n, err := strconv.Atoi(args[2])
		if err != nil || n < 0 {
			return errReply("ERR value is out of range, must be positive")
		}
		count = n
	}
	if it == nil {
		if len(args) == 3 {
			return nullArray
		}
		return nullBulk
	}
	if count > len(it.list) {
		count = len(it.list)
	}
	popped := it.list[:count]
	it.list = it.list[count:]
	if len(it.list) == 0 {
		delete(s.db, args[1])
	}
	s.touch(args[1])
	if len(args) == 3 {
		return bulks(popped...)
	}
	return bulk(popped[0])
}

// blpop pops from the first non-empty list, or waits for one.
func (s *server) blpop(c *client, args []string) []byte {
	if len(args) < 3 {
		return errArgs(args[0])
	}
	keys := args[1 : len(args)-1]
	secs, err := strconv.ParseFloat(args[len(args)-1], 64)
	if err != nil || secs < 0 {
		return errReply("ERR timeout is not a float or out of range")
	}
	s.mu.Lock()
	for _, k := range keys {
		it, e := s.typed(k, "list")
		if e != nil {
			s.mu.Unlock()
			return e
		}
		if it != nil && len(it.list) > 0 {
			v := it.list[0]
			s.run(c, []string{"LPOP", k})
			s.mu.Unlock()
			return bulks(k, v)
		}
	}
	if c.inMulti || c.internal {
		s.mu.Unlock()
		return nullArray
	}
	w := &popWaiter{keys: keys, got: make(chan [2]string, 1)}
	for _, k := range keys {
		s.blpops[k] = append(s.blpops[k], w)
	}
	s.mu.Unlock()

	var timeout <-chan time.Time
	if secs > 0 {
		t := time.NewTimer(time.Duration(secs * float64(time.Second)))
		defer t.Stop()
		timeout = t.C
	}
	select {
	case got := <-w.got:
		return bulks(got[0], got[1])
	case <-timeout:
		s.mu.Lock()
		defer s.mu.Unlock()
		if w.done {
			got := <-w.got
			return bulks(got[0], got[1])
		}
		w.done = true
		return nullArray
	}
}
