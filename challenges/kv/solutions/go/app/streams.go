package main

import (
	"math"
	"strconv"
	"strings"
	"time"
)

type streamID struct{ ms, seq uint64 }

func (a streamID) less(b streamID) bool {
	return a.ms < b.ms || (a.ms == b.ms && a.seq < b.seq)
}

func (a streamID) String() string {
	return strconv.FormatUint(a.ms, 10) + "-" + strconv.FormatUint(a.seq, 10)
}

type streamEntry struct {
	id     streamID
	fields []string
}

type stream struct {
	entries []streamEntry
	last    streamID
}

func (e streamEntry) encode() []byte { return array(bulk(e.id.String()), bulks(e.fields...)) }

const (
	errXaddSmaller = "ERR The ID specified in XADD is equal or smaller than the target stream top item"
	errXaddZero    = "ERR The ID specified in XADD must be greater than 0-0"
)

// nextID works out the ID for XADD from "*", "<ms>-*" or "<ms>-<seq>".
func nextID(st *stream, spec string) (streamID, []byte) {
	last := st.last
	if spec == "*" {
		ms := uint64(time.Now().UnixMilli())
		if ms <= last.ms && len(st.entries) > 0 {
			return streamID{last.ms, last.seq + 1}, nil
		}
		return streamID{ms, 0}, nil
	}
	msPart, seqPart, found := strings.Cut(spec, "-")
	ms, err := strconv.ParseUint(msPart, 10, 64)
	if err != nil {
		return streamID{}, errReply("ERR Invalid stream ID specified as stream command argument")
	}
	var id streamID
	if found && seqPart == "*" {
		id.ms = ms
		switch {
		case len(st.entries) > 0 && ms == last.ms:
			id.seq = last.seq + 1
		case ms == 0:
			id.seq = 1
		}
	} else {
		seq := uint64(0)
		if found {
			if seq, err = strconv.ParseUint(seqPart, 10, 64); err != nil {
				return streamID{}, errReply("ERR Invalid stream ID specified as stream command argument")
			}
		}
		id = streamID{ms, seq}
	}
	if id == (streamID{}) {
		return id, errReply(errXaddZero)
	}
	if len(st.entries) > 0 && !last.less(id) {
		return id, errReply(errXaddSmaller)
	}
	return id, nil
}

func cmdXadd(s *server, args []string) []byte {
	if len(args) < 5 || len(args)%2 != 1 {
		return errArgs(args[0])
	}
	k := args[1]
	it, e := s.typed(k, "stream")
	if e != nil {
		return e
	}
	st := &stream{}
	if it != nil {
		st = it.stream
	}
	id, e := nextID(st, args[2])
	if e != nil {
		return e
	}
	if it == nil {
		s.db[k] = &item{kind: "stream", stream: st}
	}
	st.entries = append(st.entries, streamEntry{id: id, fields: append([]string{}, args[3:]...)})
	st.last = id
	s.touch(k)
	// Replicas and the AOF need the exact ID, not "*".
	args[2] = id.String()
	return bulk(id.String())
}

// rangeID parses an XRANGE bound. A missing sequence means the lowest
// (for start) or highest (for end) one.
func rangeID(arg string, end bool) (streamID, bool) {
	switch arg {
	case "-":
		return streamID{}, true
	case "+":
		return streamID{math.MaxUint64, math.MaxUint64}, true
	}
	msPart, seqPart, found := strings.Cut(arg, "-")
	ms, err := strconv.ParseUint(msPart, 10, 64)
	if err != nil {
		return streamID{}, false
	}
	if !found {
		if end {
			return streamID{ms, math.MaxUint64}, true
		}
		return streamID{ms, 0}, true
	}
	seq, err := strconv.ParseUint(seqPart, 10, 64)
	return streamID{ms, seq}, err == nil
}

func cmdXrange(s *server, args []string) []byte {
	if len(args) != 4 {
		return errArgs(args[0])
	}
	it, e := s.typed(args[1], "stream")
	if e != nil {
		return e
	}
	start, ok1 := rangeID(args[2], false)
	end, ok2 := rangeID(args[3], true)
	if !ok1 || !ok2 {
		return errReply("ERR Invalid stream ID specified as stream command argument")
	}
	var out [][]byte
	if it != nil {
		for _, en := range it.stream.entries {
			if !en.id.less(start) && !end.less(en.id) {
				out = append(out, en.encode())
			}
		}
	}
	return array(out...)
}

// xread handles XREAD [BLOCK ms] STREAMS key... id...
func (s *server) xread(args []string) []byte {
	block := time.Duration(-1)
	i := 1
	if len(args) > 2 && strings.EqualFold(args[1], "BLOCK") {
		ms, err := strconv.ParseInt(args[2], 10, 64)
		if err != nil || ms < 0 {
			return errReply("ERR timeout is not an integer or out of range")
		}
		block = time.Duration(ms) * time.Millisecond
		i = 3
	}
	if i >= len(args) || !strings.EqualFold(args[i], "STREAMS") {
		return errSyntax
	}
	rest := args[i+1:]
	if len(rest) == 0 || len(rest)%2 != 0 {
		return errReply("ERR Unbalanced 'xread' list of streams: for each stream key an ID or '$' must be specified.")
	}
	keys, ids := rest[:len(rest)/2], rest[len(rest)/2:]

	s.mu.Lock()
	defer s.mu.Unlock()
	after := make([]streamID, len(keys))
	for j, k := range keys {
		it, e := s.typed(k, "stream")
		if e != nil {
			return e
		}
		if ids[j] == "$" {
			if it != nil {
				after[j] = it.stream.last
			}
			continue
		}
		id, valid := rangeID(ids[j], false)
		if !valid {
			return errReply("ERR Invalid stream ID specified as stream command argument")
		}
		after[j] = id
	}
	var deadline time.Time
	if block > 0 {
		deadline = time.Now().Add(block)
	}
	for {
		var out [][]byte
		for j, k := range keys {
			it := s.get(k)
			if it == nil || it.kind != "stream" {
				continue
			}
			var es [][]byte
			for _, en := range it.stream.entries {
				if after[j].less(en.id) {
					es = append(es, en.encode())
				}
			}
			if len(es) > 0 {
				out = append(out, array(bulk(k), array(es...)))
			}
		}
		if len(out) > 0 {
			return array(out...)
		}
		if block < 0 || !s.waitChange(deadline) {
			return nullArray
		}
	}
}
