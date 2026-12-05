package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

// syncBuffer is a buffer that the server can write its log to while the
// test reads it.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

var listeningURL = regexp.MustCompile(`url=(http://\S+)`)

// start runs the whole program on a free port, with a new database, and
// returns its address. stop ends it the way Ctrl+C does and returns what run
// returned.
func start(t *testing.T, args ...string) (url string, stop func() error) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	var logs syncBuffer
	args = append([]string{
		"-addr", "127.0.0.1:0", // port 0: the system picks a free port
		"-db", filepath.Join(t.TempDir(), "test.db"),
		"-skills", "../../skills.json",
	}, args...)
	done := make(chan error, 1)
	go func() { done <- run(ctx, args, &logs) }()

	// The log line "listening" holds the address the server got.
	deadline := time.Now().Add(10 * time.Second)
	for url == "" {
		select {
		case err := <-done:
			t.Fatalf("run ended before it listened: %v\nlog: %s", err, logs.String())
		default:
		}
		if time.Now().After(deadline) {
			t.Fatalf("the server did not start in time\nlog: %s", logs.String())
		}
		if m := listeningURL.FindStringSubmatch(logs.String()); m != nil {
			url = m[1]
		} else {
			time.Sleep(10 * time.Millisecond)
		}
	}

	stop = func() error {
		cancel()
		select {
		case err := <-done:
			return err
		case <-time.After(15 * time.Second):
			t.Fatal("run did not return after a stop")
			return nil
		}
	}
	return url, stop
}

// call sends one request with a JSON body and returns the status code and
// the body of the answer.
func call(t *testing.T, method, url, body string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	defer res.Body.Close()
	answer, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("%s %s: read the answer: %v", method, url, err)
	}
	return res.StatusCode, string(answer)
}

// TestRun starts the whole program, calls it over HTTP and stops it the way
// Ctrl+C does.
func TestRun(t *testing.T) {
	url, stop := start(t, "-coach-model", "off")

	status, body := call(t, "GET", url+"/api/health", "")
	if status != http.StatusOK || !strings.Contains(body, `"status":"ok"`) {
		t.Errorf("GET /api/health = %d %s, want 200 with status ok", status, body)
	}
	// Without -demo there is no route that makes the coach fail.
	if status, body := call(t, "POST", url+"/api/debug/coach/fail-next", ""); status != http.StatusNotFound {
		t.Errorf("POST fail-next without -demo = %d %s, want 404", status, body)
	}

	if err := stop(); err != nil {
		t.Errorf("run after a stop = %v, want nil", err)
	}
}

// TestRunScreens checks that the program serves the built screens next to
// the API, and says what to do when they are not built.
func TestRunScreens(t *testing.T) {
	const page = "<!doctype html><title>Patchwork</title>"
	dist := t.TempDir()
	if err := os.WriteFile(filepath.Join(dist, "index.html"), []byte(page), 0o644); err != nil {
		t.Fatal(err)
	}

	url, stop := start(t, "-coach-model", "off", "-web", dist)
	// /profile is a screen of the app, not a file: it gets the page too.
	for _, path := range []string{"/", "/profile"} {
		if status, body := call(t, "GET", url+path, ""); status != http.StatusOK || body != page {
			t.Errorf("GET %s = %d %s, want 200 with the page", path, status, body)
		}
	}
	// The API is still there, and an unknown API address stays JSON.
	if status, body := call(t, "GET", url+"/api/health", ""); status != http.StatusOK || !strings.Contains(body, `"status":"ok"`) {
		t.Errorf("GET /api/health = %d %s, want 200 with status ok", status, body)
	}
	if status, body := call(t, "GET", url+"/api/nothing", ""); status != http.StatusNotFound || !strings.Contains(body, `"code":"not_found"`) {
		t.Errorf("GET /api/nothing = %d %s, want 404 as JSON", status, body)
	}
	if err := stop(); err != nil {
		t.Errorf("run after a stop = %v, want nil", err)
	}

	// No built screens: the API works and the start page says how to build.
	url, stop = start(t, "-coach-model", "off", "-web", filepath.Join(dist, "missing"))
	if status, body := call(t, "GET", url+"/", ""); status != http.StatusNotFound || !strings.Contains(body, "npm run build") {
		t.Errorf("GET / without screens = %d %s, want 404 with the build hint", status, body)
	}
	if status, body := call(t, "GET", url+"/api/health", ""); status != http.StatusOK {
		t.Errorf("GET /api/health without screens = %d %s, want 200", status, body)
	}
	if err := stop(); err != nil {
		t.Errorf("run after a stop = %v, want nil", err)
	}
}

