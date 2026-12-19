package main

import (
	"math/rand"
	"strconv"
)

var queued = simple("QUEUED")

const errNotInt = "ERR value is not an integer or out of range"

func stageIncr(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	k := key("counter")
	n := rand.Intn(50)
	if err := c.expect(okv, "SET", k, strconv.Itoa(n)); err != nil {
		return err
	}
	if err := c.expect(integer(int64(n+1)), "INCR", k); err != nil {
		return err
	}
	if err := c.expect(integer(int64(n+2)), "INCR", k); err != nil {
		return err
	}
	return c.expect(bulkv(strconv.Itoa(n+2)), "GET", k)
}

func stageIncrMissing(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	k := key("counter")
	if err := c.expect(integer(1), "INCR", k); err != nil {
		return err
	}
	if err := c.expect(integer(2), "INCR", k); err != nil {
		return err
	}
	return c.expect(bulkv("2"), "GET", k)
}

func stageIncrNaN(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	k := key("text")
	if err := c.expect(okv, "SET", k, word()); err != nil {
		return err
	}
	if err := c.expect(errv(errNotInt), "INCR", k); err != nil {
		return err
	}
	return c.expect(okv, "SET", k, "-5")
}

func stageMulti(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	return c.expect(okv, "MULTI")
}

func stageExec(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	return c.expect(errv("ERR EXEC without MULTI"), "EXEC")
}

func stageEmptyTx(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	if err := c.expect(okv, "MULTI"); err != nil {
		return err
	}
	if err := c.expect(array(), "EXEC"); err != nil {
		return err
	}
	return c.expect(errv("ERR EXEC without MULTI"), "EXEC")
}

func stageQueue(h *harness) error {
	if err := h.start(); err != nil {
		return err
	}
	cs, err := h.connectN(2)
	if err != nil {
		return err
	}
	k := key("counter")
	if err := cs[0].expect(okv, "MULTI"); err != nil {
		return err
	}
	if err := cs[0].expect(queued, "SET", k, "41"); err != nil {
		return err
	}
	if err := cs[0].expect(queued, "INCR", k); err != nil {
		return err
	}
	// Queued commands haven't run yet.
	return cs[1].expect(nullBulk(), "GET", k)
}

func stageRunTx(h *harness) error {
	if err := h.start(); err != nil {
		return err
	}
	cs, err := h.connectN(2)
	if err != nil {
		return err
	}
	a, b := key("a"), key("b")
	if err := cs[0].expect(okv, "MULTI"); err != nil {
		return err
	}
	for _, cmd := range [][]string{{"SET", a, "6"}, {"INCR", a}, {"INCR", b}, {"GET", b}} {
		if err := cs[0].expect(queued, cmd...); err != nil {
			return err
		}
	}
	if err := cs[0].expect(array(okv, integer(7), integer(1), bulkv("1")), "EXEC"); err != nil {
		return err
	}
	return cs[1].expect(bulkv("7"), "GET", a)
}

func stageDiscard(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	k := key("k")
	if err := c.expect(okv, "MULTI"); err != nil {
		return err
	}
	if err := c.expect(queued, "SET", k, word()); err != nil {
		return err
	}
	if err := c.expect(okv, "DISCARD"); err != nil {
		return err
	}
	if err := c.expect(nullBulk(), "GET", k); err != nil {
		return err
	}
	return c.expect(errv("ERR DISCARD without MULTI"), "DISCARD")
}

func stageTxErrors(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	a, b := key("text"), key("number")
	if err := c.expect(okv, "SET", a, word()); err != nil {
		return err
	}
	if err := c.expect(okv, "SET", b, "7"); err != nil {
		return err
	}
	if err := c.expect(okv, "MULTI"); err != nil {
		return err
	}
	if err := c.expect(queued, "INCR", a); err != nil {
		return err
	}
	if err := c.expect(queued, "INCR", b); err != nil {
		return err
	}
	// One failed command doesn't stop the others.
	if err := c.expect(array(errv(errNotInt), integer(8)), "EXEC"); err != nil {
		return err
	}
	return c.expect(bulkv("8"), "GET", b)
}

func stageManyTx(h *harness) error {
	if err := h.start(); err != nil {
		return err
	}
	cs, err := h.connectN(3)
	if err != nil {
		return err
	}
	k := key("counter")
	for _, c := range cs[:2] {
		if err := c.expect(okv, "MULTI"); err != nil {
			return err
		}
	}
	if err := cs[0].expect(queued, "INCR", k); err != nil {
		return err
	}
	if err := cs[1].expect(queued, "INCR", k); err != nil {
		return err
	}
	if err := cs[0].expect(queued, "INCR", k); err != nil {
		return err
	}
	// A client outside any transaction runs its commands right away.
	if err := cs[2].expect(integer(1), "INCR", k); err != nil {
		return err
	}
	if err := cs[1].expect(array(integer(2)), "EXEC"); err != nil {
		return err
	}
	if err := cs[0].expect(array(integer(3), integer(4)), "EXEC"); err != nil {
		return err
	}
	return cs[2].expect(bulkv("4"), "GET", k)
}

// ---- Optimistic locking ----

