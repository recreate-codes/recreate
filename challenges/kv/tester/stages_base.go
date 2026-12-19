package main

import (
	"fmt"
	"math/rand"
	"strings"
	"time"
)

var words = []string{"apple", "banana", "cherry", "mango", "orange", "pear", "plum", "grape", "lemon", "kiwi", "melon", "peach", "fig", "lime", "date"}

func word() string { return words[rand.Intn(len(words))] }

// distinct returns n different words.
func distinct(n int) []string {
	p := rand.Perm(len(words))
	out := make([]string, n)
	for i := range out {
		out[i] = words[p[i]]
	}
	return out
}

// key returns a random key with a readable prefix.
func key(prefix string) string { return fmt.Sprintf("%s:%s:%d", prefix, word(), rand.Intn(1000)) }

// startAndConnect is the opening of most stages.
func startAndConnect(h *harness, args ...string) (*client, error) {
	if err := h.start(args...); err != nil {
		return nil, err
	}
	return h.connect("client")
}

func stageBind(h *harness) error {
	if err := h.start(); err != nil {
		return err
	}
	h.logf("connected to port 6379")
	return nil
}

func stagePing(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	return c.expect(pongv, "PING")
}

func stageManyPings(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	for i := 0; i < 2+rand.Intn(3); i++ {
		if err := c.expect(pongv, "PING"); err != nil {
			return err
		}
	}
	return nil
}

func stageConcurrentClients(h *harness) error {
	if err := h.start(); err != nil {
		return err
	}
	cs, err := h.connectN(3)
	if err != nil {
		return err
	}
	// A server that serves one client at a time gets stuck on the first.
	for round := 0; round < 2; round++ {
		for _, c := range cs {
			if err := c.expect(pongv, "PING"); err != nil {
				return err
			}
		}
	}
	h.logf("client 1 disconnects")
	cs[0].close()
	for _, c := range cs[1:] {
		if err := c.expect(pongv, "PING"); err != nil {
			return err
		}
	}
	return nil
}

func stageEcho(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	w := word()
	if err := c.expect(bulkv(w), "ECHO", w); err != nil {
		return err
	}
	phrase := word() + " " + word()
	if err := c.expect(bulkv(phrase), "echo", phrase); err != nil {
		return err
	}
	return c.expect(bulkv(""), "ECHO", "")
}

func stageSetGet(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	k, v := key("fruit"), word()
	if err := c.expect(okv, "SET", k, v); err != nil {
		return err
	}
	if err := c.expect(bulkv(v), "GET", k); err != nil {
		return err
	}
	v2 := word() + "-" + word()
	if err := c.expect(okv, "set", k, v2); err != nil {
		return err
	}
	if err := c.expect(bulkv(v2), "get", k); err != nil {
		return err
	}
	if err := c.expect(nullBulk(), "GET", "missing:"+k); err != nil {
		return err
	}
	other, err := h.connect("second client")
	if err != nil {
		return err
	}
	return other.expect(bulkv(v2), "GET", k)
}

func stageExpiry(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	k, v := key("short"), word()
	if err := c.expect(okv, "SET", k, v, "PX", "100"); err != nil {
		return err
	}
	if err := c.expect(bulkv(v), "GET", k); err != nil {
		return err
	}
	long := key("long")
	if err := c.expect(okv, "SET", long, v, "px", "10000"); err != nil {
		return err
	}
	stays := key("stays")
	if err := c.expect(okv, "SET", stays, v); err != nil {
		return err
	}
	h.logf("waiting 150 ms for %s to expire", k)
	time.Sleep(150 * time.Millisecond)
	if err := c.expect(nullBulk(), "GET", k); err != nil {
		return err
	}
	if err := c.expect(bulkv(v), "GET", long); err != nil {
		return err
	}
	return c.expect(bulkv(v), "GET", stays)
}

// ---- Lists ----

func stageCreateList(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	return c.expect(integer(1), "RPUSH", key("list"), word())
}

func stageAppendElement(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	k := key("list")
	for i, w := range distinct(3) {
		if err := c.expect(integer(int64(i+1)), "RPUSH", k, w); err != nil {
			return err
		}
	}
	return nil
}

func stageAppendMany(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	k := key("list")
	ws := distinct(5)
	if err := c.expect(integer(3), cat("RPUSH", k, ws[:3])...); err != nil {
		return err
	}
	return c.expect(integer(5), cat("RPUSH", k, ws[3:])...)
}

// pushList makes a list of n words with RPUSH and returns them.
func pushList(c *client, k string, n int) ([]string, error) {
	ws := distinct(n)
	return ws, c.expect(integer(int64(n)), cat("RPUSH", k, ws)...)
}

func stageLrangePositive(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	k := key("list")
	ws, err := pushList(c, k, 5)
	if err != nil {
		return err
	}
	cases := []struct {
		start, stop string
		want        []string
	}{
		{"0", "1", ws[0:2]},
		{"2", "4", ws[2:5]},
		{"1", "1", ws[1:2]},
		{"0", "100", ws},
		{"3", "1", nil},
		{"7", "9", nil},
	}
	for _, tc := range cases {
		if err := c.expect(bulks(tc.want...), "LRANGE", k, tc.start, tc.stop); err != nil {
			return err
		}
	}
	return c.expect(bulks(), "LRANGE", "missing:"+k, "0", "1")
}

