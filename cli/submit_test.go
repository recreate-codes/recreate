package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// gitProject makes p.dir a git repo with a committed file, a new untracked
// file, an ignored file, a binary and recreate's own files.
func gitProject(t *testing.T, p *project) {
	t.Helper()
	if err := p.write(); err != nil {
		t.Fatal(err)
	}
	write := func(name, body string) {
		os.MkdirAll(filepath.Dir(filepath.Join(p.dir, name)), 0o755)
		if err := os.WriteFile(filepath.Join(p.dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("app/main.go", "package main\n")
	write(".gitignore", ".recreate/\nbuild/\n")
	write(".recreate/tester", "binary")
	git := func(args ...string) {
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"}, args...)...)
		cmd.Dir = p.dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git("init", "-q")
	git("add", ".")
	git("commit", "-q", "-m", "start")
	write("app/new.go", "package main // new\n")
	write("build/out.txt", "ignored")
	write("logo.png", "\x89PNG\x00\x00")
}

func TestSubmitSendsYourFilesOnly(t *testing.T) {
	f, p := setup(t)
	gitProject(t, p)
	runLogin(nil)
	t.Chdir(p.dir)
	if err := runSubmit(nil); err != nil {
		t.Fatal(err)
	}
	if len(f.submits) != 1 {
		t.Fatalf("submits = %d", len(f.submits))
	}
	b := f.submits[0]
	if b["project_id"] != p.ID || b["dirty"] != true || len(b["commit"].(string)) != 40 {
		t.Fatalf("body = %v", b)
	}
	var paths []string
	for _, x := range b["files"].([]any) {
		paths = append(paths, x.(map[string]any)["path"].(string))
	}
	got := strings.Join(paths, ",")
	if got != ".gitignore,app/main.go,app/new.go" {
		t.Fatalf("files = %s", got)
	}
}

func TestSubmitNeedsLogin(t *testing.T) {
	_, p := setup(t)
	gitProject(t, p)
	t.Chdir(p.dir)
	err := runSubmit(nil)
	if err == nil || !strings.Contains(err.Error(), "recreate login") {
		t.Fatalf("err = %v", err)
	}
}

func TestSubmitOnFreePlanPointsToPricing(t *testing.T) {
	f, p := setup(t)
	gitProject(t, p)
	runLogin(nil)
	f.free = true
	t.Chdir(p.dir)
	err := runSubmit(nil)
	if err == nil || !strings.Contains(err.Error(), "part of Pro") || !strings.Contains(err.Error(), "https://x/#pricing") {
		t.Fatalf("err = %v", err)
	}
}

func TestSubmitFlushesWaitingRuns(t *testing.T) {
	f, p := setup(t)
	gitProject(t, p)
	runLogin(nil)
	f.failRuns = 1
	syncRun(p, 3, true) // queued
	t.Chdir(p.dir)
	if err := runSubmit(nil); err != nil {
		t.Fatal(err)
	}
	if len(f.runs) != 1 || f.runs[0].Stage != 3 {
		t.Fatalf("runs = %+v", f.runs)
	}
}

func TestSubmitTooBig(t *testing.T) {
	_, p := setup(t)
	gitProject(t, p)
	for i := range 5 {
		os.WriteFile(filepath.Join(p.dir, "app", "big"+string(rune('a'+i))+".txt"), []byte(strings.Repeat("x", 500<<10)), 0o644)
	}
	_, _, err := collectFiles(p.dir)
	if err == nil || !strings.Contains(err.Error(), "limit is 2 MB") || !strings.Contains(err.Error(), "app/biga.txt") {
		t.Fatalf("err = %v", err)
	}
}

func TestWhoamiShowsPlan(t *testing.T) {
	setup(t)
	runLogin(nil)
	if err := runWhoami(); err != nil {
		t.Fatal(err)
	}
}
