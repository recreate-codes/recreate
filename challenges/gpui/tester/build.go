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
	"slices"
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
}

func (a *apps) remove() { os.RemoveAll(a.dir) }

// brokenStage is the first stage whose app doesn't compile.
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
	return fmt.Errorf("[stage %d] failed: this stage's app doesn't compile against your crate. "+
		"The errors above name what is missing or has a different signature", b.stage)
}

// buildApps compiles the learner's project, then the apps for these stages. An
// app that doesn't compile uses something the crate doesn't have: that stage
// and later ones are left out, so the stages before it can still run.
func buildApps(appDir, realRev string, from, upTo int) (*apps, *brokenStage, error) {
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
		found, err := a.compile(from, upTo)
		if err != nil {
			return a, nil, err
		}
		if found == nil {
			break
		}
		broken = found
		upTo = found.stage - 1
	}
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

// write writes the apps for these stages as a Rust program.
func (a *apps) write(from, upTo int) error {
	gpui := fmt.Sprintf("{ path = %q }", a.appDir)
	platform := fmt.Sprintf("{ path = %q }", filepath.Join(a.appDir, "gpui_platform"))
	if a.realRev != "" {
		git := fmt.Sprintf(`git = "https://github.com/zed-industries/gpui", rev = %q`, a.realRev)
		gpui = "{ " + git + " }"
		platform = "{ " + git + `, features = ["x11"] }`
	}
	manifest := fmt.Sprintf(`[package]
name = "gpui-checks"
version = "0.0.0"
edition = "2024"

[dependencies]
gpui = %s
gpui_platform = %s

[workspace]
`, gpui, platform)

	var program strings.Builder
	program.WriteString("mod support;\n")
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
		if err := os.WriteFile(filepath.Join(src, f.Name()), data, 0o644); err != nil {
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
// the first stage at fault.
func (a *apps) compile(from, upTo int) (*brokenStage, error) {
	if err := a.write(from, upTo); err != nil {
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

	// Each error with the stage whose app it is in, or 0 for another file.
	type compileError struct {
		stage int
		text  string
	}
	var found []compileError
	decoder := json.NewDecoder(&stdout)
	for {
		var line struct {
			Reason     string `json:"reason"`
			Executable string `json:"executable"`
			Message    struct {
				Level    string `json:"level"`
				Rendered string `json:"rendered"`
				Spans    []struct {
					File    string `json:"file_name"`
					Primary bool   `json:"is_primary"`
				} `json:"spans"`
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
		e := compileError{text: line.Message.Rendered}
		for _, span := range line.Message.Spans {
			for n := from; n <= upTo; n++ {
				if span.Primary && filepath.Base(span.File) == stages[n-1].Slug+".rs" {
					e.stage = n
				}
			}
		}
		found = append(found, e)
	}
	if buildErr == nil {
		return nil, nil
	}
	if len(found) == 0 {
		return nil, fmt.Errorf("[build] cargo could not build the test apps:\n%s", stderr.String())
	}
	at := upTo
	if !slices.ContainsFunc(found, func(e compileError) bool { return e.stage == 0 }) {
		for _, e := range found {
			at = min(at, e.stage)
		}
	}
	broken := &brokenStage{stage: at}
	for _, e := range found {
		if e.stage == at || e.stage == 0 {
			broken.errors = append(broken.errors, e.text)
		}
	}
	return broken, nil
}