// TestRunCoach runs the program with the real Claude client, pointed at a
// stand-in for the Claude API. So the test needs no key and no network, and
// still covers the whole way: route, coach, client, and the fallback.
func TestRunCoach(t *testing.T) {
	asked := 0
	claude := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked++
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{
			"id": "msg_test", "type": "message", "role": "assistant", "model": "claude-opus-5-5",
			"content": [{"type": "text", "text": "{\"summary\": \"Go is the language of your goal.\", \"bridges\": [], \"firstStep\": \"Open the Tour of Go.\"}"}],
			"stop_reason": "end_turn", "stop_sequence": null,
			"usage": {"input_tokens": 10, "output_tokens": 20}
		}`)
	}))
	defer claude.Close()
	// The Claude client reads its address and its key from the environment.
	t.Setenv("ANTHROPIC_BASE_URL", claude.URL)
	t.Setenv("ANTHROPIC_API_KEY", "not-a-real-key")
	t.Setenv("ANTHROPIC_AUTH_TOKEN", "")

	url, stop := start(t, "-demo", "-coach-timeout", "5s")
	user := url + "/api/users/demo"

	// A learner with a goal and a path that holds the whole gap.
	if status, body := call(t, "PUT", user+"/profile", `{"goal": {"template": "go-backend-developer"}}`); status != http.StatusOK {
		t.Fatalf("save the profile = %d %s", status, body)
	}
	_, body := call(t, "GET", user+"/gap", "")
	var gap struct {
		Missing []struct {
			Skill struct {
				ID   int
				Name string
			}
		}
	}
	if err := json.Unmarshal([]byte(body), &gap); err != nil || len(gap.Missing) == 0 {
		t.Fatalf("the gap = %s (%v), want missing skills", body, err)
	}
	var ids []string
	golang := 0
	for _, m := range gap.Missing {
		ids = append(ids, fmt.Sprint(m.Skill.ID))
		if m.Skill.Name == "Golang" {
			golang = m.Skill.ID
		}
	}
	if status, body := call(t, "PUT", user+"/path", `{"skillIds": [`+strings.Join(ids, ",")+`]}`); status != http.StatusOK {
		t.Fatalf("save the path = %d %s", status, body)
	}
	explain := fmt.Sprintf("%s/path/modules/%d/explain", user, golang)

	// Claude answers.
	status, body := call(t, "POST", explain, "")
	if status != http.StatusOK || !strings.Contains(body, `"source":"ai"`) || !strings.Contains(body, "Open the Tour of Go.") {
		t.Fatalf("explain = %d %s, want 200 with Claude's answer", status, body)
	}

	// The next call fails: the same route still answers, now with rules.
	if status, body := call(t, "POST", url+"/api/debug/coach/fail-next", ""); status != http.StatusOK {
		t.Fatalf("fail-next = %d %s, want 200", status, body)
	}
	status, body = call(t, "POST", explain, "")
	if status != http.StatusOK || !strings.Contains(body, `"source":"rules"`) || !strings.Contains(body, `"code":"unavailable"`) {
		t.Errorf("explain after fail-next = %d %s, want 200 with a rule-made answer", status, body)
	}
	if asked != 1 {
		t.Errorf("Claude was asked %d times, want 1: the failed call must not reach it", asked)
	}

	// Retry.
	status, body = call(t, "POST", explain, "")
	if status != http.StatusOK || !strings.Contains(body, `"source":"ai"`) {
		t.Errorf("explain on retry = %d %s, want Claude's answer again", status, body)
	}

	if err := stop(); err != nil {
		t.Errorf("run after a stop = %v, want nil", err)
	}
}

func TestRunFailsOnBadSettings(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{"unknown flag", []string{"-nope"}},
		{"missing skill graph", []string{"-skills", filepath.Join(t.TempDir(), "none.json")}},
		{"database in a missing folder", []string{
			"-skills", "../../skills.json",
			"-db", filepath.Join(t.TempDir(), "missing", "test.db"),
		}},
		{"address that cannot be used", []string{
			"-skills", "../../skills.json",
			"-db", filepath.Join(t.TempDir(), "test.db"),
			"-addr", "not an address",
		}},
		{"no coach model", []string{"-coach-model", ""}},
		{"coach without time", []string{"-coach-timeout", "0s"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := run(context.Background(), tt.args, io.Discard); err == nil {
				t.Error("run succeeded, want an error")
			}
		})
	}
}

func TestRunHelpIsNotAFailure(t *testing.T) {
	var out bytes.Buffer
	if err := run(context.Background(), []string{"-h"}, &out); err != nil {
		t.Errorf("run -h = %v, want nil", err)
	}
	for _, flagName := range []string{"-addr", "-coach-model", "-coach-timeout", "-demo"} {
		if !strings.Contains(out.String(), flagName) {
			t.Errorf("the usage text does not list %s: %s", flagName, out.String())
		}
	}
}
