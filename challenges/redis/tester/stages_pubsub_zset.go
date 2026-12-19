package main

import (
	"strings"
	"time"
)

func subReply(kind, ch string, n int64) value { return array(bulkv(kind), bulkv(ch), integer(n)) }

func message(ch, msg string) value { return array(bulkv("message"), bulkv(ch), bulkv(msg)) }

func stageSubscribe(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	ch := key("channel")
	return c.expect(subReply("subscribe", ch, 1), "SUBSCRIBE", ch)
}

func stageSubscribeMany(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	chs := distinct(4)
	if err := c.expect(subReply("subscribe", chs[0], 1), "SUBSCRIBE", chs[0]); err != nil {
		return err
	}
	if err := c.expect(subReply("subscribe", chs[1], 2), "SUBSCRIBE", chs[1]); err != nil {
		return err
	}
	// Subscribing again to the same channel doesn't add to the count.
	if err := c.expect(subReply("subscribe", chs[0], 2), "SUBSCRIBE", chs[0]); err != nil {
		return err
	}
	// One reply per channel.
	if err := c.send("SUBSCRIBE", chs[2], chs[3]); err != nil {
		return err
	}
	if err := c.expectReply(subReply("subscribe", chs[2], 3), "SUBSCRIBE", chs[2], chs[3]); err != nil {
		return err
	}
	return c.expectReply(subReply("subscribe", chs[3], 4), "SUBSCRIBE", chs[2], chs[3])
}

func stageSubscribedMode(h *harness) error {
	if err := h.start(); err != nil {
		return err
	}
	cs, err := h.connectN(2)
	if err != nil {
		return err
	}
	ch := key("channel")
	if err := cs[0].expect(subReply("subscribe", ch, 1), "SUBSCRIBE", ch); err != nil {
		return err
	}
	for _, cmd := range [][]string{{"SET", "k", "v"}, {"GET", "k"}, {"ECHO", "hi"}} {
		prefix := "ERR Can't execute '" + strings.ToLower(cmd[0]) + "'"
		if err := cs[0].expectErr(prefix, cmd...); err != nil {
			return err
		}
	}
	// Other clients are not affected.
	return cs[1].expect(okv, "SET", "k", "v")
}

func stageSubscribedPing(h *harness) error {
	if err := h.start(); err != nil {
		return err
	}
	cs, err := h.connectN(2)
	if err != nil {
		return err
	}
	ch := key("channel")
	if err := cs[0].expect(subReply("subscribe", ch, 1), "SUBSCRIBE", ch); err != nil {
		return err
	}
	if err := cs[0].expect(bulks("pong", ""), "PING"); err != nil {
		return err
	}
	return cs[1].expect(pongv, "PING")
}

func stagePublish(h *harness) error {
	if err := h.start(); err != nil {
		return err
	}
	cs, err := h.connectN(4)
	if err != nil {
		return err
	}
	ch := key("channel")
	if err := cs[3].expect(integer(0), "PUBLISH", ch, "hello"); err != nil {
		return err
	}
	for _, c := range cs[:2] {
		if err := c.expect(subReply("subscribe", ch, 1), "SUBSCRIBE", ch); err != nil {
			return err
		}
	}
	if err := cs[2].expect(subReply("subscribe", "other:"+ch, 1), "SUBSCRIBE", "other:"+ch); err != nil {
		return err
	}
	return cs[3].expect(integer(2), "PUBLISH", ch, "hello")
}

func stageDeliver(h *harness) error {
	if err := h.start(); err != nil {
		return err
	}
	cs, err := h.connectN(4)
	if err != nil {
		return err
	}
	ch, other := key("channel"), key("other")
	if err := cs[0].expect(subReply("subscribe", ch, 1), "SUBSCRIBE", ch); err != nil {
		return err
	}
	if err := cs[1].expect(subReply("subscribe", ch, 1), "SUBSCRIBE", ch); err != nil {
		return err
	}
	if err := cs[1].expect(subReply("subscribe", other, 2), "SUBSCRIBE", other); err != nil {
		return err
	}
	if err := cs[2].expect(subReply("subscribe", other, 1), "SUBSCRIBE", other); err != nil {
		return err
	}
	msg := word() + " " + word()
	if err := cs[3].expect(integer(2), "PUBLISH", ch, msg); err != nil {
		return err
	}
	for _, c := range cs[:2] {
		if err := c.expectReply(message(ch, msg), "(message)"); err != nil {
			return err
		}
	}
	if err := cs[2].expectSilence(100*time.Millisecond, "client 3 is subscribed to another channel"); err != nil {
		return err
	}
	if err := cs[3].expect(integer(2), "PUBLISH", other, "bye"); err != nil {
		return err
	}
	for _, c := range cs[1:3] {
		if err := c.expectReply(message(other, "bye"), "(message)"); err != nil {
			return err
		}
	}
	return nil
}

