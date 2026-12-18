package main

import (
	"fmt"
	"math/rand"
	"os"
	"time"
)

var words = []string{"apple", "banana", "cherry", "mango", "orange", "pear", "plum", "grape", "lemon", "kiwi"}

func randomWord() string {
	return words[rand.Intn(len(words))]
}

func stageOpenTheDoor(h *harness) error {
	if err := h.start(); err != nil {
		return err
	}
	h.logf("connected to port 6379")
	return nil
}

func stageSayPong(h *harness) error {
	if err := h.start(); err != nil {
		return err
	}
	c, err := h.connect("client")
	if err != nil {
		return err
	}
	return c.send(pong, "PING")
}

func stageKeepTalking(h *harness) error {
	if err := h.start(); err != nil {
		return err
	}
	c, err := h.connect("client")
	if err != nil {
		return err
	}
	for i := 0; i < 3; i++ {
		if err := c.send(pong, "PING"); err != nil {
			return err
		}
	}
	return nil
}

func stageManyClients(h *harness) error {
	if err := h.start(); err != nil {
		return err
	}
	var clients []*client
	for i := 1; i <= 3; i++ {
		c, err := h.connect(fmt.Sprintf("client %d", i))
		if err != nil {
			return err
		}
		clients = append(clients, c)
	}
	// Interleave: a server that handles one client at a time gets stuck on
	// the first one and never answers the second.
	for round := 0; round < 2; round++ {
		for _, c := range clients {
			if err := c.send(pong, "PING"); err != nil {
				return err
			}
		}
	}
	return nil
}

func stageEcho(h *harness) error {
	if err := h.start(); err != nil {
		return err
	}
	c, err := h.connect("client")
	if err != nil {
		return err
	}
	w := randomWord()
	if err := c.send(bulk(w), "ECHO", w); err != nil {
		return err
	}
	phrase := randomWord() + " " + randomWord()
	return c.send(bulk(phrase), "ECHO", phrase)
}

func stageRememberThings(h *harness) error {
	if err := h.start(); err != nil {
		return err
	}
	c, err := h.connect("client")
	if err != nil {
		return err
	}
	key, val := randomWord(), randomWord()
	if err := c.send(ok, "SET", key, val); err != nil {
		return err
	}
	if err := c.send(bulk(val), "GET", key); err != nil {
		return err
	}
	if err := c.send(null, "GET", "missing-"+key); err != nil {
		return err
	}
	// A value set by one client must be visible to another.
	other, err := h.connect("second client")
	if err != nil {
		return err
	}
	return other.send(bulk(val), "GET", key)
}

func stageForgetOnTime(h *harness) error {
	if err := h.start(); err != nil {
		return err
	}
	c, err := h.connect("client")
	if err != nil {
		return err
	}
	key, val := randomWord(), randomWord()
	if err := c.send(ok, "SET", key, val, "PX", "100"); err != nil {
		return err
	}
	if err := c.send(bulk(val), "GET", key); err != nil {
		return err
	}
	h.logf("waiting 150 ms for the key to expire")
	time.Sleep(150 * time.Millisecond)
	if err := c.send(null, "GET", key); err != nil {
		return err
	}
	// Keys without PX never expire.
	if err := c.send(ok, "SET", "stays", val); err != nil {
		return err
	}
	return c.send(bulk(val), "GET", "stays")
}

func stageSurviveARestart(h *harness) error {
	dir, err := os.MkdirTemp("", "kv-data-")
	if err != nil {
		return fmt.Errorf("tester could not create a data directory: %v", err)
	}
	defer os.RemoveAll(dir)

	if err := h.start("--dir", dir); err != nil {
		return err
	}
	c, err := h.connect("client")
	if err != nil {
		return err
	}
	k1, v1 := "first-"+randomWord(), randomWord()
	k2, v2 := "second-"+randomWord(), randomWord()
	if err := c.send(ok, "SET", k1, v1); err != nil {
		return err
	}
	if err := c.send(ok, "SET", k2, v2); err != nil {
		return err
	}
	if err := c.send(ok, "SET", k1, v2); err != nil {
		return err
	}

	h.logf("stopping your program without warning")
	h.stop()

	if err := h.start("--dir", dir); err != nil {
		return err
	}
	c, err = h.connect("client")
	if err != nil {
		return err
	}
	if err := c.send(bulk(v2), "GET", k1); err != nil {
		return fmt.Errorf("after the restart, %v", err)
	}
	if err := c.send(bulk(v2), "GET", k2); err != nil {
		return fmt.Errorf("after the restart, %v", err)
	}
	return nil
}
