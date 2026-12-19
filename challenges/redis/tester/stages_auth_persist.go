package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ---- Authentication ----

// userProp finds a property in an ACL GETUSER reply, which is a flat array
// of name, value, name, value...
func userProp(v value, name string) (value, error) {
	if v.kind != '*' || v.null {
		return value{}, fmt.Errorf("expected an array of property names and values, got %s", v)
	}
	for i := 0; i+1 < len(v.arr); i += 2 {
		if v.arr[i].kind == '$' && v.arr[i].str == name {
			return v.arr[i+1], nil
		}
	}
	return value{}, fmt.Errorf("expected the reply to include the property %q, got %s", name, v.short())
}

func checkUser(fn func(flags, passwords value) error, needPasswords bool) func(value) error {
	return func(v value) error {
		flags, err := userProp(v, "flags")
		if err != nil {
			return err
		}
		if _, ok := flags.asStrings(); !ok {
			return fmt.Errorf("expected flags to be an array of bulk strings, got %s", flags)
		}
		var pw value
		if needPasswords {
			if pw, err = userProp(v, "passwords"); err != nil {
				return err
			}
			if _, ok := pw.asStrings(); !ok {
				return fmt.Errorf("expected passwords to be an array of bulk strings, got %s", pw)
			}
		}
		return fn(flags, pw)
	}
}

func has(v value, s string) bool {
	ss, _ := v.asStrings()
	for _, x := range ss {
		if x == s {
			return true
		}
	}
	return false
}