func stageLrangeNegative(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	k := key("list")
	ws, err := pushList(c, k, 5)
	if err != nil {
		return err
	}
	cases := []struct {
		start, stop string
		want        []string
	}{
		{"0", "-1", ws},
		{"-2", "-1", ws[3:]},
		{"0", "-3", ws[:3]},
		{"-100", "1", ws[:2]},
		{"-1", "-2", nil},
	}
	for _, tc := range cases {
		if err := c.expect(bulks(tc.want...), "LRANGE", k, tc.start, tc.stop); err != nil {
			return err
		}
	}
	return nil
}

func stageLpush(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	k := key("list")
	ws := distinct(3)
	if err := c.expect(integer(1), "LPUSH", k, ws[2]); err != nil {
		return err
	}
	// LPUSH k b a pushes b, then a, so a ends up first.
	if err := c.expect(integer(3), "LPUSH", k, ws[1], ws[0]); err != nil {
		return err
	}
	return c.expect(bulks(ws...), "LRANGE", k, "0", "-1")
}

func stageLlen(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	k := key("list")
	n := 2 + rand.Intn(5)
	if _, err := pushList(c, k, n); err != nil {
		return err
	}
	if err := c.expect(integer(int64(n)), "LLEN", k); err != nil {
		return err
	}
	return c.expect(integer(0), "LLEN", "missing:"+k)
}

func stageLpop(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	k := key("list")
	ws, err := pushList(c, k, 3)
	if err != nil {
		return err
	}
	if err := c.expect(bulkv(ws[0]), "LPOP", k); err != nil {
		return err
	}
	if err := c.expect(bulks(ws[1:]...), "LRANGE", k, "0", "-1"); err != nil {
		return err
	}
	return c.expect(nullBulk(), "LPOP", "missing:"+k)
}

func stageLpopMany(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	k := key("list")
	ws, err := pushList(c, k, 5)
	if err != nil {
		return err
	}
	if err := c.expect(bulks(ws[:2]...), "LPOP", k, "2"); err != nil {
		return err
	}
	if err := c.expect(bulks(ws[2:]...), "LRANGE", k, "0", "-1"); err != nil {
		return err
	}
	// Asking for more than there is pops what's left.
	if err := c.expect(bulks(ws[2:]...), "LPOP", k, "10"); err != nil {
		return err
	}
	return c.expect(integer(0), "LLEN", k)
}

func stageBlpop(h *harness) error {
	if err := h.start(); err != nil {
		return err
	}
	cs, err := h.connectN(3)
	if err != nil {
		return err
	}
	k := key("queue")
	ws := distinct(2)
	if err := cs[0].send("BLPOP", k, "0"); err != nil {
		return err
	}
	if err := cs[0].expectSilence(100*time.Millisecond, "the list is empty, so BLPOP should wait"); err != nil {
		return err
	}
	if err := cs[1].send("BLPOP", k, "0"); err != nil {
		return err
	}
	if err := cs[1].expectSilence(100*time.Millisecond, "the list is empty, so BLPOP should wait"); err != nil {
		return err
	}
	if err := cs[2].expect(integer(1), "RPUSH", k, ws[0]); err != nil {
		return err
	}
	// The client that has waited longest is served first.
	if err := cs[0].expectReply(bulks(k, ws[0]), "BLPOP", k, "0"); err != nil {
		return err
	}
	if err := cs[1].expectSilence(100*time.Millisecond, "client 1 took the only element, so client 2 should keep waiting"); err != nil {
		return err
	}
	if err := cs[2].expect(integer(1), "RPUSH", k, ws[1]); err != nil {
		return err
	}
	if err := cs[1].expectReply(bulks(k, ws[1]), "BLPOP", k, "0"); err != nil {
		return err
	}
	return cs[2].expect(integer(0), "LLEN", k)
}

func stageBlpopTimeout(h *harness) error {
	if err := h.start(); err != nil {
		return err
	}
	cs, err := h.connectN(2)
	if err != nil {
		return err
	}
	k := key("queue")
	start := time.Now()
	if err := cs[0].expect(nullArray(), "BLPOP", k, "0.1"); err != nil {
		return err
	}
	if took := time.Since(start); took < 80*time.Millisecond {
		return fmt.Errorf("BLPOP with a 0.1 second timeout replied after %v; it should wait about 100 ms", took.Round(time.Millisecond))
	}
	w := word()
	if err := cs[0].send("BLPOP", k, "2"); err != nil {
		return err
	}
	if err := cs[0].expectSilence(100*time.Millisecond, "BLPOP should wait for an element"); err != nil {
		return err
	}
	if err := cs[1].expect(integer(1), "RPUSH", k, w); err != nil {
		return err
	}
	return cs[0].expectReply(bulks(k, w), "BLPOP", k, "2")
}

// contains reports whether s holds sub, case-insensitively.
func containsFold(s, sub string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(sub))
}

// cat builds a command from a name, a key and more arguments.
func cat(name, k string, rest []string) []string {
	return append([]string{name, k}, rest...)
}
