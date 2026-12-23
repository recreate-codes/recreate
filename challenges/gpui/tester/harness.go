package main

import (
	"bufio"
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
)

//go:embed checks
var checkFiles embed.FS

const (
	stageTimeout = 10 * time.Second
	// mark starts every line the checks print themselves. Other lines come
	// from the learner's code.
	mark = "\x1f"
	// passed is the last line of a check that passed. An exit code isn't
	// enough: a library that ends the process with code 0 must not pass.
	passed = mark + "passed"
)

// checks builds and runs the Rust checks against one crate.
type checks struct {
	appDir  string
	realRev string
	seed    string
	dir     string
	binary  string
}

func (c *checks) run(numbers []int) error {
	if len(numbers) == 0 {
		return errors.New("none of these stages can run against the real gpui crate")
	}
	if c.realRev == "" {
		if err := build(c.appDir); err != nil {
			return fmt.Errorf("[build] failed: %v", err)
		}
	}
	dir, err := os.MkdirTemp("", "gpui-checks-")
	if err != nil {
		return fmt.Errorf("tester could not create a temp directory: %v", err)
	}
	defer os.RemoveAll(dir)
	c.dir = dir

	// The checks for all stages are one program. When it doesn't compile, a
	// stage uses something the crate doesn't have. Drop stages from the end
	// until it compiles, run what is left, then report the first one dropped.
	var broken int
	var diagnostics []string
	for len(numbers) > 0 {
		failedAt, messages, err := c.compile(numbers)
		if err != nil {
			return err
		}
		if messages == nil {
			break
		}
		broken, diagnostics = failedAt, messages
		for len(numbers) > 0 && numbers[len(numbers)-1] >= failedAt {
			numbers = numbers[:len(numbers)-1]
		}
	}
	for _, n := range numbers {
		s := stages[n-1]
		logf(n, "%s / %s", s.Module, s.Title)
		if err := c.runStage(n); err != nil {
			logf(n, "failed: %v", err)
			return fmt.Errorf("[stage %d] repeat these random values with RECREATE_SEED=%s", n, c.seed)
		}
		logf(n, "passed")
	}
	if broken != 0 {
		s := stages[broken-1]
		logf(broken, "%s / %s", s.Module, s.Title)
		for i, message := range diagnostics {
			if i == 3 {
				logf(broken, "and %d more", len(diagnostics)-i)
				break
			}
			for _, line := range strings.Split(strings.TrimRight(message, "\n"), "\n") {
				logf(broken, "%s", line)
			}
		}
		return fmt.Errorf("[stage %d] failed: this stage's test doesn't compile against your crate. "+
			"The errors above name what is missing or has a different signature", broken)
	}
	return nil
}

func logf(stage int, format string, args ...any) {
	fmt.Printf("[stage %d] %s\n", stage, fmt.Sprintf(format, args...))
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

// writeCrate writes the checks for these stages as a Rust program.
func (c *checks) writeCrate(numbers []int) error {
	last := numbers[len(numbers)-1]
	dependency := fmt.Sprintf("{ path = %q }", c.appDir)
	features := []string{}
	if c.realRev != "" {
		dependency = fmt.Sprintf(`{ git = "https://github.com/zed-industries/gpui", rev = %q, default-features = false, features = ["test-support"] }`, c.realRev)
		features = append(features, "real-gpui")
	}
	// The tester's platform implements the traits as they are at this stage.
	for n := 1; n <= last; n++ {
		features = append(features, stages[n-1].Slug)
	}
	var manifest strings.Builder
	fmt.Fprintf(&manifest, "[package]\nname = \"gpui-checks\"\nversion = \"0.0.0\"\nedition = \"2024\"\n\n")
	fmt.Fprintf(&manifest, "[dependencies]\ngpui = %s\n\n[features]\n", dependency)
	quoted := make([]string, len(features))
	for i, f := range features {
		fmt.Fprintf(&manifest, "%s = []\n", f)
		quoted[i] = fmt.Sprintf("%q", f)
	}
	fmt.Fprintf(&manifest, "default = [%s]\n\n[workspace]\n", strings.Join(quoted, ", "))

	var program strings.Builder
	program.WriteString("#![allow(dead_code, unused_imports, deprecated, unexpected_cfgs)]\n\nmod support;\n")
	if c.realRev == "" && last >= numberOf("platform-trait") {
		program.WriteString("mod fake;\n")
	}
	if last >= numberOf("open-a-window") {
		program.WriteString("mod views;\n")
	}
	program.WriteString("mod stages {\n")
	for _, n := range numbers {
		fmt.Fprintf(&program, "    #[path = %q]\n    pub mod stage_%d;\n",
			filepath.Join(c.dir, "src", "stages", stages[n-1].Slug+".rs"), n)
	}
	program.WriteString("}\n\nfn main() {\n    let result = match std::env::args().nth(1).as_deref() {\n")
	for _, n := range numbers {
		fmt.Fprintf(&program, "        Some(\"%d\") => stages::stage_%d::run(),\n", n, n)
	}
	program.WriteString(`        other => Err(format!("no such stage: {other:?}")),
    };
    match result {
        Ok(()) => println!("{}passed", support::MARK),
        Err(why) => println!("{}failed: {why}", support::MARK),
    }
}
`)

	src := filepath.Join(c.dir, "src")
	if err := os.MkdirAll(filepath.Join(src, "stages"), 0o755); err != nil {
		return err
	}
	err := fs.WalkDir(checkFiles, "checks", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := checkFiles.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(src, strings.TrimPrefix(path, "checks/")), data, 0o644)
	})
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(c.dir, "Cargo.toml"), []byte(manifest.String()), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(src, "main.rs"), []byte(program.String()), 0o644)
}

