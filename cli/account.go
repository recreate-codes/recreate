package main

import (
	"bytes"
	"encoding/json"
	"errors"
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

// Credentials live in ~/.config/recreate/credentials.json (or
// $XDG_CONFIG_HOME/recreate), one token per site, so a local development
// site and the real one don't overwrite each other.
type credential struct {
	Token string `json:"token"`
	Login string `json:"login"`
}

func credentialsPath() (string, error) {
	if d := os.Getenv("RECREATE_CONFIG_DIR"); d != "" {
		return filepath.Join(d, "credentials.json"), nil
	}
	dir := os.Getenv("XDG_CONFIG_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(home, ".config")
	}
	return filepath.Join(dir, "recreate", "credentials.json"), nil
}

func readCredentials() map[string]credential {
	creds := map[string]credential{}
	path, err := credentialsPath()
	if err != nil {
		return creds
	}
	if data, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(data, &creds)
	}
	return creds
}

func writeCredentials(creds map[string]credential) error {
	path, err := credentialsPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, _ := json.MarshalIndent(creds, "", "  ")
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// currentCredential is the saved login for the site this CLI talks to, if any.
func currentCredential() (credential, bool) {
	c, ok := readCredentials()[siteKey()]
	return c, ok && c.Token != ""
}

func siteKey() string { return strings.TrimRight(site(), "/") }

var apiClient = &http.Client{Timeout: 15 * time.Second}

// apiError is an answer from the server that isn't a 2xx.
type apiError struct {
	Status int
	Code   string
	Body   []byte // the whole answer, for extra fields such as upgrade_url
}

func (e *apiError) Error() string {
	if e.Code != "" {
		return e.Code
	}
	return fmt.Sprintf("server answered %d", e.Status)
}

// callAPI sends a JSON request to the site and decodes a JSON answer into out.
func callAPI(method, path, token string, body, out any) error {
	return callAPIWith(apiClient, method, path, token, body, out)
}

func callAPIWith(client *http.Client, method, path, token string, body, out any) error {
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, siteKey()+path, rd)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "recreate-cli/"+version)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode/100 != 2 {
		var e struct {
			Error string `json:"error"`
		}
		_ = json.Unmarshal(data, &e)
		return &apiError{Status: resp.StatusCode, Code: e.Error, Body: data}
	}
	if out != nil {
		return json.Unmarshal(data, out)
	}
	return nil
}

func runLogin(args []string) error {
	if len(args) > 0 {
		return fmt.Errorf("usage: recreate login")
	}
	if c, ok := currentCredential(); ok {
		fmt.Printf("Already logged in as @%s. Run `recreate logout` first to switch accounts.\n", c.Login)
		return nil
	}
	host, _ := os.Hostname()
	host = strings.TrimSuffix(strings.TrimSuffix(host, ".local"), ".lan")
	var start struct {
		DeviceCode              string `json:"device_code"`
		UserCode                string `json:"user_code"`
		VerificationURI         string `json:"verification_uri"`
		VerificationURIComplete string `json:"verification_uri_complete"`
		Interval                int    `json:"interval"`
		ExpiresIn               int    `json:"expires_in"`
	}
	if err := callAPI("POST", "/api/cli/device", "", map[string]string{"device_name": host}, &start); err != nil {
		return fmt.Errorf("could not reach %s: %v", siteKey(), err)
	}

	fmt.Printf("Your code: %s\n\n", start.UserCode)
	fmt.Printf("Open this page, check the code matches, and press Approve:\n  %s\n\n", start.VerificationURIComplete)
	if openBrowser(start.VerificationURIComplete) == nil {
		fmt.Println("(Opened it in your browser.)")
	}
	fmt.Println("Waiting for approval... (Ctrl-C to cancel)")

	interval := time.Duration(max(start.Interval, 1)) * time.Second
	deadline := time.Now().Add(time.Duration(start.ExpiresIn) * time.Second)
	for time.Now().Before(deadline) {
		time.Sleep(interval)
		var tok struct {
			Token string `json:"token"`
			User  struct {
				Login string `json:"login"`
			} `json:"user"`
		}
		err := callAPI("POST", "/api/cli/token", "", map[string]string{"device_code": start.DeviceCode}, &tok)
		var ae *apiError
		switch {
		case err == nil:
			creds := readCredentials()
			creds[siteKey()] = credential{Token: tok.Token, Login: tok.User.Login}
			if err := writeCredentials(creds); err != nil {
				return fmt.Errorf("logged in, but could not save the token: %v", err)
			}
			fmt.Printf("\nLogged in as @%s. `recreate test` now saves your progress to %s/dashboard\n", tok.User.Login, siteKey())
			return nil
		case errors.As(err, &ae) && ae.Code == "authorization_pending":
			continue
		case errors.As(err, &ae) && ae.Code == "access_denied":
			return errors.New("login was cancelled in the browser")
		case errors.As(err, &ae) && ae.Code == "expired_token":
			return errors.New("the code expired. Run `recreate login` again")
		case errors.As(err, &ae):
			return fmt.Errorf("login failed: %v", err)
		default:
			// A network blip; keep waiting.
		}
	}
	return errors.New("the code expired. Run `recreate login` again")
}

func runLogout() error {
	creds := readCredentials()
	c, ok := creds[siteKey()]
	if !ok {
		fmt.Println("You're not logged in.")
		return nil
	}
	// Revoke on the server too; if that fails the local token is gone anyway,
	// and it can be revoked from the settings page.
	_ = callAPI("POST", "/api/cli/logout", c.Token, nil, nil)
	delete(creds, siteKey())
	if err := writeCredentials(creds); err != nil {
		return err
	}
	fmt.Printf("Logged out @%s.\n", c.Login)
	return nil
}

func runWhoami() error {
	c, ok := currentCredential()
	if !ok {
		fmt.Println("Not logged in. Run `recreate login` to save your progress online.")
		return nil
	}
	var me struct {
		User *struct {
			Login      string `json:"login"`
			Plan       string `json:"plan"`
			PlanSource string `json:"plan_source"`
			RenewsAt   int64  `json:"renews_at"`
			ProUntil   int64  `json:"pro_until"`
		} `json:"user"`
	}
	if err := callAPI("GET", "/api/me", c.Token, nil, &me); err != nil {
		fmt.Printf("@%s (could not check with %s: %v)\n", c.Login, siteKey(), err)
		return nil
	}
	if me.User == nil {
		return errors.New("your login has expired or was revoked. Run `recreate logout`, then `recreate login`")
	}
	plan := "Free"
	if me.User.Plan == "pro" {
		plan = "Pro"
		switch {
		case me.User.PlanSource == "lifetime":
			plan = "Pro, lifetime"
		case me.User.RenewsAt > 0:
			plan = "Pro, renews " + date(me.User.RenewsAt)
		case me.User.ProUntil > 0:
			plan = "Pro until " + date(me.User.ProUntil)
		}
	}
	fmt.Printf("@%s on %s (%s)\n", me.User.Login, siteKey(), plan)
	return nil
}

func date(unix int64) string { return time.Unix(unix, 0).Format("2 Jan 2006") }

func openBrowser(url string) error {
	if os.Getenv("RECREATE_NO_BROWSER") != "" {
		return errors.New("disabled")
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	return cmd.Start()
}
