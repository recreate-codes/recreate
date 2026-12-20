package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const configName = "recreate.toml"

// project is the contents of recreate.toml.
type project struct {
	dir       string
	ID        string // a random UUID that names this project folder on the site
	Challenge string
	Language  string
	Stage     int
}

type stageInfo struct {
	Slug  string `json:"slug"`
	Title string `json:"title"`
}

func (p *project) write() error {
	body := fmt.Sprintf("# Managed by the recreate CLI.\nid = %q\nchallenge = %q\nlanguage = %q\nstage = %d\n",
		p.ID, p.Challenge, p.Language, p.Stage)
	return os.WriteFile(filepath.Join(p.dir, configName), []byte(body), 0o644)
}

// findProject looks for recreate.toml in the current directory and its parents.
func findProject() (*project, error) {
	dir, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	for {
		path := filepath.Join(dir, configName)
		if _, err := os.Stat(path); err == nil {
			return readProject(dir)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return nil, errors.New("no recreate.toml here. Run this inside a project made with `recreate init`")
		}
		dir = parent
	}
}

func readProject(dir string) (*project, error) {
	f, err := os.Open(filepath.Join(dir, configName))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	p := &project{dir: dir}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key, val = strings.TrimSpace(key), strings.Trim(strings.TrimSpace(val), `"`)
		switch key {
		case "id":
			p.ID = val
		case "challenge":
			p.Challenge = val
		case "language":
			p.Language = val
		case "stage":
			p.Stage, _ = strconv.Atoi(val)
		}
	}
	if p.Challenge == "" || p.Language == "" || p.Stage < 1 {
		return nil, fmt.Errorf("%s is missing challenge, language or stage", configName)
	}
	return p, nil
}

func (p *project) stages() ([]stageInfo, error) {
	data, err := os.ReadFile(filepath.Join(p.dir, ".recreate", "stages.json"))
	if err != nil {
		return nil, fmt.Errorf("missing .recreate/stages.json; run `recreate init` again: %v", err)
	}
	var s []stageInfo
	return s, json.Unmarshal(data, &s)
}