// compile builds the checks for these stages. If they don't compile, it
// returns the first stage at fault and the compiler's errors.
func (c *checks) compile(numbers []int) (int, []string, error) {
	if err := c.writeCrate(numbers); err != nil {
		return 0, nil, fmt.Errorf("tester could not write its checks: %v", err)
	}
	args := []string{"build", "--quiet", "--message-format=json"}
	if c.realRev == "" {
		args = append(args, "--offline")
	}
	cmd := exec.Command("cargo", args...)
	cmd.Dir = c.dir
	cmd.Env = os.Environ()
	if os.Getenv("CARGO_TARGET_DIR") == "" {
		cmd.Env = append(cmd.Env, "CARGO_TARGET_DIR="+filepath.Join(c.dir, "target"))
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	buildErr := cmd.Run()
	if errors.Is(buildErr, exec.ErrNotFound) {
		return 0, nil, errors.New("cargo isn't installed in this image. Did the Dockerfile change?")
	}

	// Each error with the first stage it is in, or 0 for a shared file.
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
			return 0, nil, fmt.Errorf("tester could not read cargo's output: %v", err)
		}
		if line.Reason == "compiler-artifact" && line.Executable != "" {
			c.binary = line.Executable
		}
		if line.Reason != "compiler-message" || line.Message.Level != "error" || len(line.Message.Spans) == 0 {
			continue
		}
		e := compileError{text: strings.ReplaceAll(line.Message.Rendered, c.dir+"/src/", "")}
		for _, span := range line.Message.Spans {
			for _, n := range numbers {
				if span.Primary && strings.HasSuffix(span.File, "/stages/"+stages[n-1].Slug+".rs") {
					e.stage = n
				}
			}
		}
		found = append(found, e)
	}
	if buildErr == nil {
		return 0, nil, nil
	}
	if len(found) == 0 {
		return 0, nil, fmt.Errorf("[build] cargo could not build the tests:\n%s", stderr.String())
	}
	// An error in a shared file is the newest stage's: without that stage the
	// file is compiled without the part that needs it.
	at := numbers[len(numbers)-1]
	if !slices.ContainsFunc(found, func(e compileError) bool { return e.stage == 0 }) {
		for _, e := range found {
			at = min(at, e.stage)
		}
	}
	var messages []string
	for _, e := range found {
		if e.stage == at || e.stage == 0 {
			messages = append(messages, e.text)
		}
	}
	return at, messages, nil
}

// runStage runs one stage's check in its own process, so a panic or an
// endless loop ends only that stage.
func (c *checks) runStage(n int) error {
	cmd := exec.Command(c.binary, fmt.Sprint(n))
	cmd.Dir = c.appDir
	if c.realRev != "" {
		cmd.Dir = c.dir
	}
	cmd.Env = append(os.Environ(), "RECREATE_SEED="+c.seed)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	reader, writer, err := os.Pipe()
	if err != nil {
		return fmt.Errorf("tester could not make a pipe: %v", err)
	}
	defer reader.Close()
	cmd.Stdout, cmd.Stderr = writer, writer
	err = cmd.Start()
	writer.Close()
	if err != nil {
		return fmt.Errorf("tester could not start the check: %v", err)
	}
	timer := time.AfterFunc(stageTimeout, func() {
		syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	})

	ok, why := false, ""
	const maxLines = 500
	count := 0
	lines := bufio.NewReader(reader)
	for {
		line, err := lines.ReadString('\n')
		line = strings.TrimRight(line, "\n")
		switch rest, own := strings.CutPrefix(line, mark); {
		case line == passed:
			ok = true
		case own && strings.HasPrefix(rest, "failed: "):
			why = strings.TrimPrefix(rest, "failed: ")
		case own:
			logf(n, "%s", rest)
		case line != "":
			if count++; count <= maxLines {
				fmt.Printf("[your code] %s\n", line)
			}
		}
		if err != nil {
			break
		}
	}
	exit := cmd.Wait()
	timedOut := !timer.Stop()
	switch {
	case ok && exit == nil:
		return nil
	case why != "":
		return errors.New(why)
	case timedOut:
		return fmt.Errorf("it was still running after %v. Does an update keep causing more updates?", stageTimeout)
	case exit == nil:
		return errors.New("the process ended before the test did. Does your code call std::process::exit?")
	case cmd.ProcessState.ExitCode() == 101:
		return errors.New("your code panicked (see the message above)")
	default:
		return fmt.Errorf("the test crashed: %v", exit)
	}
}
