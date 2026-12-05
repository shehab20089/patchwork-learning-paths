package main

import (
	"bytes"
	"context"
	"io"
	"net/http"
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

// TestRun starts the whole program on a free port, calls it over HTTP and
// stops it the way Ctrl+C does.
func TestRun(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var logs syncBuffer
	args := []string{
		"-addr", "127.0.0.1:0", // port 0: the system picks a free port
		"-db", filepath.Join(t.TempDir(), "test.db"),
		"-skills", "../../skills.json",
	}
	done := make(chan error, 1)
	go func() { done <- run(ctx, args, &logs) }()

	// The log line "listening" holds the address the server got.
	var url string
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

	res, err := http.Get(url + "/api/health")
	if err != nil {
		t.Fatalf("GET /api/health: %v", err)
	}
	body, err := io.ReadAll(res.Body)
	res.Body.Close()
	if err != nil {
		t.Fatalf("read the answer: %v", err)
	}
	if res.StatusCode != http.StatusOK || !strings.Contains(string(body), `"status":"ok"`) {
		t.Errorf("GET /api/health = %d %s, want 200 with status ok", res.StatusCode, body)
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("run after a stop = %v, want nil", err)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("run did not return after a stop")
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
	if !strings.Contains(out.String(), "-addr") {
		t.Errorf("the usage text does not list the flags: %s", out.String())
	}
}