func sha(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func stageWhoami(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	return c.expect(bulkv("default"), "ACL", "WHOAMI")
}

func stageGetuser(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	return c.check(checkUser(func(value, value) error { return nil }, false), "ACL", "GETUSER", "default")
}

func stageNopass(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	return c.check(checkUser(func(flags, _ value) error {
		if !has(flags, "nopass") {
			return fmt.Errorf("expected flags to include \"nopass\", got %s", flags.short())
		}
		return nil
	}, false), "ACL", "GETUSER", "default")
}

func stagePasswords(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	return c.check(checkUser(func(flags, pw value) error {
		if !has(flags, "nopass") {
			return fmt.Errorf("expected flags to include \"nopass\", got %s", flags.short())
		}
		if len(pw.arr) != 0 {
			return fmt.Errorf("expected passwords to be an empty array, got %s", pw.short())
		}
		return nil
	}, true), "ACL", "GETUSER", "default")
}

func stageSetPassword(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	pass := word() + "-" + word()
	if err := c.expect(okv, "ACL", "SETUSER", "default", ">"+pass); err != nil {
		return err
	}
	return c.check(checkUser(func(flags, pw value) error {
		if has(flags, "nopass") {
			return fmt.Errorf("setting a password should remove the nopass flag, got flags %s", flags.short())
		}
		if !pw.equal(bulks(sha(pass))) {
			return fmt.Errorf("expected passwords to be [%q], the SHA-256 of %q in hex, got %s", sha(pass), pass, pw.short())
		}
		return nil
	}, true), "ACL", "GETUSER", "default")
}

func stageAuth(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	pass := word() + "-" + word()
	if err := c.expect(okv, "ACL", "SETUSER", "default", ">"+pass); err != nil {
		return err
	}
	if err := c.expectErr("WRONGPASS", "AUTH", "default", "wrong-"+pass); err != nil {
		return err
	}
	return c.expect(okv, "AUTH", "default", pass)
}

func stageRequireAuth(h *harness) error {
	if err := h.start(); err != nil {
		return err
	}
	first, err := h.connect("client 1")
	if err != nil {
		return err
	}
	pass := word() + "-" + word()
	if err := first.expect(okv, "ACL", "SETUSER", "default", ">"+pass); err != nil {
		return err
	}
	// A connection that was already logged in stays logged in.
	if err := first.expect(bulkv("default"), "ACL", "WHOAMI"); err != nil {
		return err
	}
	second, err := h.connect("client 2")
	if err != nil {
		return err
	}
	if err := second.expectErr("NOAUTH", "ACL", "WHOAMI"); err != nil {
		return err
	}
	return second.expectErr("NOAUTH", "GET", "k")
}

func stageLogIn(h *harness) error {
	if err := h.start(); err != nil {
		return err
	}
	first, err := h.connect("client 1")
	if err != nil {
		return err
	}
	pass := word() + "-" + word()
	if err := first.expect(okv, "ACL", "SETUSER", "default", ">"+pass); err != nil {
		return err
	}
	second, err := h.connect("client 2")
	if err != nil {
		return err
	}
	if err := second.expectErr("NOAUTH", "PING"); err != nil {
		return err
	}
	if err := second.expectErr("WRONGPASS", "AUTH", "default", "nope"); err != nil {
		return err
	}
	if err := second.expect(okv, "AUTH", "default", pass); err != nil {
		return err
	}
	if err := second.expect(pongv, "PING"); err != nil {
		return err
	}
	return second.expect(bulkv("default"), "ACL", "WHOAMI")
}

// ---- RDB persistence ----

type rdbKey struct {
	key, val string
	// expireMS, if set, is written with the FC opcode; expireS with FD.
	expireMS int64
	expireS  int64
}

func rdbLen(b *bytes.Buffer, n int) {
	switch {
	case n < 1<<6:
		b.WriteByte(byte(n))
	case n < 1<<14:
		b.WriteByte(byte(0x40 | n>>8))
		b.WriteByte(byte(n))
	default:
		b.WriteByte(0x80)
		binary.Write(b, binary.BigEndian, uint32(n))
	}
}

func rdbStr(b *bytes.Buffer, s string) {
	rdbLen(b, len(s))
	b.WriteString(s)
}

// rdbFile builds an RDB file in the format Redis 7 writes.
func rdbFile(keys []rdbKey) []byte {
	var b bytes.Buffer
	b.WriteString("REDIS0011")
	b.WriteByte(0xFA)
	rdbStr(&b, "redis-ver")
	rdbStr(&b, "7.2.0")
	b.WriteByte(0xFA)
	rdbStr(&b, "redis-bits")
	b.Write([]byte{0xC0, 64})
	b.WriteByte(0xFE)
	b.WriteByte(0)
	b.WriteByte(0xFB)
	expires := 0
	for _, k := range keys {
		if k.expireMS != 0 || k.expireS != 0 {
			expires++
		}
	}
	rdbLen(&b, len(keys))
	rdbLen(&b, expires)
	for _, k := range keys {
		if k.expireMS != 0 {
			b.WriteByte(0xFC)
			binary.Write(&b, binary.LittleEndian, uint64(k.expireMS))
		} else if k.expireS != 0 {
			b.WriteByte(0xFD)
			binary.Write(&b, binary.LittleEndian, uint32(k.expireS))
		}
		b.WriteByte(0) // string type
		rdbStr(&b, k.key)
		rdbStr(&b, k.val)
	}
	b.WriteByte(0xFF)
	b.Write(make([]byte, 8)) // checksum 0 means "not checked"
	return b.Bytes()
}

// startWithRDB writes keys to an RDB file and starts the server on it.
func startWithRDB(h *harness, keys []rdbKey) (*client, error) {
	dir, err := h.tempDir()
	if err != nil {
		return nil, err
	}
	name := word() + ".rdb"
	data := rdbFile(keys)
	if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
		return nil, fmt.Errorf("tester could not write the RDB file: %v", err)
	}
	h.logf("wrote %s (%d bytes, hex %s)", name, len(data), hex.EncodeToString(data))
	return startAndConnect(h, "--dir", dir, "--dbfilename", name)
}

func randomKeys(n int) []rdbKey {
	ks := distinct(n)
	vs := distinct(n)
	out := make([]rdbKey, n)
	for i := range out {
		out[i] = rdbKey{key: ks[i], val: vs[i] + "-value"}
	}
	return out
}

func keyNames(ks []rdbKey) []string {
	var out []string
	for _, k := range ks {
		out = append(out, k.key)
	}
	return out
}

