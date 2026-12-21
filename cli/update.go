package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// executablePath is the binary that update replaces. Tests point it elsewhere.
var executablePath = func() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(exe)
}

// runUpdate replaces this binary with the latest release's build for this
// computer, after checking it against the release's checksums.txt.
//
//	recreate update           update if a newer version is out
//	recreate update --check   only say whether one is out
//	recreate update --force   reinstall even if this one looks current
//	recreate update --auto=off|on   turn automatic updates off or back on
func runUpdate(args []string) error {
	check, force := false, false
	for _, a := range args {
		switch a {
		case "--check":
			check = true
		case "--force", "-f":
			force = true
		case "--auto=on", "--auto=off":
			return setAutoUpdate(strings.TrimPrefix(a, "--auto="))
		default:
			return fmt.Errorf("unknown option %q (try --check, --force, --auto=on or --auto=off)", a)
		}
	}

	base := releaseURL()
	latest, err := latestVersion(base)
	if err != nil {
		return err
	}

	newer := version == "dev" || compareVersions(latest, version) > 0
	switch {
	case check && newer:
		fmt.Printf("recreate %s is out (you have %s). Run `recreate update` to get it.\n", latest, version)
		return nil
	case !newer && !force:
		fmt.Printf("recreate %s is the latest version.\n", version)
		return nil
	case check:
		fmt.Printf("recreate %s is the latest version.\n", version)
		return nil
	case version == "dev" && !force:
		return fmt.Errorf("this is a development build; run `recreate update --force` to replace it with %s", latest)
	}

	fmt.Printf("Downloading recreate %s...\n", latest)
	bin, err := downloadRelease(base, download)
	if err != nil {
		return err
	}
	exe, err := executablePath()
	if err != nil {
		return fmt.Errorf("could not find this program's file: %w", err)
	}
	if err := replaceExecutable(exe, bin); err != nil {
		if errors.Is(err, os.ErrPermission) {
			return fmt.Errorf("no permission to replace %s; run the command again with sudo, or reinstall", exe)
		}
		return err
	}
	fmt.Printf("Updated recreate %s → %s.\n", version, latest)
	return nil
}

// latestVersion reads version.txt from the latest release.
func latestVersion(base string) (string, error) {
	raw, err := download(base + "/version.txt")
	if err != nil {
		return "", fmt.Errorf("could not find the latest version: %w", err)
	}
	latest := strings.TrimSpace(string(raw))
	if latest == "" {
		return "", errors.New("the latest release doesn't say its version")
	}
	return latest, nil
}

// downloadRelease fetches this computer's build from the release at base and
// checks it against the release's checksums.txt.
func downloadRelease(base string, get func(string) ([]byte, error)) ([]byte, error) {
	asset := "recreate-" + runtime.GOOS + "-" + runtime.GOARCH
	if runtime.GOOS == "windows" {
		asset += ".exe"
	}
	sums, err := get(base + "/checksums.txt")
	if err != nil {
		return nil, fmt.Errorf("could not download checksums: %w", err)
	}
	want, ok := checksumFor(sums, asset)
	if !ok {
		return nil, fmt.Errorf("the latest release has no build for %s/%s", runtime.GOOS, runtime.GOARCH)
	}
	bin, err := get(base + "/" + asset)
	if err != nil {
		return nil, err
	}
	if got := sha256.Sum256(bin); hex.EncodeToString(got[:]) != want {
		return nil, errors.New("the download doesn't match the release's checksum, so nothing was changed; try again")
	}
	return bin, nil
}

// replaceExecutable writes bin next to exe and swaps it in, so a failed
// download or a full disk never leaves a half-written binary behind.
func replaceExecutable(exe string, bin []byte) error {
	dir := filepath.Dir(exe)
	mode := os.FileMode(0o755)
	if fi, err := os.Stat(exe); err == nil {
		mode = fi.Mode().Perm()
	}
	tmp, err := os.CreateTemp(dir, ".recreate-update-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // no-op once renamed
	if _, err := tmp.Write(bin); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), mode); err != nil {
		return err
	}
	if runtime.GOOS == "windows" {
		// Windows won't overwrite a running .exe but will rename it.
		old := exe + ".old"
		os.Remove(old)
		if err := os.Rename(exe, old); err != nil {
			return err
		}
		if err := os.Rename(tmp.Name(), exe); err != nil {
			os.Rename(old, exe)
			return err
		}
		return nil
	}
	return os.Rename(tmp.Name(), exe)
}

// removeOldExecutable cleans up the copy a Windows update leaves behind.
func removeOldExecutable() {
	if runtime.GOOS != "windows" {
		return
	}
	if exe, err := executablePath(); err == nil {
		os.Remove(exe + ".old")
	}
}

// checksumFor finds name in sha256sum output ("<hex>  <name>" per line).
func checksumFor(sums []byte, name string) (string, bool) {
	sc := bufio.NewScanner(bytes.NewReader(sums))
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) == 2 && strings.TrimPrefix(fields[1], "*") == name {
			return strings.ToLower(fields[0]), true
		}
	}
	return "", false
}

// compareVersions compares versions like v1.2.3 by number, and returns
// -1, 0 or 1. A missing or non-numeric part counts as 0.
func compareVersions(a, b string) int {
	pa, pb := versionParts(a), versionParts(b)
	for i := 0; i < 3; i++ {
		if pa[i] != pb[i] {
			if pa[i] < pb[i] {
				return -1
			}
			return 1
		}
	}
	return 0
}

func versionParts(v string) [3]int {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	v, _, _ = strings.Cut(v, "-") // ignore pre-release suffixes
	var out [3]int
	for i, p := range strings.SplitN(v, ".", 3) {
		out[i], _ = strconv.Atoi(p)
	}
	return out
}
