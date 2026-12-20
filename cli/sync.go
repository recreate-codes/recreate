package main

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// run is one `recreate test` result, as sent to POST /api/runs. The code is
// never sent: only which challenge, which stage, and whether it passed.
type run struct {
	ProjectID  string `json:"project_id"`
	Challenge  string `json:"challenge"`
	Language   string `json:"language"`
	Stage      int    `json:"stage"`
	Passed     bool   `json:"passed"`
	At         int64  `json:"at"`
	CLIVersion string `json:"cli_version"`
}

// Runs that couldn't be sent wait here and go with the next run.
const pendingName = "pending-runs.json"
const maxPending = 50

func newProjectID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// syncRun reports a run when the learner is logged in. It never fails the
// test: problems are printed as one line and the run is kept for next time.
func syncRun(p *project, stage int, passed bool) {
	if os.Getenv("RECREATE_NO_SYNC") != "" {
		return
	}
	c, ok := currentCredential()
	if !ok {
		if passed {
			fmt.Println("\nTip: run `recreate login` once to save your progress online.")
		}
		return
	}
	pendingPath := filepath.Join(p.dir, ".recreate", pendingName)
	var queue []run
	if data, err := os.ReadFile(pendingPath); err == nil {
		_ = json.Unmarshal(data, &queue)
	}
	queue = append(queue, run{
		ProjectID: p.ID, Challenge: p.Challenge, Language: p.Language,
		Stage: stage, Passed: passed, At: time.Now().Unix(), CLIVersion: version,
	})

	var left []run
	var lastErr error
	for i, r := range queue {
		err := callAPI("POST", "/api/runs", c.Token, r, nil)
		var ae *apiError
		switch {
		case err == nil:
			continue
		case errors.As(err, &ae) && ae.Status == 401:
			fmt.Println("\nCouldn't save progress: your login expired or was revoked. Run `recreate logout`, then `recreate login`.")
			left = queue[i:]
		case errors.As(err, &ae) && ae.Status != 429 && ae.Status < 500:
			// The server will never accept this one (an unknown challenge, say). Drop it.
			lastErr = err
			continue
		default:
			lastErr = err
			left = queue[i:]
		}
		break
	}

	if len(left) > maxPending {
		left = left[len(left)-maxPending:]
	}
	if len(left) == 0 {
		_ = os.Remove(pendingPath)
	} else if data, err := json.Marshal(left); err == nil {
		_ = os.WriteFile(pendingPath, data, 0o644)
	}

	switch {
	case len(left) == 0 && lastErr == nil:
		fmt.Printf("\nProgress saved · %s/dashboard\n", siteKey())
	case len(left) > 0 && lastErr != nil:
		fmt.Printf("\nCouldn't save progress right now (%v). It will sync on your next run.\n", lastErr)
	case lastErr != nil:
		fmt.Printf("\nCouldn't save progress: %v\n", lastErr)
	}
}
