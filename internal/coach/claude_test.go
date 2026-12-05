package coach_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"github.com/shehab20089/patchwork-learning-paths/internal/coach"
	"github.com/shehab20089/patchwork-learning-paths/internal/coach/coachtest"
)

// fakeClaudeAPI is a web server that stands in for the Claude API, so the
// tests need no key and no network. It answers every call with the given
// status and body, and keeps the last request.
type fakeClaudeAPI struct {
	status int
	body   string

	calls   int
	path    string
	auth    string // the Authorization header
	request struct {
		Model     string
		MaxTokens int `json:"max_tokens"`
		System    []struct{ Text string }
		Messages  []struct {
			Role    string
			Content []struct{ Text string }
		}
		OutputConfig struct {
			Effort string
			Format struct {
				Type   string
				Schema map[string]any
			}
		} `json:"output_config"`
	}
}

// claude returns a Claude model that talks to the fake server.
func (f *fakeClaudeAPI) claude(t *testing.T) *coach.Claude {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.calls++
		f.path = r.URL.Path
		f.auth = r.Header.Get("Authorization")
		body, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(body, &f.request); err != nil {
			t.Errorf("the request body is not JSON: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(f.status)
		io.WriteString(w, f.body)
	}))
	t.Cleanup(server.Close)

	return coach.NewClaude("claude-opus-5-5",
		option.WithBaseURL(server.URL),
		option.WithAPIKey("not-a-real-key"),
		option.WithMaxRetries(0), // a failing test should fail at once
	)
}

// message is the body of a Claude API answer with one text block.
func message(text, stopReason string) string {
	quoted, _ := json.Marshal(text)
	return fmt.Sprintf(`{
		"id": "msg_test", "type": "message", "role": "assistant", "model": "claude-opus-5-5",
		"content": [{"type": "text", "text": %s}],
		"stop_reason": %q, "stop_sequence": null,
		"usage": {"input_tokens": 10, "output_tokens": 20}
	}`, quoted, stopReason)
}

func TestClaudeAsk(t *testing.T) {
	api := &fakeClaudeAPI{status: http.StatusOK, body: message(`{"reason": "ok"}`, "end_turn")}
	question := coach.Question{
		System: "You are the coach.",
		Prompt: "Pick one skill.",
		Schema: map[string]any{"type": "object"},
	}

	got, err := api.claude(t).Ask(context.Background(), question)
	if err != nil {
		t.Fatalf("Ask: %v", err)
	}
	if got != `{"reason": "ok"}` {
		t.Errorf("Ask = %q, want the text of the answer", got)
	}

	// What went over the wire.
	req := api.request
	if api.path != "/v1/messages" || api.auth != "Bearer not-a-real-key" {
		t.Errorf("call to %q with Authorization %q, want /v1/messages with the test key", api.path, api.auth)
	}
	if req.Model != "claude-opus-5-5" || req.MaxTokens <= 0 {
		t.Errorf("model = %q, max_tokens = %d", req.Model, req.MaxTokens)
	}
	if len(req.System) != 1 || req.System[0].Text != "You are the coach." {
		t.Errorf("system = %+v, want the system text of the question", req.System)
	}
	if len(req.Messages) != 1 || req.Messages[0].Role != "user" ||
		len(req.Messages[0].Content) != 1 || req.Messages[0].Content[0].Text != "Pick one skill." {
		t.Errorf("messages = %+v, want one user message with the prompt", req.Messages)
	}
	if req.OutputConfig.Effort != "low" {
		t.Errorf("effort = %q, want low", req.OutputConfig.Effort)
	}
	if req.OutputConfig.Format.Type != "json_schema" || req.OutputConfig.Format.Schema["type"] != "object" {
		t.Errorf("output format = %+v, want the JSON schema of the question", req.OutputConfig.Format)
	}
}

func TestClaudeAskFails(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
		want   string // a part of the error text
		noKey  bool   // the error is coach.ErrNoKey
	}{
		{"the key is refused", http.StatusUnauthorized,
			`{"type": "error", "error": {"type": "authentication_error", "message": "invalid x-api-key"}}`, "401", true},
		{"the service is overloaded", 529,
			`{"type": "error", "error": {"type": "overloaded_error", "message": "Overloaded"}}`, "529", false},
		{"the answer is cut off", http.StatusOK, message(`{"reason": "o`, "max_tokens"), "stopped early: max_tokens", false},
		{"the model refuses", http.StatusOK, message("", "refusal"), "stopped early: refusal", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := &fakeClaudeAPI{status: tt.status, body: tt.body}
			got, err := api.claude(t).Ask(context.Background(), coach.Question{Prompt: "p", Schema: map[string]any{"type": "object"}})
			if err == nil {
				t.Fatalf("Ask = %q, want an error", got)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %v, want it to hold %q", err, tt.want)
			}
			if got := errors.Is(err, coach.ErrNoKey); got != tt.noKey {
				t.Errorf("the error is coach.ErrNoKey: %t, want %t (error: %v)", got, tt.noKey, err)
			}
			if api.calls != 1 {
				t.Errorf("the API was called %d times, want 1", api.calls)
			}
		})
	}
}

// TestClaudeAskWithoutCredentials is a machine with no key and no sign-in.
// The call fails with coach.ErrNoKey, and nothing is sent.
func TestClaudeAskWithoutCredentials(t *testing.T) {
	coachtest.NoCredentials(t)
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		// Not a 401: that would be coach.ErrNoKey for another reason.
		http.Error(w, "this test expects no call", http.StatusInternalServerError)
	}))
	t.Cleanup(server.Close)
	model := coach.NewClaude("claude-opus-5-5", option.WithBaseURL(server.URL), option.WithMaxRetries(0))

	got, err := model.Ask(context.Background(), coach.Question{Prompt: "p", Schema: map[string]any{"type": "object"}})
	if !errors.Is(err, coach.ErrNoKey) {
		t.Fatalf("Ask without credentials = %q, %v; want coach.ErrNoKey", got, err)
	}
	if calls != 0 {
		t.Errorf("the API was called %d times, want 0: without credentials no request is sent", calls)
	}
}

func TestClaudeAskStopsAtTheTimeLimit(t *testing.T) {
	api := &fakeClaudeAPI{status: http.StatusOK, body: message("{}", "end_turn")}
	model := api.claude(t)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // the time is already up
	if _, err := model.Ask(ctx, coach.Question{Prompt: "p", Schema: map[string]any{"type": "object"}}); err == nil {
		t.Error("Ask with a cancelled context succeeded, want an error")
	}
}
