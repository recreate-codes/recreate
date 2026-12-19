package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// entry is one stream entry: an ID and its field-value pairs.
type entry struct {
	id     string
	fields []string
}

func (e entry) value() value { return array(bulkv(e.id), bulks(e.fields...)) }

func entries(es ...entry) value {
	v := value{kind: '*', arr: []value{}}
	for _, e := range es {
		v.arr = append(v.arr, e.value())
	}
	return v
}

// streamReply is one stream in an XREAD reply: [name, [entries...]].
func streamReply(name string, es ...entry) value { return array(bulkv(name), entries(es...)) }

func xadd(c *client, k string, e entry) error {
	return c.expect(bulkv(e.id), append([]string{"XADD", k, e.id}, e.fields...)...)
}

func addAll(c *client, k string, es []entry) error {
	for _, e := range es {
		if err := xadd(c, k, e); err != nil {
			return err
		}
	}
	return nil
}

func sampleEntries() []entry {
	return []entry{
		{"1-1", []string{"temperature", "36", "humidity", "95"}},
		{"1-2", []string{"temperature", "37"}},
		{"1-3", []string{"humidity", "90"}},
		{"2-0", []string{word(), word()}},
		{"3-5", []string{word(), word()}},
	}
}

func stageType(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	s, l := key("str"), key("list")
	if err := c.expect(okv, "SET", s, word()); err != nil {
		return err
	}
	if err := c.expect(integer(1), "RPUSH", l, word()); err != nil {
		return err
	}
	if err := c.expect(simple("string"), "TYPE", s); err != nil {
		return err
	}
	if err := c.expect(simple("list"), "TYPE", l); err != nil {
		return err
	}
	return c.expect(simple("none"), "TYPE", "missing:"+s)
}

func stageXadd(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	k := key("stream")
	if err := xadd(c, k, entry{"0-1", []string{"temperature", "36"}}); err != nil {
		return err
	}
	if err := xadd(c, k, entry{"1526919030474-0", []string{word(), word(), word(), word()}}); err != nil {
		return err
	}
	return c.expect(simple("stream"), "TYPE", k)
}

const (
	errSmallerID = "ERR The ID specified in XADD is equal or smaller than the target stream top item"
	errZeroID    = "ERR The ID specified in XADD must be greater than 0-0"
)

func stageXaddValidate(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	k := key("stream")
	f := []string{"a", "1"}
	if err := addAll(c, k, []entry{{"1-1", f}, {"1-2", f}}); err != nil {
		return err
	}
	for _, id := range []string{"1-2", "0-3", "1-1"} {
		if err := c.expect(errv(errSmallerID), "XADD", k, id, "a", "1"); err != nil {
			return err
		}
	}
	if err := c.expect(errv(errZeroID), "XADD", k, "0-0", "a", "1"); err != nil {
		return err
	}
	if err := c.expect(errv(errZeroID), "XADD", "new:"+k, "0-0", "a", "1"); err != nil {
		return err
	}
	return xadd(c, k, entry{"2-0", f})
}

func stageXaddPartialAuto(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	k := key("stream")
	steps := []struct{ in, want string }{
		{"0-*", "0-1"},
		{"0-*", "0-2"},
		{"5-*", "5-0"},
		{"5-*", "5-1"},
	}
	for _, s := range steps {
		if err := c.expect(bulkv(s.want), "XADD", k, s.in, "n", "1"); err != nil {
			return err
		}
	}
	if err := c.expect(errv(errSmallerID), "XADD", k, "4-*", "n", "1"); err != nil {
		return err
	}
	return c.expect(bulkv("7-0"), "XADD", "other:"+k, "7-*", "n", "1")
}

func parseID(s string) (ms, seq uint64, ok bool) {
	a, b, found := strings.Cut(s, "-")
	if !found {
		return 0, 0, false
	}
	ms, err1 := strconv.ParseUint(a, 10, 64)
	seq, err2 := strconv.ParseUint(b, 10, 64)
	return ms, seq, err1 == nil && err2 == nil
}

func stageXaddFullAuto(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	k := key("stream")
	var lastMS, lastSeq uint64
	for i := 0; i < 3; i++ {
		before := uint64(time.Now().UnixMilli())
		v, err := c.do("XADD", k, "*", "n", strconv.Itoa(i))
		if err != nil {
			return err
		}
		after := uint64(time.Now().UnixMilli())
		if v.kind != '$' || v.null {
			return fmt.Errorf("XADD %s * ...: expected the new ID as a bulk string, got %s", k, v)
		}
		ms, seq, ok := parseID(v.str)
		if !ok {
			return fmt.Errorf("XADD %s * ...: expected an ID like <milliseconds>-<sequence>, got %q", k, v.str)
		}
		if ms+1000 < before || ms > after+1000 {
			return fmt.Errorf("XADD %s * ...: the time part of %q should be the current Unix time in milliseconds (about %d)", k, v.str, before)
		}
		if i > 0 && (ms < lastMS || (ms == lastMS && seq <= lastSeq)) {
			return fmt.Errorf("XADD %s * ...: %q is not greater than the previous ID %d-%d", k, v.str, lastMS, lastSeq)
		}
		if i == 0 && seq != 0 {
			return fmt.Errorf("XADD %s * ...: the first entry in a millisecond should get sequence 0, got %q", k, v.str)
		}
		lastMS, lastSeq = ms, seq
	}
	return nil
}