func stageWatch(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	return c.expect(okv, "WATCH", key("k"))
}

func stageWatchInMulti(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	if err := c.expect(okv, "MULTI"); err != nil {
		return err
	}
	if err := c.expect(errv("ERR WATCH inside MULTI is not allowed"), "WATCH", key("k")); err != nil {
		return err
	}
	return c.expect(array(), "EXEC")
}

// tryTx runs MULTI, SET k v, EXEC on c and expects the EXEC reply want.
func tryTx(c *client, k, v string, want value) error {
	if err := c.expect(okv, "MULTI"); err != nil {
		return err
	}
	if err := c.expect(queued, "SET", k, v); err != nil {
		return err
	}
	return c.expect(want, "EXEC")
}

func stageWatchChanges(h *harness) error {
	if err := h.start(); err != nil {
		return err
	}
	cs, err := h.connectN(2)
	if err != nil {
		return err
	}
	k := key("balance")
	if err := cs[0].expect(okv, "SET", k, "100"); err != nil {
		return err
	}
	if err := cs[0].expect(okv, "WATCH", k); err != nil {
		return err
	}
	if err := cs[1].expect(okv, "SET", k, "200"); err != nil {
		return err
	}
	// The watched key changed, so EXEC aborts with a null array.
	if err := tryTx(cs[0], k, "300", nullArray()); err != nil {
		return err
	}
	if err := cs[0].expect(bulkv("200"), "GET", k); err != nil {
		return err
	}
	// With nothing changed, the next transaction goes through.
	if err := cs[0].expect(okv, "WATCH", k); err != nil {
		return err
	}
	if err := tryTx(cs[0], k, "300", array(okv)); err != nil {
		return err
	}
	return cs[1].expect(bulkv("300"), "GET", k)
}

func stageWatchMany(h *harness) error {
	if err := h.start(); err != nil {
		return err
	}
	cs, err := h.connectN(2)
	if err != nil {
		return err
	}
	a, b := key("a"), key("b")
	if err := cs[0].expect(okv, "SET", a, "1"); err != nil {
		return err
	}
	if err := cs[0].expect(okv, "SET", b, "2"); err != nil {
		return err
	}
	if err := cs[0].expect(okv, "WATCH", a, b); err != nil {
		return err
	}
	if err := cs[1].expect(integer(3), "INCR", b); err != nil {
		return err
	}
	if err := tryTx(cs[0], a, "10", nullArray()); err != nil {
		return err
	}
	return cs[0].expect(bulkv("1"), "GET", a)
}

func stageWatchMissing(h *harness) error {
	if err := h.start(); err != nil {
		return err
	}
	cs, err := h.connectN(2)
	if err != nil {
		return err
	}
	k := key("missing")
	if err := cs[0].expect(okv, "WATCH", k); err != nil {
		return err
	}
	// Creating a key that was missing counts as a change.
	if err := cs[1].expect(okv, "SET", k, "created"); err != nil {
		return err
	}
	if err := tryTx(cs[0], k, "mine", nullArray()); err != nil {
		return err
	}
	return cs[0].expect(bulkv("created"), "GET", k)
}

func stageUnwatch(h *harness) error {
	if err := h.start(); err != nil {
		return err
	}
	cs, err := h.connectN(2)
	if err != nil {
		return err
	}
	k := key("k")
	if err := cs[0].expect(okv, "WATCH", k); err != nil {
		return err
	}
	if err := cs[0].expect(okv, "UNWATCH"); err != nil {
		return err
	}
	if err := cs[1].expect(okv, "SET", k, "other"); err != nil {
		return err
	}
	if err := tryTx(cs[0], k, "mine", array(okv)); err != nil {
		return err
	}
	return cs[1].expect(bulkv("mine"), "GET", k)
}

func stageUnwatchOnExec(h *harness) error {
	if err := h.start(); err != nil {
		return err
	}
	cs, err := h.connectN(2)
	if err != nil {
		return err
	}
	k := key("k")
	if err := cs[0].expect(okv, "WATCH", k); err != nil {
		return err
	}
	if err := tryTx(cs[0], k, "first", array(okv)); err != nil {
		return err
	}
	// EXEC forgets every watched key, so this change doesn't matter.
	if err := cs[1].expect(okv, "SET", k, "other"); err != nil {
		return err
	}
	if err := tryTx(cs[0], k, "second", array(okv)); err != nil {
		return err
	}
	return cs[1].expect(bulkv("second"), "GET", k)
}

func stageUnwatchOnDiscard(h *harness) error {
	if err := h.start(); err != nil {
		return err
	}
	cs, err := h.connectN(2)
	if err != nil {
		return err
	}
	k := key("k")
	if err := cs[0].expect(okv, "WATCH", k); err != nil {
		return err
	}
	if err := cs[0].expect(okv, "MULTI"); err != nil {
		return err
	}
	if err := cs[0].expect(okv, "DISCARD"); err != nil {
		return err
	}
	if err := cs[1].expect(okv, "SET", k, "other"); err != nil {
		return err
	}
	if err := tryTx(cs[0], k, "mine", array(okv)); err != nil {
		return err
	}
	return cs[1].expect(bulkv("mine"), "GET", k)
}
