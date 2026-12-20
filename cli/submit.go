package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// Limits match the server's: 2 MB of code in all, and no single huge file.
const (
	submitMaxBytes = 2 << 20
	submitMaxFile  = 512 << 10
	submitMaxFiles = 500
)

type submitFile struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

// runSubmit uploads the project's code (what git tracks, plus new files git
// doesn't ignore) for the highest stage it has passed. It's a Pro feature;
// the server decides, and says where to upgrade if needed.
func runSubmit(args []string) error {
	if len(args) > 0 {
		return errors.New("usage: recreate submit (run it inside a project)")
	}
	p, err := findProject()
	if err != nil {
		return err
	}
	c, ok := currentCredential()
	if !ok {
		return errors.New("submitting saves your code to your account. Run `recreate login` first")
	}
	if p.ID == "" {
		return errors.New("this project hasn't been tested yet. Run `recreate test` first")
	}

	// The server needs to know which stages passed, so send any runs that are waiting.
	if _, _, expired := sendRuns(p, c, nil); expired {
		return errors.New("your login has expired or was revoked. Run `recreate logout`, then `recreate login`")
	}

	files, skipped, err := collectFiles(p.dir)
	if err != nil {
		return err
	}
	commit, dirty := gitState(p.dir)
	body := map[string]any{"project_id": p.ID, "commit": commit, "dirty": dirty, "files": files}

	var out struct {
		Stage      int    `json:"stage"`
		StageTitle string `json:"stage_title"`
		Files      int    `json:"files"`
		URL        string `json:"url"`
	}
	err = callAPIWith(&http.Client{Timeout: 2 * time.Minute}, "POST", "/api/submissions", c.Token, body, &out)
	var ae *apiError
	switch {
	case err == nil:
	case errors.As(err, &ae) && ae.Status == 401:
		return errors.New("your login has expired or was revoked. Run `recreate logout`, then `recreate login`")
	case errors.As(err, &ae) && ae.Status == 402:
		var e struct {
			UpgradeURL string `json:"upgrade_url"`
		}
		_ = json.Unmarshal(ae.Body, &e)
		if e.UpgradeURL == "" {
			e.UpgradeURL = siteKey() + "/#pricing"
		}
		return fmt.Errorf("submitting your code is part of Pro. Get Pro at %s", e.UpgradeURL)
	case errors.As(err, &ae) && ae.Code != "":
		return errors.New(strings.TrimSuffix(lowerFirst(ae.Code), "."))
	default:
		return fmt.Errorf("could not reach %s: %v", siteKey(), err)
	}

	for _, s := range skipped {
		fmt.Printf("Skipped %s\n", s)
	}
	note := ""
	if dirty {
		note = ", including uncommitted changes"
	}
	fmt.Printf("Submitted stage %d: %s (%d files%s).\n  %s\n", out.Stage, out.StageTitle, out.Files, note, out.URL)
	return nil
}

// collectFiles reads the files git knows about or would add, leaving out
// recreate's own files, binaries and anything too big.
func collectFiles(dir string) (files []submitFile, skipped []string, err error) {
	cmd := exec.Command("git", "ls-files", "-z", "--cached", "--others", "--exclude-standard")
	cmd.Dir = dir
	raw, err := cmd.Output()
	if err != nil {
		return nil, nil, errors.New("this project isn't a git repository, so recreate can't tell which files are yours. Run `git init` in it first")
	}
	paths := strings.Split(string(raw), "\x00")
	sort.Strings(paths)
	seen := map[string]bool{}
	type sized struct {
		path string
		size int
	}
	var all []sized
	total := 0
	for _, path := range paths {
		if path == "" || seen[path] || path == configName || strings.HasPrefix(path, ".recreate/") {
			continue
		}
		seen[path] = true
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(path)))
		if err != nil {
			continue // deleted but not yet committed
		}
		switch {
		case len(data) > submitMaxFile:
			skipped = append(skipped, path+" (over 512 KB)")
			continue
		case bytes.IndexByte(data[:min(len(data), 8000)], 0) >= 0 || !utf8.Valid(data):
			skipped = append(skipped, path+" (not a text file)")
			continue
		}
		files = append(files, submitFile{Path: path, Content: string(data)})
		all = append(all, sized{path, len(data)})
		total += len(data)
	}
	if len(files) == 0 {
		return nil, skipped, errors.New("there are no files to submit")
	}
	if len(files) > submitMaxFiles {
		return nil, skipped, fmt.Errorf("that's %d files; the limit is %d. Check your .gitignore", len(files), submitMaxFiles)
	}
	if total > submitMaxBytes {
		sort.Slice(all, func(i, j int) bool { return all[i].size > all[j].size })
		var big []string
		for _, f := range all[:min(len(all), 5)] {
			big = append(big, fmt.Sprintf("  %s (%d KB)", f.path, f.size/1024))
		}
		return nil, skipped, fmt.Errorf("that's %d KB of code; the limit is 2 MB. The biggest files:\n%s", total/1024, strings.Join(big, "\n"))
	}
	return files, skipped, nil
}

// gitState is the current commit, and whether there are uncommitted changes.
func gitState(dir string) (commit string, dirty bool) {
	cmd := exec.Command("git", "rev-parse", "HEAD")
	cmd.Dir = dir
	if out, err := cmd.Output(); err == nil {
		commit = strings.TrimSpace(string(out))
	}
	cmd = exec.Command("git", "status", "--porcelain")
	cmd.Dir = dir
	if out, err := cmd.Output(); err == nil {
		// recreate.toml changes on every passed stage; that doesn't count.
		for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
			if line != "" && !strings.HasSuffix(line, configName) && !strings.Contains(line, ".recreate/") {
				dirty = true
			}
		}
	}
	return commit, dirty
}

func lowerFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToLower(s[:1]) + s[1:]
}
