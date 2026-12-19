package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// reader reads RESP from a connection and counts the bytes it consumed.
type reader struct {
	r *bufio.Reader
	n int64
}

func newReader(r io.Reader) *reader { return &reader{r: bufio.NewReader(r)} }

func (r *reader) line() (string, error) {
	s, err := r.r.ReadString('\n')
	r.n += int64(len(s))
	if err != nil {
		return "", err
	}
	return strings.TrimSuffix(strings.TrimSuffix(s, "\n"), "\r"), nil
}

// command reads one command: an array of bulk strings.
func (r *reader) command() ([]string, error) {
	line, err := r.line()
	if err != nil {
		return nil, err
	}
	if line == "" {
		return r.command()
	}
	if line[0] != '*' {
		// Inline command, as typed into telnet.
		return strings.Fields(line), nil
	}
	n, err := strconv.Atoi(line[1:])
	if err != nil {
		return nil, fmt.Errorf("bad array header %q", line)
	}
	args := make([]string, 0, n)
	for i := 0; i < n; i++ {
		s, err := r.bulk()
		if err != nil {
			return nil, err
		}
		args = append(args, s)
	}
	return args, nil
}

func (r *reader) bulk() (string, error) {
	line, err := r.line()
	if err != nil {
		return "", err
	}
	if len(line) == 0 || line[0] != '$' {
		return "", fmt.Errorf("expected a bulk string, got %q", line)
	}
	n, err := strconv.Atoi(line[1:])
	if err != nil || n < 0 {
		return "", fmt.Errorf("bad bulk length %q", line)
	}
	buf := make([]byte, n+2)
	k, err := io.ReadFull(r.r, buf)
	r.n += int64(k)
	if err != nil {
		return "", err
	}
	return string(buf[:n]), nil
}

// reply reads any reply, returning its first line, for the replica handshake.
func (r *reader) reply() (string, error) {
	line, err := r.line()
	if err != nil {
		return "", err
	}
	if strings.HasPrefix(line, "-") {
		return line, errors.New(line[1:])
	}
	return line, nil
}

// rdb reads "$<len>\r\n<bytes>" with no trailing \r\n.
func (r *reader) rdb() ([]byte, error) {
	line, err := r.line()
	if err != nil {
		return nil, err
	}
	n, err := strconv.Atoi(strings.TrimPrefix(line, "$"))
	if err != nil {
		return nil, fmt.Errorf("bad RDB header %q", line)
	}
	buf := make([]byte, n)
	k, err := io.ReadFull(r.r, buf)
	r.n += int64(k)
	return buf, err
}

// Reply builders. Each returns encoded RESP.

func simple(s string) []byte { return []byte("+" + s + "\r\n") }
func errReply(s string) []byte {
	return []byte("-" + s + "\r\n")
}
func integer(n int64) []byte { return []byte(":" + strconv.FormatInt(n, 10) + "\r\n") }
func bulk(s string) []byte   { return []byte("$" + strconv.Itoa(len(s)) + "\r\n" + s + "\r\n") }

var (
	ok        = simple("OK")
	nullBulk  = []byte("$-1\r\n")
	nullArray = []byte("*-1\r\n")
)

func array(items ...[]byte) []byte {
	var b bytes.Buffer
	b.WriteString("*" + strconv.Itoa(len(items)) + "\r\n")
	for _, it := range items {
		b.Write(it)
	}
	return b.Bytes()
}

func bulks(ss ...string) []byte {
	items := make([][]byte, len(ss))
	for i, s := range ss {
		items[i] = bulk(s)
	}
	return array(items...)
}

func encodeCommand(args []string) []byte { return bulks(args...) }

func errArgs(name string) []byte {
	return errReply("ERR wrong number of arguments for '" + strings.ToLower(name) + "' command")
}

var (
	errWrongType = errReply("WRONGTYPE Operation against a key holding the wrong kind of value")
	errNotInt    = errReply("ERR value is not an integer or out of range")
	errSyntax    = errReply("ERR syntax error")
)
