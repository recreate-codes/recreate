package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

//go:embed checks
var checkFiles embed.FS

// apps is one Rust program that holds the test app of every stage. Its
// argument says which one to start.
type apps struct {
	appDir  string
	realRev string
	dir     string
	binary  string
	form    int // the newest stage that the framework is ready for
}

func (a *apps) remove() { os.RemoveAll(a.dir) }

// brokenStage is the first stage whose app doesn't compile, with the
// compiler's errors.
type brokenStage struct {
	stage  int
	errors []string
}

func (b *brokenStage) report() error {
	s := stages[b.stage-1]
	logf(b.stage, "%s / %s", s.Module, s.Title)
	for i, message := range b.errors {
		if i == 3 {
			logf(b.stage, "and %d more", len(b.errors)-i)
			break
		}
		for _, line := range strings.Split(strings.TrimRight(message, "\n"), "\n") {
			logf(b.stage, "%s", line)
		}
	}
	return fmt.Errorf("[stage %d] failed: this stage's app doesn't compile with your framework. "+
		"The errors above name what is missing or looks different", b.stage)
}

// buildApps compiles the learner's project, then the apps for these stages.
//
// If the apps don't compile, the framework doesn't have what the newest stage
// asks for yet. Then buildApps leaves that stage out and writes the others as
// they were before it, so the stages that did work still run. form is the
// newest stage that the framework should be ready for.
func buildApps(appDir, realRev string, from, upTo, form int) (*apps, *brokenStage, error) {
	if realRev == "" {
		if err := build(appDir); err != nil {
			return nil, nil, fmt.Errorf("[build] failed: %v", err)
		}
	}
	dir, err := os.MkdirTemp("", "gpui-apps-")
	if err != nil {
		return nil, nil, fmt.Errorf("tester could not create a temp directory: %v", err)
	}
	a := &apps{appDir: appDir, realRev: realRev, dir: dir}
	var broken *brokenStage
	for from <= upTo {
		errors, err := a.compile(from, upTo, form)
		if err != nil {
			return a, nil, err
		}
		if errors == nil {
			break
		}
		broken = &brokenStage{stage: upTo, errors: errors}
		upTo--
		form = upTo
	}
	a.form = form
	return a, broken, nil
}

// build runs the project's build.sh once, before any stage.
func build(appDir string) error {
	script := filepath.Join(appDir, "build.sh")
	if _, err := os.Stat(script); err != nil {
		fmt.Println("[build] no build.sh, skipping")
		return nil
	}
	cmd := exec.Command("sh", script)
	cmd.Dir = appDir
	out, err := cmd.CombinedOutput()
	for _, line := range strings.Split(strings.TrimRight(string(out), "\n"), "\n") {
		if line != "" {
			fmt.Printf("[build] %s\n", line)
		}
	}
	if err != nil {
		return fmt.Errorf("build.sh exited with %v", err)
	}
	fmt.Println("[build] ok")
	return nil
}

// tag marks a line of an app that only some versions of the framework need.
// See checks/support.rs.
var tag = regexp.MustCompile(`\s*//@(real|(\d+)(?:-(\d+)|\+))$`)

