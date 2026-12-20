package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// fakeSite is a stand-in for the Worker's CLI endpoints.
type fakeSite struct {
	mu       sync.Mutex
	polls    int
	runs     []run
	failRuns int // answer 503 to this many run uploads first
	reject   bool
	free     bool // answer submissions with 402
	submits  []map[string]any
}

func (f *fakeSite) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	switch r.URL.Path {
	case "/api/cli/device":
		json.NewEncoder(w).Encode(map[string]any{
			"device_code": "dev-secret", "user_code": "ABCD-2345",
			"verification_uri_complete": "http://x/activate?code=ABCD-2345", "interval": 0, "expires_in": 30,
		})
	case "/api/cli/token":
		f.polls++
		if f.polls < 2 {
			w.WriteHeader(400)
			w.Write([]byte(`{"error":"authorization_pending"}`))
			return
		}
		w.Write([]byte(`{"token":"rc_tok","user":{"login":"ada"}}`))
	case "/api/runs":
		if r.Header.Get("Authorization") != "Bearer rc_tok" {
			w.WriteHeader(401)
			return
		}
		if f.failRuns > 0 {
			f.failRuns--
			w.WriteHeader(503)
			return
		}
		if f.reject {
			w.WriteHeader(400)
			w.Write([]byte(`{"error":"Unknown challenge"}`))
			return
		}
		var rr run
		json.NewDecoder(r.Body).Decode(&rr)
		f.runs = append(f.runs, rr)
		w.Write([]byte(`{"ok":true}`))
	case "/api/submissions":
		if f.free {
			w.WriteHeader(402)
			w.Write([]byte(`{"error":"Submitting your code is part of Pro.","upgrade_url":"https://x/#pricing"}`))
			return
		}
		var body map[string]any
		json.NewDecoder(r.Body).Decode(&body)
		f.submits = append(f.submits, body)
		w.Write([]byte(`{"id":"s1","stage":3,"stage_title":"Respond to many PINGs","files":2,"url":"https://x/submission?id=s1"}`))
	case "/api/me":
		w.Write([]byte(`{"user":{"login":"ada","plan":"pro","plan_source":"yearly","renews_at":1800000000}}`))
	case "/api/cli/logout":
		w.Write([]byte(`{"ok":true}`))
	default:
		w.WriteHeader(404)
	}
}

func setup(t *testing.T) (*fakeSite, *project) {
	t.Helper()
	f := &fakeSite{}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	t.Setenv("RECREATE_SITE_URL", srv.URL)
	t.Setenv("RECREATE_CONFIG_DIR", t.TempDir())
	t.Setenv("RECREATE_NO_BROWSER", "1")
	t.Setenv("RECREATE_NO_SYNC", "")
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, ".recreate"), 0o755)
	return f, &project{dir: dir, ID: newProjectID(), Challenge: "kv", Language: "go", Stage: 3}
}

func TestLoginSavesToken(t *testing.T) {
	setup(t)
	if err := runLogin(nil); err != nil {
		t.Fatal(err)
	}
	c, ok := currentCredential()
	if !ok || c.Token != "rc_tok" || c.Login != "ada" {
		t.Fatalf("credential = %+v, %v", c, ok)
	}
	path, _ := credentialsPath()
	if fi, _ := os.Stat(path); fi.Mode().Perm() != 0o600 {
		t.Fatalf("credentials file mode = %v, want 0600", fi.Mode().Perm())
	}
	if err := runLogout(); err != nil {
		t.Fatal(err)
	}
	if _, ok := currentCredential(); ok {
		t.Fatal("still logged in after logout")
	}
}

func TestSyncWithoutLoginSendsNothing(t *testing.T) {
	f, p := setup(t)
	syncRun(p, 3, true)
	if len(f.runs) != 0 {
		t.Fatalf("sent %d runs while logged out", len(f.runs))
	}
}

func TestSyncQueuesWhenServerIsDown(t *testing.T) {
	f, p := setup(t)
	runLogin(nil)
	f.failRuns = 1
	syncRun(p, 3, true)
	if len(f.runs) != 0 {
		t.Fatal("run should not have been accepted")
	}
	data, err := os.ReadFile(filepath.Join(p.dir, ".recreate", pendingName))
	if err != nil || !strings.Contains(string(data), `"stage":3`) {
		t.Fatalf("pending file = %s, %v", data, err)
	}
	syncRun(p, 4, false)
	if len(f.runs) != 2 || f.runs[0].Stage != 3 || !f.runs[0].Passed || f.runs[1].Stage != 4 || f.runs[1].Passed {
		t.Fatalf("runs = %+v", f.runs)
	}
	if f.runs[0].ProjectID != p.ID || f.runs[0].Challenge != "kv" || f.runs[0].Language != "go" {
		t.Fatalf("run fields = %+v", f.runs[0])
	}
	if _, err := os.Stat(filepath.Join(p.dir, ".recreate", pendingName)); !os.IsNotExist(err) {
		t.Fatal("pending file should be gone after a successful sync")
	}
}

func TestSyncDropsRejectedRuns(t *testing.T) {
	f, p := setup(t)
	runLogin(nil)
	f.reject = true
	syncRun(p, 3, true)
	if _, err := os.Stat(filepath.Join(p.dir, ".recreate", pendingName)); !os.IsNotExist(err) {
		t.Fatal("a run the server rejects should not be queued")
	}
}

func TestProjectIDRoundTrip(t *testing.T) {
	_, p := setup(t)
	if err := p.write(); err != nil {
		t.Fatal(err)
	}
	q, err := readProject(p.dir)
	if err != nil || q.ID != p.ID || len(q.ID) != 36 {
		t.Fatalf("read back %+v, %v", q, err)
	}
}