func stageUnsubscribe(h *harness) error {
	if err := h.start(); err != nil {
		return err
	}
	cs, err := h.connectN(3)
	if err != nil {
		return err
	}
	a, b := key("a"), key("b")
	if err := cs[0].expect(subReply("subscribe", a, 1), "SUBSCRIBE", a); err != nil {
		return err
	}
	if err := cs[0].expect(subReply("subscribe", b, 2), "SUBSCRIBE", b); err != nil {
		return err
	}
	if err := cs[1].expect(subReply("subscribe", a, 1), "SUBSCRIBE", a); err != nil {
		return err
	}
	if err := cs[0].expect(subReply("unsubscribe", a, 1), "UNSUBSCRIBE", a); err != nil {
		return err
	}
	// Unsubscribing from a channel you're not on still replies.
	if err := cs[0].expect(subReply("unsubscribe", "never", 1), "UNSUBSCRIBE", "never"); err != nil {
		return err
	}
	if err := cs[2].expect(integer(1), "PUBLISH", a, "hi"); err != nil {
		return err
	}
	if err := cs[1].expectReply(message(a, "hi"), "(message)"); err != nil {
		return err
	}
	if err := cs[0].expectSilence(100*time.Millisecond, "client 1 unsubscribed from "+a); err != nil {
		return err
	}
	// After the last channel, the client leaves subscribed mode.
	if err := cs[0].expect(subReply("unsubscribe", b, 0), "UNSUBSCRIBE", b); err != nil {
		return err
	}
	return cs[0].expect(pongv, "PING")
}

// ---- Sorted sets ----

func stageZadd(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	return c.expect(integer(1), "ZADD", key("zset"), "1.5", word())
}

func stageZaddMembers(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	k := key("zset")
	ms := distinct(3)
	if err := c.expect(integer(1), "ZADD", k, "20", ms[0]); err != nil {
		return err
	}
	if err := c.expect(integer(1), "ZADD", k, "30.5", ms[1]); err != nil {
		return err
	}
	// Updating the score of a member that exists adds nothing.
	if err := c.expect(integer(0), "ZADD", k, "10", ms[0]); err != nil {
		return err
	}
	return c.expect(integer(1), "ZADD", k, "-2", ms[2])
}

// zsetFixture adds members with scores; ties are broken by member name.
// The result is in rank order.
func zsetFixture(c *client, k string) ([]string, error) {
	adds := [][2]string{{"20", "orange"}, {"0.25", "kiwi"}, {"3.75", "grape"}, {"20", "banana"}, {"-1", "plum"}}
	for _, a := range adds {
		if err := c.expect(integer(1), "ZADD", k, a[0], a[1]); err != nil {
			return nil, err
		}
	}
	return []string{"plum", "kiwi", "grape", "banana", "orange"}, nil
}

func stageZrank(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	k := key("zset")
	order, err := zsetFixture(c, k)
	if err != nil {
		return err
	}
	for _, i := range []int{4, 0, 3, 2} {
		if err := c.expect(integer(int64(i)), "ZRANK", k, order[i]); err != nil {
			return err
		}
	}
	if err := c.expect(nullBulk(), "ZRANK", k, "missing"); err != nil {
		return err
	}
	return c.expect(nullBulk(), "ZRANK", "missing:"+k, "kiwi")
}

func stageZrange(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	k := key("zset")
	order, err := zsetFixture(c, k)
	if err != nil {
		return err
	}
	cases := []struct {
		start, stop string
		want        []string
	}{
		{"0", "1", order[:2]},
		{"1", "3", order[1:4]},
		{"2", "99", order[2:]},
		{"3", "1", nil},
		{"9", "10", nil},
	}
	for _, tc := range cases {
		if err := c.expect(bulks(tc.want...), "ZRANGE", k, tc.start, tc.stop); err != nil {
			return err
		}
	}
	return c.expect(bulks(), "ZRANGE", "missing:"+k, "0", "1")
}

func stageZrangeNegative(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	k := key("zset")
	order, err := zsetFixture(c, k)
	if err != nil {
		return err
	}
	cases := []struct {
		start, stop string
		want        []string
	}{
		{"0", "-1", order},
		{"-2", "-1", order[3:]},
		{"-100", "-4", order[:2]},
	}
	for _, tc := range cases {
		if err := c.expect(bulks(tc.want...), "ZRANGE", k, tc.start, tc.stop); err != nil {
			return err
		}
	}
	return nil
}

func stageZcard(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	k := key("zset")
	if _, err := zsetFixture(c, k); err != nil {
		return err
	}
	if err := c.expect(integer(5), "ZCARD", k); err != nil {
		return err
	}
	if err := c.expect(integer(0), "ZADD", k, "7", "kiwi"); err != nil {
		return err
	}
	if err := c.expect(integer(5), "ZCARD", k); err != nil {
		return err
	}
	return c.expect(integer(0), "ZCARD", "missing:"+k)
}

func stageZscore(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	k := key("zset")
	if _, err := zsetFixture(c, k); err != nil {
		return err
	}
	for _, p := range [][2]string{{"kiwi", "0.25"}, {"orange", "20"}, {"plum", "-1"}, {"grape", "3.75"}} {
		if err := c.expect(bulkv(p[1]), "ZSCORE", k, p[0]); err != nil {
			return err
		}
	}
	if err := c.expect(nullBulk(), "ZSCORE", k, "missing"); err != nil {
		return err
	}
	return c.expect(nullBulk(), "ZSCORE", "missing:"+k, "kiwi")
}

func stageZrem(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	k := key("zset")
	order, err := zsetFixture(c, k)
	if err != nil {
		return err
	}
	if err := c.expect(integer(1), "ZREM", k, "grape"); err != nil {
		return err
	}
	if err := c.expect(integer(0), "ZREM", k, "grape"); err != nil {
		return err
	}
	if err := c.expect(integer(4), "ZCARD", k); err != nil {
		return err
	}
	if err := c.expect(bulks(order[0], order[1], order[3], order[4]), "ZRANGE", k, "0", "-1"); err != nil {
		return err
	}
	return c.expect(integer(0), "ZREM", "missing:"+k, "kiwi")
}