// source returns an app as it looks at stage form, or for the real gpui crate.
func source(text string, form int, real bool) string {
	var lines []string
	for line := range strings.SplitSeq(text, "\n") {
		if m := tag.FindStringSubmatchIndex(line); m != nil {
			part := func(i int) string {
				if m[2*i] < 0 {
					return ""
				}
				return line[m[2*i]:m[2*i+1]]
			}
			if (part(1) == "real") != real {
				continue
			}
			first, _ := strconv.Atoi(part(2))
			last, err := strconv.Atoi(part(3))
			if !real && (form < first || err == nil && form > last) {
				continue
			}
			line = line[:m[0]]
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

// write writes the apps for these stages as a Rust program.
func (a *apps) write(from, upTo, form int) error {
	gpui := fmt.Sprintf("{ path = %q }", a.appDir)
	platform := ""
	if a.realRev != "" {
		git := fmt.Sprintf(`git = "https://github.com/zed-industries/gpui", rev = %q`, a.realRev)
		gpui = "{ " + git + " }"
		platform = "gpui_platform = { " + git + `, features = ["x11"] }`
	}
	manifest := fmt.Sprintf(`[package]
name = "gpui-checks"
version = "0.0.0"
edition = "2024"

[dependencies]
gpui = %s
%s

[workspace]

# As in the learner's project, so that compiled crates can be used again.
[profile.dev]
opt-level = 1

# Nobody debugs these apps, and all of them together need a lot of memory.
[profile.dev.package.gpui-checks]
debug = false
incremental = false
`, gpui, platform)

	var program strings.Builder
	program.WriteString("mod support;\n")
	if upTo >= viewStage {
		program.WriteString("mod counters;\n")
	}
	if upTo >= listStage {
		program.WriteString("mod list;\n")
	}
	for n := from; n <= upTo; n++ {
		fmt.Fprintf(&program, "#[path = \"%s.rs\"]\nmod stage_%d;\n", stages[n-1].Slug, n)
	}
	program.WriteString("\nfn main() {\n    match std::env::args().nth(1).as_deref() {\n")
	for n := from; n <= upTo; n++ {
		fmt.Fprintf(&program, "        Some(\"%d\") => stage_%d::run(),\n", n, n)
	}
	program.WriteString("        other => panic!(\"no such stage: {other:?}\"),\n    }\n}\n")

	src := filepath.Join(a.dir, "src")
	if err := os.MkdirAll(src, 0o755); err != nil {
		return err
	}
	files, err := checkFiles.ReadDir("checks")
	if err != nil {
		return err
	}
	for _, f := range files {
		data, err := checkFiles.ReadFile("checks/" + f.Name())
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(src, f.Name()), []byte(source(string(data), form, a.realRev != "")), 0o644); err != nil {
			return err
		}
	}
	if a.realRev == "" {
		// The container has no network, so the apps have to use the versions
		// that the learner's project uses.
		if lock, err := os.ReadFile(filepath.Join(a.appDir, "Cargo.lock")); err == nil {
			if err := os.WriteFile(filepath.Join(a.dir, "Cargo.lock"), lock, 0o644); err != nil {
				return err
			}
		}
	}
	if err := os.WriteFile(filepath.Join(a.dir, "Cargo.toml"), []byte(manifest), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(src, "main.rs"), []byte(program.String()), 0o644)
}

// compile builds the apps for these stages. If they don't compile, it returns
// the compiler's errors, with those in the newest stage's app first.
func (a *apps) compile(from, upTo, form int) ([]string, error) {
	if err := a.write(from, upTo, form); err != nil {
		return nil, fmt.Errorf("tester could not write its apps: %v", err)
	}
	args := []string{"build", "--quiet", "--message-format=json"}
	if a.realRev == "" {
		args = append(args, "--offline")
	}
	cmd := exec.Command("cargo", args...)
	cmd.Dir = a.dir
	cmd.Env = os.Environ()
	if os.Getenv("CARGO_TARGET_DIR") == "" {
		cmd.Env = append(cmd.Env, "CARGO_TARGET_DIR="+filepath.Join(a.dir, "target"))
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	buildErr := cmd.Run()
	if errors.Is(buildErr, exec.ErrNotFound) {
		return nil, errors.New("cargo isn't installed in this image. Did the Dockerfile change?")
	}

	var newest, others []string
	type span struct {
		File    string `json:"file_name"`
		Primary bool   `json:"is_primary"`
	}
	decoder := json.NewDecoder(&stdout)
	for {
		var line struct {
			Reason     string `json:"reason"`
			Executable string `json:"executable"`
			Message    struct {
				Level    string `json:"level"`
				Rendered string `json:"rendered"`
				Spans    []span `json:"spans"`
			} `json:"message"`
		}
		if err := decoder.Decode(&line); err == io.EOF {
			break
		} else if err != nil {
			return nil, fmt.Errorf("tester could not read cargo's output: %v", err)
		}
		if line.Reason == "compiler-artifact" && line.Executable != "" {
			a.binary = line.Executable
		}
		if line.Reason != "compiler-message" || line.Message.Level != "error" || len(line.Message.Spans) == 0 {
			continue
		}
		inNewest := slices.ContainsFunc(line.Message.Spans, func(s span) bool {
			return s.Primary && filepath.Base(s.File) == stages[upTo-1].Slug+".rs"
		})
		if inNewest {
			newest = append(newest, line.Message.Rendered)
		} else {
			others = append(others, line.Message.Rendered)
		}
	}
	if buildErr == nil {
		return nil, nil
	}
	if len(newest)+len(others) == 0 {
		return nil, fmt.Errorf("[build] cargo could not build the test apps:\n%s", stderr.String())
	}
	return append(newest, others...), nil
}