func stageRDBConfig(h *harness) error {
	dir, err := h.tempDir()
	if err != nil {
		return err
	}
	name := word() + ".rdb"
	c, err := startAndConnect(h, "--dir", dir, "--dbfilename", name)
	if err != nil {
		return err
	}
	if err := c.expect(bulks("dir", dir), "CONFIG", "GET", "dir"); err != nil {
		return err
	}
	if err := c.expect(bulks("dbfilename", name), "CONFIG", "GET", "dbfilename"); err != nil {
		return err
	}
	// The file doesn't exist yet, so the server starts empty.
	return c.expect(bulks(), "KEYS", "*")
}

func stageRDBKey(h *harness) error {
	ks := randomKeys(1)
	c, err := startWithRDB(h, ks)
	if err != nil {
		return err
	}
	return c.expect(bulks(ks[0].key), "KEYS", "*")
}

func stageRDBValue(h *harness) error {
	ks := randomKeys(1)
	c, err := startWithRDB(h, ks)
	if err != nil {
		return err
	}
	return c.expect(bulkv(ks[0].val), "GET", ks[0].key)
}

func stageRDBKeys(h *harness) error {
	ks := randomKeys(4)
	c, err := startWithRDB(h, ks)
	if err != nil {
		return err
	}
	return c.expectSet(keyNames(ks), "KEYS", "*")
}

func stageRDBValues(h *harness) error {
	ks := randomKeys(4)
	ks[0].val = strings.Repeat("long value ", 7) // 77 bytes: a 14-bit length
	c, err := startWithRDB(h, ks)
	if err != nil {
		return err
	}
	for _, k := range ks {
		if err := c.expect(bulkv(k.val), "GET", k.key); err != nil {
			return err
		}
	}
	return nil
}

func stageRDBExpiry(h *harness) error {
	ks := randomKeys(4)
	now := time.Now()
	ks[0].expireMS = now.Add(time.Hour).UnixMilli()
	ks[1].expireS = now.Add(time.Hour).Unix()
	ks[2].expireMS = now.Add(-time.Hour).UnixMilli()
	ks[3].expireS = now.Add(-time.Hour).Unix()
	c, err := startWithRDB(h, ks)
	if err != nil {
		return err
	}
	for i, k := range ks {
		want := bulkv(k.val)
		if i >= 2 {
			want = nullBulk()
		}
		if err := c.expect(want, "GET", k.key); err != nil {
			return err
		}
	}
	return nil
}

// ---- AOF persistence ----

type aofOpts struct {
	dir, dirname, filename string
}

func newAOF(h *harness) (aofOpts, error) {
	dir, err := h.tempDir()
	if err != nil {
		return aofOpts{}, err
	}
	return aofOpts{dir: dir, dirname: word() + "dir", filename: word() + ".aof"}, nil
}

func (o aofOpts) args() []string {
	return []string{"--dir", o.dir, "--appendonly", "yes", "--appenddirname", o.dirname,
		"--appendfilename", o.filename, "--appendfsync", "always"}
}

func (o aofOpts) path(name string) string { return filepath.Join(o.dir, o.dirname, name) }

func (o aofOpts) incr() string { return o.filename + ".1.incr.aof" }

// prepare writes a manifest naming incrName and the AOF file with data.
func (o aofOpts) prepare(h *harness, incrName string, data []byte) error {
	if err := os.MkdirAll(filepath.Join(o.dir, o.dirname), 0o755); err != nil {
		return err
	}
	manifest := fmt.Sprintf("file %s seq 1 type i\n", incrName)
	if err := os.WriteFile(o.path(o.filename+".manifest"), []byte(manifest), 0o644); err != nil {
		return err
	}
	h.logf("wrote %s/%s.manifest: %q", o.dirname, o.filename, manifest)
	if err := os.WriteFile(o.path(incrName), data, 0o644); err != nil {
		return err
	}
	h.logf("wrote %s/%s: %q", o.dirname, incrName, data)
	return nil
}

func stageAOFDefaults(h *harness) error {
	c, err := startAndConnect(h)
	if err != nil {
		return err
	}
	cwd, err := filepath.EvalSymlinks(h.appDir)
	if err != nil {
		cwd = h.appDir
	}
	want := [][2]string{
		{"dir", cwd},
		{"appendonly", "no"},
		{"appenddirname", "appendonlydir"},
		{"appendfilename", "appendonly.aof"},
		{"appendfsync", "everysec"},
	}
	for _, w := range want {
		if err := c.expect(bulks(w[0], w[1]), "CONFIG", "GET", w[0]); err != nil {
			return err
		}
	}
	return nil
}

