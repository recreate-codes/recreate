package main

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// fakeRelease serves version.txt, checksums.txt and this computer's CLI build.
func fakeRelease(t *testing.T, latest string, bin []byte, badSum bool) string {
	t.Helper()
	asset := "recreate-" + runtime.GOOS + "-" + runtime.GOARCH
	if runtime.GOOS == "windows" {
		asset += ".exe"
	}
	sum := sha256.Sum256(bin)
	hexSum := hex.EncodeToString(sum[:])
	if badSum {
		hexSum = hex.EncodeToString(make([]byte, 32))
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/version.txt", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(latest + "\n")) })
	mux.HandleFunc("/checksums.txt", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("abc  recreate-plan9-mips\n" + hexSum + "  " + asset + "\n"))
	})
	mux.HandleFunc("/"+asset, func(w http.ResponseWriter, r *http.Request) { w.Write(bin) })
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	t.Setenv("RECREATE_RELEASE_URL", srv.URL)
	return srv.URL
}

// fakeExecutable makes a stand-in binary and points update at it.
func fakeExecutable(t *testing.T, ver string) string {
	t.Helper()
	exe := filepath.Join(t.TempDir(), "recreate")
	if err := os.WriteFile(exe, []byte("old binary"), 0o755); err != nil {
		t.Fatal(err)
	}
	oldPath, oldVersion := executablePath, version
	executablePath = func() (string, error) { return exe, nil }
	version = ver
	t.Cleanup(func() { executablePath, version = oldPath, oldVersion })
	return exe
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestUpdateReplacesBinary(t *testing.T) {
	exe := fakeExecutable(t, "v0.1.0")
	fakeRelease(t, "v0.2.0", []byte("new binary"), false)
	if err := runUpdate(nil); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, exe); got != "new binary" {
		t.Fatalf("binary = %q", got)
	}
	if fi, _ := os.Stat(exe); runtime.GOOS != "windows" && fi.Mode().Perm() != 0o755 {
		t.Fatalf("mode = %v, want 0755", fi.Mode().Perm())
	}
	entries, _ := os.ReadDir(filepath.Dir(exe))
	if len(entries) != 1 {
		t.Fatalf("left files behind: %v", entries)
	}
}

func TestUpdateWhenCurrentChangesNothing(t *testing.T) {
	exe := fakeExecutable(t, "v0.2.0")
	fakeRelease(t, "v0.2.0", []byte("new binary"), false)
	if err := runUpdate(nil); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, exe); got != "old binary" {
		t.Fatalf("binary changed to %q", got)
	}
}

func TestUpdateCheckOnlyReports(t *testing.T) {
	exe := fakeExecutable(t, "v0.1.0")
	fakeRelease(t, "v0.2.0", []byte("new binary"), false)
	if err := runUpdate([]string{"--check"}); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, exe); got != "old binary" {
		t.Fatalf("--check changed the binary to %q", got)
	}
}

func TestUpdateRejectsBadChecksum(t *testing.T) {
	exe := fakeExecutable(t, "v0.1.0")
	fakeRelease(t, "v0.2.0", []byte("tampered"), true)
	if err := runUpdate(nil); err == nil {
		t.Fatal("expected a checksum error")
	}
	if got := readFile(t, exe); got != "old binary" {
		t.Fatalf("binary changed to %q", got)
	}
}

func TestUpdateDevBuildNeedsForce(t *testing.T) {
	exe := fakeExecutable(t, "dev")
	fakeRelease(t, "v0.2.0", []byte("new binary"), false)
	if err := runUpdate(nil); err == nil {
		t.Fatal("expected dev build to need --force")
	}
	if err := runUpdate([]string{"--force"}); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, exe); got != "new binary" {
		t.Fatalf("binary = %q", got)
	}
}

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"v0.10.0", "v0.9.0", 1},
		{"v1.0.0", "v1.0.0", 0},
		{"v1.0", "v1.0.1", -1},
		{"1.2.3", "v1.2.3", 0},
		{"v2.0.0-rc1", "v1.9.9", 1},
	}
	for _, c := range cases {
		if got := compareVersions(c.a, c.b); got != c.want {
			t.Errorf("compareVersions(%q, %q) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}

func autoSetup(t *testing.T) string {
	t.Helper()
	t.Setenv("RECREATE_CONFIG_DIR", t.TempDir())
	t.Setenv("CI", "")
	t.Setenv("RECREATE_DISABLE_AUTOUPDATE", "")
	exe := fakeExecutable(t, "v0.1.0")
	fakeRelease(t, "v0.2.0", []byte("new binary"), false)
	old := autoUpdateGrace
	autoUpdateGrace = 10 * time.Second
	t.Cleanup(func() { autoUpdateGrace = old })
	return exe
}

func TestAutoUpdateInstallsThenWaitsADay(t *testing.T) {
	exe := autoSetup(t)
	startAutoUpdate()()
	if got := readFile(t, exe); got != "new binary" {
		t.Fatalf("binary = %q", got)
	}
	os.WriteFile(exe, []byte("old binary"), 0o755)
	startAutoUpdate()()
	if got := readFile(t, exe); got != "old binary" {
		t.Fatal("checked again within a day")
	}
}

func TestAutoUpdateOptOut(t *testing.T) {
	exe := autoSetup(t)
	t.Setenv("RECREATE_DISABLE_AUTOUPDATE", "1")
	startAutoUpdate()()
	t.Setenv("RECREATE_DISABLE_AUTOUPDATE", "")
	t.Setenv("CI", "true")
	startAutoUpdate()()
	t.Setenv("CI", "")
	if err := setAutoUpdate("off"); err != nil {
		t.Fatal(err)
	}
	startAutoUpdate()()
	if got := readFile(t, exe); got != "old binary" {
		t.Fatalf("updated while turned off: %q", got)
	}
	setAutoUpdate("on")
	startAutoUpdate()()
	if got := readFile(t, exe); got != "new binary" {
		t.Fatalf("not updated after turning back on: %q", got)
	}
}

func TestAutoUpdateOnlyNotifiesWhenItCantWrite(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs a read-only directory")
	}
	exe := autoSetup(t)
	os.Chmod(filepath.Dir(exe), 0o555)
	t.Cleanup(func() { os.Chmod(filepath.Dir(exe), 0o755) })
	if msg := autoUpdate(); !strings.Contains(msg, "sudo recreate update") {
		t.Fatalf("message = %q", msg)
	}
	if got := readFile(t, exe); got != "old binary" {
		t.Fatalf("binary = %q", got)
	}
}

func TestPackageManagerInstallsAreLeftAlone(t *testing.T) {
	for path, want := range map[string]bool{
		"/opt/homebrew/Cellar/recreate/0.1.0/bin/recreate":    true,
		`C:\Users\a\scoop\apps\recreate\current\recreate.exe`: true,
		"/usr/local/bin/recreate":                             false,
		"/home/a/.local/bin/recreate":                         false,
	} {
		if got := managedByPackageManager(path); got != want {
			t.Errorf("managedByPackageManager(%q) = %v", path, got)
		}
	}
}