func stageXrange(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	k := key("stream")
	es := sampleEntries()
	if err := addAll(c, k, es); err != nil {
		return err
	}
	if err := c.expect(entries(es[1:4]...), "XRANGE", k, "1-2", "2-0"); err != nil {
		return err
	}
	// An ID with no sequence means "any sequence" at that millisecond.
	if err := c.expect(entries(es[:3]...), "XRANGE", k, "1", "1"); err != nil {
		return err
	}
	if err := c.expect(entries(es[3:]...), "XRANGE", k, "2", "3"); err != nil {
		return err
	}
	return c.expect(entries(), "XRANGE", k, "4", "9")
}

func stageXrangeMinus(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	k := key("stream")
	es := sampleEntries()
	if err := addAll(c, k, es); err != nil {
		return err
	}
	return c.expect(entries(es[:3]...), "XRANGE", k, "-", "1-3")
}

func stageXrangePlus(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	k := key("stream")
	es := sampleEntries()
	if err := addAll(c, k, es); err != nil {
		return err
	}
	if err := c.expect(entries(es[2:]...), "XRANGE", k, "1-3", "+"); err != nil {
		return err
	}
	return c.expect(entries(es...), "XRANGE", k, "-", "+")
}

func stageXread(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	k := key("stream")
	es := sampleEntries()
	if err := addAll(c, k, es); err != nil {
		return err
	}
	// XREAD returns entries strictly after the given ID.
	if err := c.expect(array(streamReply(k, es[2:]...)), "XREAD", "STREAMS", k, "1-2"); err != nil {
		return err
	}
	if err := c.expect(array(streamReply(k, es...)), "xread", "streams", k, "0-0"); err != nil {
		return err
	}
	return c.expect(nullArray(), "XREAD", "STREAMS", k, "3-5")
}

func stageXreadMany(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	a, b := key("stream-a"), key("stream-b")
	ea := []entry{{"0-1", []string{"temperature", "95"}}, {"0-2", []string{"temperature", "96"}}}
	eb := []entry{{"0-2", []string{"humidity", "97"}}, {"0-3", []string{"humidity", "98"}}}
	if err := addAll(c, a, ea); err != nil {
		return err
	}
	if err := addAll(c, b, eb); err != nil {
		return err
	}
	if err := c.expect(array(streamReply(a, ea[1:]...), streamReply(b, eb...)), "XREAD", "STREAMS", a, b, "0-1", "0-1"); err != nil {
		return err
	}
	// A stream with nothing new is left out of the reply.
	return c.expect(array(streamReply(b, eb[1:]...)), "XREAD", "STREAMS", a, b, "0-2", "0-2")
}

func stageXreadBlock(h *harness) error {
	if err := h.start(); err != nil {
		return err
	}
	cs, err := h.connectN(2)
	if err != nil {
		return err
	}
	k := key("stream")
	first := entry{"0-1", []string{"temperature", "96"}}
	if err := xadd(cs[1], k, first); err != nil {
		return err
	}
	args := []string{"XREAD", "BLOCK", "1000", "STREAMS", k, "0-1"}
	if err := cs[0].send(args...); err != nil {
		return err
	}
	if err := cs[0].expectSilence(150*time.Millisecond, "there is nothing after 0-1 yet, so XREAD should wait"); err != nil {
		return err
	}
	second := entry{"0-2", []string{"temperature", "97"}}
	if err := xadd(cs[1], k, second); err != nil {
		return err
	}
	if err := cs[0].expectReply(array(streamReply(k, second)), args...); err != nil {
		return err
	}
	start := time.Now()
	if err := cs[0].expect(nullArray(), "XREAD", "BLOCK", "100", "STREAMS", k, "0-2"); err != nil {
		return err
	}
	if took := time.Since(start); took < 80*time.Millisecond {
		return fmt.Errorf("XREAD BLOCK 100 replied after %v; it should wait about 100 ms", took.Round(time.Millisecond))
	}
	return nil
}

func stageXreadBlockForever(h *harness) error {
	if err := h.start(); err != nil {
		return err
	}
	cs, err := h.connectN(2)
	if err != nil {
		return err
	}
	k := key("stream")
	if err := xadd(cs[1], k, entry{"0-1", []string{"a", "1"}}); err != nil {
		return err
	}
	args := []string{"XREAD", "BLOCK", "0", "STREAMS", k, "0-1"}
	if err := cs[0].send(args...); err != nil {
		return err
	}
	if err := cs[0].expectSilence(500*time.Millisecond, "BLOCK 0 waits with no time limit"); err != nil {
		return err
	}
	e := entry{"0-2", []string{"b", word()}}
	if err := xadd(cs[1], k, e); err != nil {
		return err
	}
	return cs[0].expectReply(array(streamReply(k, e)), args...)
}

func stageXreadDollar(h *harness) error {
	if err := h.start(); err != nil {
		return err
	}
	cs, err := h.connectN(2)
	if err != nil {
		return err
	}
	k := key("stream")
	if err := addAll(cs[1], k, []entry{{"0-1", []string{"a", "1"}}, {"0-2", []string{"a", "2"}}}); err != nil {
		return err
	}
	args := []string{"XREAD", "BLOCK", "0", "STREAMS", k, "$"}
	if err := cs[0].send(args...); err != nil {
		return err
	}
	if err := cs[0].expectSilence(150*time.Millisecond, "$ means only entries added after XREAD was sent"); err != nil {
		return err
	}
	e := entry{"0-3", []string{"a", "3"}}
	if err := xadd(cs[1], k, e); err != nil {
		return err
	}
	if err := cs[0].expectReply(array(streamReply(k, e)), args...); err != nil {
		return err
	}
	return cs[0].expect(nullArray(), "XREAD", "BLOCK", "100", "STREAMS", k, "$")
}