func stageAOFFlags(h *harness) error {
	o, err := newAOF(h)
	if err != nil {
		return err
	}
	c, err := startAndConnect(h, o.args()...)
	if err != nil {
		return err
	}
	want := [][2]string{
		{"dir", o.dir},
		{"appendonly", "yes"},
		{"appenddirname", o.dirname},
		{"appendfilename", o.filename},
		{"appendfsync", "always"},
	}
	for _, w := range want {
		if err := c.expect(bulks(w[0], w[1]), "CONFIG", "GET", w[0]); err != nil {
			return err
		}
	}
	return nil
}

func expectDir(h *harness, path string) error {
	fi, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("expected the directory %s to exist: %v", path, err)
	}
	if !fi.IsDir() {
		return fmt.Errorf("expected %s to be a directory", path)
	}
	h.logf("found the directory %s", path)
	return nil
}

func expectEmptyFile(h *harness, path string) error {
	fi, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("expected the file %s to exist: %v", path, err)
	}
	if fi.Size() != 0 {
		return fmt.Errorf("expected %s to be empty before any writes, but it has %d bytes", path, fi.Size())
	}
	h.logf("found the empty file %s", path)
	return nil
}

func stageAOFDir(h *harness) error {
	o, err := newAOF(h)
	if err != nil {
		return err
	}
	if _, err := startAndConnect(h, o.args()...); err != nil {
		return err
	}
	return expectDir(h, filepath.Join(o.dir, o.dirname))
}

func stageAOFFile(h *harness) error {
	o, err := newAOF(h)
	if err != nil {
		return err
	}
	if _, err := startAndConnect(h, o.args()...); err != nil {
		return err
	}
	if err := expectDir(h, filepath.Join(o.dir, o.dirname)); err != nil {
		return err
	}
	return expectEmptyFile(h, o.path(o.incr()))
}

func stageAOFManifest(h *harness) error {
	o, err := newAOF(h)
	if err != nil {
		return err
	}
	if _, err := startAndConnect(h, o.args()...); err != nil {
		return err
	}
	if err := expectEmptyFile(h, o.path(o.incr())); err != nil {
		return err
	}
	name := o.path(o.filename + ".manifest")
	data, err := os.ReadFile(name)
	if err != nil {
		return fmt.Errorf("expected the manifest %s to exist: %v", name, err)
	}
	want := fmt.Sprintf("file %s seq 1 type i", o.incr())
	for _, line := range strings.Split(string(data), "\n") {
		// Real Redis 8 adds more fields, like "startoffset 0", after these.
		if line == want || strings.HasPrefix(line, want+" ") {
			h.logf("the manifest has the line %q", want)
			if !strings.HasSuffix(string(data), "\n") {
				return fmt.Errorf("the manifest should end with a newline, got %q", data)
			}
			return nil
		}
	}
	return fmt.Errorf("expected the manifest to have the line %q, got %q", want, data)
}

// readAOF parses the commands in an AOF file, leaving out SELECT, which real
// Redis writes before the first command.
func readAOF(path string) ([][]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("could not read %s: %v", path, err)
	}
	r := newReader(bytes.NewReader(data))
	var cmds [][]string
	for r.n < int64(len(data)) {
		v, err := r.read()
		if err != nil {
			return nil, fmt.Errorf("%s is not a list of RESP commands (%v); it holds %q", path, err, data)
		}
		ss, ok := v.asStrings()
		if !ok || len(ss) == 0 {
			return nil, fmt.Errorf("%s should hold commands as arrays of bulk strings, found %s", path, v)
		}
		if strings.EqualFold(ss[0], "SELECT") {
			continue
		}
		cmds = append(cmds, ss)
	}
	return cmds, nil
}

func showCmds(cmds [][]string) string {
	var parts []string
	for _, c := range cmds {
		parts = append(parts, show(c))
	}
	return "[" + strings.Join(parts, "; ") + "]"
}

