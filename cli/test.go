package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
)

const dockerInstallURL = "https://docs.docker.com/get-started/get-docker/"

// runTest builds the project's image and runs the tester in it.
// It returns passed=false (and no error) when a stage fails.
func runTest() (bool, error) {
	p, err := findProject()
	if err != nil {
		return false, err
	}
	if err := checkDocker(); err != nil {
		return false, err
	}
	stages, err := p.stages()
	if err != nil {
		return false, err
	}
	tester := filepath.Join(p.dir, ".recreate", "tester")
	if _, err := os.Stat(tester); err != nil {
		return false, fmt.Errorf("missing .recreate/tester; run `recreate init` again")
	}

	// Projects made before progress sync have no id yet.
	if p.ID == "" {
		p.ID = newProjectID()
		if err := p.write(); err != nil {
			return false, err
		}
	}

	image, err := buildImage(p)
	if err != nil {
		return false, err
	}

	run := exec.Command("docker", "run", "--rm",
		"--network", "none",
		"--cpus", "2", "--memory", "1g",
		"-v", p.dir+":/app",
		"-e", "RECREATE_STAGE="+strconv.Itoa(p.Stage),
		image, "/app/.recreate/tester")
	run.Stdout, run.Stderr = os.Stdout, os.Stderr
	if err := run.Run(); err != nil {
		if _, ok := err.(*exec.ExitError); ok {
			fmt.Println("\nNot yet. Read the message above, change your code, and run `recreate test` again.")
			syncRun(p, p.Stage, false)
			return false, nil
		}
		return false, fmt.Errorf("could not run the tests: %v", err)
	}

	if p.Stage >= len(stages) {
		fmt.Printf("\nYou finished all %d stages of %s. Well done!\n", len(stages), p.Challenge)
		syncRun(p, p.Stage, true)
		return true, nil
	}
	passedStage := p.Stage
	p.Stage++
	if err := p.write(); err != nil {
		return true, err
	}
	next := stages[p.Stage-1]
	fmt.Printf("\nStage %d unlocked: %s\n  %s/%s/%s\n", p.Stage, next.Title, site(), p.Challenge, next.Slug)
	syncRun(p, passedStage, true)
	return true, nil
}

func checkDocker() error {
	if _, err := exec.LookPath("docker"); err != nil {
		return fmt.Errorf("re:Create runs your code in Docker, and Docker isn't installed.\nInstall it from %s, start it, then run `recreate test` again", dockerInstallURL)
	}
	if out, err := exec.Command("docker", "info", "--format", "{{.ServerVersion}}").CombinedOutput(); err != nil {
		return fmt.Errorf("Docker is installed but not running. Start Docker, then run `recreate test` again.\n%s", out)
	}
	return nil
}

// buildImage builds the project's Dockerfile. The tag depends on the
// Dockerfile's contents, so Docker's cache makes later runs instant.
func buildImage(p *project) (string, error) {
	df, err := os.ReadFile(filepath.Join(p.dir, "Dockerfile"))
	if err != nil {
		return "", fmt.Errorf("missing Dockerfile: %v", err)
	}
	sum := sha256.Sum256(df)
	image := fmt.Sprintf("recreate-%s-%s:%x", p.Challenge, p.Language, sum[:6])
	if exec.Command("docker", "image", "inspect", image).Run() == nil {
		return image, nil
	}
	fmt.Println("Preparing the test environment (only slow the first time)...")
	build := exec.Command("docker", "build", "-q", "-t", image, p.dir)
	if out, err := build.CombinedOutput(); err != nil {
		return "", fmt.Errorf("docker build failed:\n%s", out)
	}
	return image, nil
}
