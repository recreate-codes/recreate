package main

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

func runInit(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: recreate init <challenge> <language> [directory]")
	}
	challenge, language := args[0], args[1]
	dir := fmt.Sprintf("recreate-%s-%s", challenge, language)
	if len(args) > 2 {
		dir = args[2]
	}
	if _, err := os.Stat(dir); err == nil {
		return fmt.Errorf("%s already exists", dir)
	}

	base := releaseURL()
	fmt.Printf("Downloading the %s starter code for %s...\n", language, challenge)
	tmpl, err := download(fmt.Sprintf("%s/template-%s-%s.tar.gz", base, challenge, language))
	if err != nil {
		return fmt.Errorf("could not download the template (is %q a challenge and %q a language?): %v", challenge, language, err)
	}
	// The tester runs inside Docker, which is Linux on every OS.
	testerName := fmt.Sprintf("tester-%s-linux-%s", challenge, runtime.GOARCH)
	tester, err := download(base + "/" + testerName)
	if err != nil {
		return fmt.Errorf("could not download the tester: %v", err)
	}
	stagesJSON, err := download(fmt.Sprintf("%s/stages-%s.json", base, challenge))
	if err != nil {
		return fmt.Errorf("could not download the stage list: %v", err)
	}

	if err := os.MkdirAll(filepath.Join(dir, ".recreate"), 0o755); err != nil {
		return err
	}
	if err := untar(tmpl, dir); err != nil {
		return fmt.Errorf("could not unpack the template: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".recreate", "tester"), tester, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, ".recreate", "stages.json"), stagesJSON, 0o644); err != nil {
		return err
	}
	abs, _ := filepath.Abs(dir)
	p := &project{dir: abs, Challenge: challenge, Language: language, Stage: 1}
	if err := p.write(); err != nil {
		return err
	}
	if err := gitInit(dir); err != nil {
		fmt.Printf("Note: could not create the git repo (%v). Your files are ready anyway.\n", err)
	}

	stages, _ := p.stages()
	fmt.Printf("\nReady in ./%s\n\n", dir)
	if len(stages) > 0 {
		fmt.Printf("Stage 1: %s\n  %s/%s/%s\n\n", stages[0].Title, site(), challenge, stages[0].Slug)
	}
	fmt.Printf("Next:\n  cd %s\n  recreate test\n", dir)
	return nil
}

var httpClient = &http.Client{Timeout: 2 * time.Minute}

func download(url string) ([]byte, error) {
	if path, ok := strings.CutPrefix(url, "file://"); ok {
		return os.ReadFile(path)
	}
	resp, err := httpClient.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", url, resp.Status)
	}
	return io.ReadAll(resp.Body)
}

func untar(data []byte, dest string) error {
	gz, err := gzip.NewReader(strings.NewReader(string(data)))
	if err != nil {
		return err
	}
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		name := filepath.Clean(hdr.Name)
		if name == "." {
			continue
		}
		if strings.HasPrefix(name, "..") || filepath.IsAbs(name) {
			return fmt.Errorf("unsafe path in archive: %s", hdr.Name)
		}
		target := filepath.Join(dest, name)
		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			f, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, os.FileMode(hdr.Mode)&0o755|0o644)
			if err != nil {
				return err
			}
			if _, err := io.Copy(f, tr); err != nil {
				f.Close()
				return err
			}
			f.Close()
		}
	}
}

func gitInit(dir string) error {
	if _, err := exec.LookPath("git"); err != nil {
		return fmt.Errorf("git is not installed")
	}
	steps := [][]string{
		{"init", "-q"},
		{"add", "-A"},
		{"-c", "user.name=re:Create", "-c", "user.email=noreply@recreate.local", "commit", "-q", "-m", "Start the challenge"},
	}
	for _, s := range steps {
		cmd := exec.Command("git", s...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("git %s: %v: %s", s[0], err, out)
		}
	}
	return nil
}
