package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Automatic updates work like Claude Code's: while a command runs, recreate
// checks (at most once a day) for a newer release in the background. If one is
// out, it downloads and verifies it and swaps the file on disk. The running
// command is not affected; the new version runs next time. Where the file
// can't be replaced (it needs sudo, or a package manager owns it), it only
// says that an update is out.
//
// Off with RECREATE_DISABLE_AUTOUPDATE=1, `recreate update --auto=off`, in CI,
// and for dev builds.

const autoUpdateEvery = 24 * time.Hour

// How long a finished command waits for a download still in progress before
// giving up on it. Nothing is written until the download is complete, so
// giving up leaves no trace; the next command tries again.
var autoUpdateGrace = 3 * time.Second

var autoUpdateClient = &http.Client{Timeout: time.Minute}

type updateState struct {
	CheckedAt int64  `json:"checked_at"`
	Latest    string `json:"latest,omitempty"`
}

type settings struct {
	AutoUpdate *bool `json:"auto_update,omitempty"`
}

func configFile(name string) (string, error) {
	creds, err := credentialsPath()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(creds), name), nil
}

func readJSON(name string, v any) {
	if path, err := configFile(name); err == nil {
		if data, err := os.ReadFile(path); err == nil {
			_ = json.Unmarshal(data, v)
		}
	}
}

func writeJSON(name string, v any) error {
	path, err := configFile(name)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, _ := json.MarshalIndent(v, "", "  ")
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func setAutoUpdate(value string) error {
	var on bool
	switch value {
	case "on", "true", "yes":
		on = true
	case "off", "false", "no":
	default:
		return fmt.Errorf("--auto takes on or off, not %q", value)
	}
	var s settings
	readJSON("settings.json", &s)
	s.AutoUpdate = &on
	if err := writeJSON("settings.json", s); err != nil {
		return err
	}
	if on {
		fmt.Println("Automatic updates are on.")
	} else {
		fmt.Println("Automatic updates are off. Run `recreate update` to update by hand.")
	}
	return nil
}

func autoUpdateEnabled() bool {
	if version == "dev" || os.Getenv("CI") != "" {
		return false
	}
	if v := os.Getenv("RECREATE_DISABLE_AUTOUPDATE"); v != "" && v != "0" {
		return false
	}
	var s settings
	readJSON("settings.json", &s)
	return s.AutoUpdate == nil || *s.AutoUpdate
}

// managedByPackageManager reports whether exe was installed by Homebrew,
// Scoop or similar, which should do the updating themselves.
func managedByPackageManager(exe string) bool {
	p := strings.ToLower(strings.ReplaceAll(exe, `\`, "/"))
	for _, marker := range []string{"/cellar/", "/homebrew/", "/linuxbrew/", "/scoop/", "/winget/", "/nix/store/"} {
		if strings.Contains(p, marker) {
			return true
		}
	}
	return false
}

func canWriteDir(dir string) bool {
	f, err := os.CreateTemp(dir, ".recreate-write-test-*")
	if err != nil {
		return false
	}
	f.Close()
	os.Remove(f.Name())
	return true
}

// startAutoUpdate begins the background check if it's due, and returns a
// function that main calls before exiting. That function waits briefly for
// the check to finish and prints what happened, if anything, to stderr.
func startAutoUpdate() (finish func()) {
	if !autoUpdateEnabled() {
		return func() {}
	}
	var state updateState
	readJSON("update-state.json", &state)
	if time.Since(time.Unix(state.CheckedAt, 0)) < autoUpdateEvery {
		return func() {}
	}
	done := make(chan string, 1)
	go func() { done <- autoUpdate() }()
	return func() {
		select {
		case msg := <-done:
			if msg != "" {
				fmt.Fprintln(os.Stderr, msg)
			}
		case <-time.After(autoUpdateGrace):
		}
	}
}

// autoUpdate checks for, and installs, a newer release. It returns a note for
// the user, or "" when there's nothing to say.
func autoUpdate() string {
	get := func(url string) ([]byte, error) {
		if path, ok := strings.CutPrefix(url, "file://"); ok {
			return os.ReadFile(path)
		}
		resp, err := autoUpdateClient.Get(url)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("%s: %s", url, resp.Status)
		}
		return io.ReadAll(resp.Body)
	}
	base := releaseURL()
	raw, err := get(base + "/version.txt")
	if err != nil {
		return "" // offline, or GitHub is down: try again next command
	}
	latest := strings.TrimSpace(string(raw))
	// Recorded once this check finishes, however it ends. A check cut short
	// because the command exited first is not recorded, so the next one retries.
	defer writeJSON("update-state.json", updateState{CheckedAt: time.Now().Unix(), Latest: latest})
	if latest == "" || compareVersions(latest, version) <= 0 {
		return ""
	}

	exe, err := executablePath()
	if err != nil {
		return ""
	}
	if managedByPackageManager(exe) {
		return fmt.Sprintf("recreate %s is out (you have %s). Update it with the package manager you installed it with.", latest, version)
	}
	if !canWriteDir(filepath.Dir(exe)) {
		return fmt.Sprintf("recreate %s is out (you have %s). Run `sudo recreate update` to get it.", latest, version)
	}
	bin, err := downloadRelease(base, get)
	if err != nil {
		return ""
	}
	if err := replaceExecutable(exe, bin); err != nil {
		return fmt.Sprintf("recreate %s is out (you have %s), but it couldn't be installed automatically. Run `recreate update` to try again.", latest, version)
	}
	return fmt.Sprintf("recreate updated itself to %s (from %s). The new version runs next time.", latest, version)
}
