package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// value is one RESP2 value. kind is the type byte: + - : $ *.
// A null bulk string is kind '$' with null set; a null array is kind '*' with null set.
type value struct {
	kind byte
	str  string
	num  int64
	arr  []value
	null bool
}

func simple(s string) value   { return value{kind: '+', str: s} }
func errv(s string) value     { return value{kind: '-', str: s} }
func integer(n int64) value   { return value{kind: ':', num: n} }
func bulkv(s string) value    { return value{kind: '$', str: s} }
func nullBulk() value         { return value{kind: '$', null: true} }
func nullArray() value        { return value{kind: '*', null: true} }
func array(vs ...value) value { return value{kind: '*', arr: append([]value{}, vs...)} }

// bulks is an array of bulk strings.
func bulks(ss ...string) value {
	v := value{kind: '*', arr: []value{}}
	for _, s := range ss {
		v.arr = append(v.arr, bulkv(s))
	}
	return v
}

var (
	okv   = simple("OK")
	pongv = simple("PONG")
)

func (v value) equal(o value) bool {
	if v.kind != o.kind || v.null != o.null {
		return false
	}
	switch v.kind {
	case '+', '-', '$':
		return v.str == o.str
	case ':':
		return v.num == o.num
	case '*':
		if len(v.arr) != len(o.arr) {
			return false
		}
		for i := range v.arr {
			if !v.arr[i].equal(o.arr[i]) {
				return false
			}
		}
	}
	return true
}

// String shows a value the way a person reads it, with its RESP type.
func (v value) String() string {
	switch v.kind {
	case '+':
		return fmt.Sprintf("simple string %q", v.str)
	case '-':
		return fmt.Sprintf("error %q", v.str)
	case ':':
		return fmt.Sprintf("integer %d", v.num)
	case '$':
		if v.null {
			return "null bulk string"
		}
		return fmt.Sprintf("bulk string %q", v.str)
	case '*':
		if v.null {
			return "null array"
		}
		return "array " + v.short()
	}
	return "?"
}

// short is a compact form used inside arrays.
func (v value) short() string {
	switch v.kind {
	case '+':
		return "+" + strconv.Quote(v.str)
	case '-':
		return "(error " + strconv.Quote(v.str) + ")"
	case ':':
		return strconv.FormatInt(v.num, 10)
	case '$':
		if v.null {
			return "nil"
		}
		return strconv.Quote(v.str)
	case '*':
		if v.null {
			return "nil-array"
		}
		parts := make([]string, len(v.arr))
		for i, e := range v.arr {
			parts[i] = e.short()
		}
		return "[" + strings.Join(parts, ", ") + "]"
	}
	return "?"
}

func (v value) encode() []byte {
	var b bytes.Buffer
	v.write(&b)
	return b.Bytes()
}

func (v value) write(b *bytes.Buffer) {
	switch v.kind {
	case '+', '-':
		fmt.Fprintf(b, "%c%s\r\n", v.kind, v.str)
	case ':':
		fmt.Fprintf(b, ":%d\r\n", v.num)
	case '$':
		if v.null {
			b.WriteString("$-1\r\n")
			return
		}
		fmt.Fprintf(b, "$%d\r\n%s\r\n", len(v.str), v.str)
	case '*':
		if v.null {
			b.WriteString("*-1\r\n")
			return
		}
		fmt.Fprintf(b, "*%d\r\n", len(v.arr))
		for _, e := range v.arr {
			e.write(b)
		}
	}
}

// command encodes a command as an array of bulk strings.
func command(args ...string) []byte {
	return bulks(args...).encode()
}

// countingReader counts the bytes taken from the connection, so fake
// replicas can report replication offsets.
type countingReader struct {
	r *bufio.Reader
	n int64
}

func newReader(r io.Reader) *countingReader {
	return &countingReader{r: bufio.NewReader(r)}
}

func (c *countingReader) line() (string, error) {
	s, err := c.r.ReadString('\n')
	c.n += int64(len(s))
	if err != nil {
		if s != "" {
			return s, fmt.Errorf("got %q and then %v", s, err)
		}
		return s, err
	}
	if !strings.HasSuffix(s, "\r\n") {
		return s, fmt.Errorf("line %q must end with \\r\\n", s)
	}
	return s[:len(s)-2], nil
}

func (c *countingReader) read() (value, error) {
	line, err := c.line()
	if err != nil {
		return value{}, err
	}
	if line == "" {
		return value{}, fmt.Errorf("got an empty line; a RESP value starts with +, -, :, $ or *")
	}
	body := line[1:]
	switch line[0] {
	case '+', '-':
		return value{kind: line[0], str: body}, nil
	case ':':
		n, err := strconv.ParseInt(body, 10, 64)
		if err != nil {
			return value{}, fmt.Errorf("bad integer %q", line)
		}
		return integer(n), nil
	case '$':
		n, err := strconv.Atoi(body)
		if err != nil {
			return value{}, fmt.Errorf("bad bulk string length in %q", line)
		}
		if n < 0 {
			return nullBulk(), nil
		}
		buf := make([]byte, n+2)
		k, err := io.ReadFull(c.r, buf)
		c.n += int64(k)
		if err != nil {
			return value{}, fmt.Errorf("bulk string said %d bytes but reading them failed: %v", n, err)
		}
		if string(buf[n:]) != "\r\n" {
			return value{}, fmt.Errorf("bulk string of %d bytes must be followed by \\r\\n, got %q", n, buf)
		}
		return bulkv(string(buf[:n])), nil
	case '*':
		n, err := strconv.Atoi(body)
		if err != nil {
			return value{}, fmt.Errorf("bad array length in %q", line)
		}
		if n < 0 {
			return nullArray(), nil
		}
		v := value{kind: '*', arr: make([]value, 0, n)}
		for i := 0; i < n; i++ {
			e, err := c.read()
			if err != nil {
				return value{}, fmt.Errorf("reading element %d of %d: %v", i+1, n, err)
			}
			v.arr = append(v.arr, e)
		}
		return v, nil
	}
	return value{}, fmt.Errorf("%q does not start with +, -, :, $ or *", line)
}

// readRDB reads a file sent as "$<len>\r\n<bytes>" with no trailing \r\n.
func (c *countingReader) readRDB() ([]byte, error) {
	line, err := c.line()
	if err != nil {
		return nil, err
	}
	if !strings.HasPrefix(line, "$") {
		return nil, fmt.Errorf("expected the RDB file to start with $<length>, got %q", line)
	}
	n, err := strconv.Atoi(line[1:])
	if err != nil || n < 0 {
		return nil, fmt.Errorf("bad RDB length line %q", line)
	}
	buf := make([]byte, n)
	k, err := io.ReadFull(c.r, buf)
	c.n += int64(k)
	if err != nil {
		return nil, fmt.Errorf("RDB said %d bytes but reading them failed: %v", n, err)
	}
	return buf, nil
}

// asStrings returns the elements of an array of bulk strings, or false.
func (v value) asStrings() ([]string, bool) {
	if v.kind != '*' || v.null {
		return nil, false
	}
	out := make([]string, len(v.arr))
	for i, e := range v.arr {
		if e.kind != '$' || e.null {
			return nil, false
		}
		out[i] = e.str
	}
	return out, true
}

func (v value) isCommand(name string) bool {
	ss, ok := v.asStrings()
	return ok && len(ss) > 0 && strings.EqualFold(ss[0], name)
}