func expectAOF(h *harness, path string, want [][]string) error {
	got, err := readAOF(path)
	if err != nil {
		return err
	}
	if showCmds(got) != showCmds(want) {
		return fmt.Errorf("expected %s to hold %s, got %s", filepath.Base(path), showCmds(want), showCmds(got))
	}
	h.logf("%s holds %s", filepath.Base(path), showCmds(got))
	return nil
}

// startWithManifest prepares a manifest that names a file other than the
// default, so the server has to read it.
func startWithManifest(h *harness) (*client, string, error) {
	o, err := newAOF(h)
	if err != nil {
		return nil, "", err
	}
	incr := "custom-" + word() + ".aof.1.incr.aof"
	if err := o.prepare(h, incr, nil); err != nil {
		return nil, "", err
	}
	c, err := startAndConnect(h, o.args()...)
	return c, o.path(incr), err
}

func stageAOFWriteOne(h *harness) error {
	c, path, err := startWithManifest(h)
	if err != nil {
		return err
	}
	cmd := []string{"SET", key("k"), word()}
	if err := c.expect(okv, cmd...); err != nil {
		return err
	}
	return expectAOF(h, path, [][]string{cmd})
}

func stageAOFWriteMany(h *harness) error {
	c, path, err := startWithManifest(h)
	if err != nil {
		return err
	}
	set1 := []string{"SET", key("a"), word()}
	set2 := []string{"SET", key("b"), word()}
	if err := c.expect(okv, set1...); err != nil {
		return err
	}
	if err := expectAOF(h, path, [][]string{set1}); err != nil {
		return err
	}
	if err := c.expect(okv, set2...); err != nil {
		return err
	}
	return expectAOF(h, path, [][]string{set1, set2})
}

func stageAOFOnlyWrites(h *harness) error {
	c, path, err := startWithManifest(h)
	if err != nil {
		return err
	}
	k, l := key("k"), key("list")
	writes := [][]string{{"SET", k, "1"}, {"INCR", k}, {"RPUSH", l, "a", "b"}}
	steps := []struct {
		cmd  []string
		want value
	}{
		{writes[0], okv},
		{[]string{"GET", k}, bulkv("1")},
		{[]string{"PING"}, pongv},
		{writes[1], integer(2)},
		{[]string{"ECHO", "hello"}, bulkv("hello")},
		{writes[2], integer(2)},
		{[]string{"LRANGE", l, "0", "-1"}, bulks("a", "b")},
		{[]string{"TYPE", l}, simple("list")},
	}
	for _, s := range steps {
		if err := c.expect(s.want, s.cmd...); err != nil {
			return err
		}
	}
	return expectAOF(h, path, writes)
}

func startWithAOF(h *harness, cmds [][]string) (*client, error) {
	o, err := newAOF(h)
	if err != nil {
		return nil, err
	}
	var data []byte
	for _, c := range cmds {
		data = append(data, command(c...)...)
	}
	if err := o.prepare(h, o.incr(), data); err != nil {
		return nil, err
	}
	return startAndConnect(h, o.args()...)
}

func stageAOFReplayOne(h *harness) error {
	k, v := key("k"), word()
	c, err := startWithAOF(h, [][]string{{"SET", k, v}})
	if err != nil {
		return err
	}
	return c.expect(bulkv(v), "GET", k)
}

func stageAOFReplayMany(h *harness) error {
	a, b, n, l := key("a"), key("b"), key("n"), key("list")
	ws := distinct(3)
	c, err := startWithAOF(h, [][]string{
		{"SET", a, ws[0]},
		{"SET", b, ws[1]},
		{"SET", a, ws[2]},
		{"INCR", n},
		{"INCR", n},
		{"RPUSH", l, "x", "y"},
	})
	if err != nil {
		return err
	}
	if err := c.expect(bulkv(ws[2]), "GET", a); err != nil {
		return err
	}
	if err := c.expect(bulkv(ws[1]), "GET", b); err != nil {
		return err
	}
	if err := c.expect(bulkv("2"), "GET", n); err != nil {
		return err
	}
	if err := c.expect(bulks("x", "y"), "LRANGE", l, "0", "-1"); err != nil {
		return err
	}
	// New writes still go to the same file after a replay.
	return c.expect(integer(3), "INCR", n)
}
