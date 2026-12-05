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
	status    int
	body      string
	requestID string // sent as the "request-id" header, unless it is empty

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
		Tools []struct {
			Type    string
			Name    string
			MaxUses int `json:"max_uses"`
		}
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
		if f.requestID != "" {
			w.Header().Set("request-id", f.requestID)
		}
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
	// The SDK's own error lists the places it looked in for credentials, with
	// their file paths. This error goes to the log, so the list stays out.
	if want := "claude: no working key for the AI model: the SDK found no credentials"; err.Error() != want {
		t.Errorf("error = %q, want %q", err, want)
	}
}

// TestClaudeErrorsLeaveOutWhatTheServiceWrote is an error answer of the
// service. Its message can name an account or repeat a part of the request,
// and the error of the call goes to the log. So the error holds the status,
// the kind of error and the id of the request, and not the message.
func TestClaudeErrorsLeaveOutWhatTheServiceWrote(t *testing.T) {
	const told = "Your credit balance is too low. Ask billing@example.com for the workspace Web Shop."
	body := fmt.Sprintf(`{"type": "error", "error": {"type": "invalid_request_error", "message": %q}}`, told)
	question := coach.Question{Prompt: "p", Schema: map[string]any{"type": "object"}}

	tests := []struct {
		name string
		call func(*coach.Claude) error
	}{
		{"Ask", func(c *coach.Claude) error {
			_, err := c.Ask(context.Background(), question)
			return err
		}},
		{"Search", func(c *coach.Claude) error {
			_, err := c.Search(context.Background(), question)
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := &fakeClaudeAPI{status: http.StatusBadRequest, body: body, requestID: "req_test123"}
			err := tt.call(api.claude(t))
			if err == nil {
				t.Fatal("no error, want one")
			}
			const want = `claude: the service answered with status 400, type "invalid_request_error", request "req_test123"`
			if err.Error() != want {
				t.Errorf("error = %q\nwant    %q", err, want)
			}
		})
	}
}

// searchMessage is the body of a Claude API answer to a web search. blocks
// are the content blocks, as JSON.
func searchMessage(blocks, stopReason string) string {
	return fmt.Sprintf(`{
		"id": "msg_test", "type": "message", "role": "assistant", "model": "claude-opus-5-5",
		"content": [%s],
		"stop_reason": %q, "stop_sequence": null,
		"usage": {"input_tokens": 10, "output_tokens": 20}
	}`, blocks, stopReason)
}

// The content blocks of an answer with a web search. A search is two blocks:
// the model's call of the tool, and the result.
const (
	searchCall = `{"type": "server_tool_use", "id": "srvtoolu_1", "name": "web_search", "input": {"query": "golang tutorial"}}`
	searchHit  = `{"type": "web_search_tool_result", "tool_use_id": "srvtoolu_1", "content": [
		{"type": "web_search_result", "url": "https://go.dev/tour/", "title": "A Tour of Go", "page_age": null, "encrypted_content": "abc"},
		{"type": "web_search_result", "url": "https://gobyexample.com/", "title": "Go by Example", "page_age": "April 30, 2025", "encrypted_content": "def"}
	]}`
	searchMiss = `{"type": "web_search_tool_result", "tool_use_id": "srvtoolu_1",
		"content": {"type": "web_search_tool_result_error", "error_code": "max_uses_exceeded"}}`
	// A model can write a link in its text. Search must not return it.
	searchText = `{"type": "text", "text": "done. See also https://made-up.example/"}`
)

func TestClaudeSearch(t *testing.T) {
	api := &fakeClaudeAPI{
		status: http.StatusOK,
		body:   searchMessage(strings.Join([]string{searchCall, searchHit, searchCall, searchMiss, searchText}, ","), "end_turn"),
	}
	question := coach.Question{System: "You find pages.", Prompt: "The skill to learn: Golang"}

	got, err := api.claude(t).Search(context.Background(), question)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	// Only the pages of the search result count: not the failed search, and
	// not the link in the model's text.
	want := []coach.Page{
		{URL: "https://go.dev/tour/", Title: "A Tour of Go"},
		{URL: "https://gobyexample.com/", Title: "Go by Example"},
	}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("Search = %+v, want %+v", got, want)
	}

	// What went over the wire.
	req := api.request
	if api.path != "/v1/messages" || req.Model != "claude-opus-5-5" {
		t.Errorf("call to %q with model %q, want /v1/messages with the model of the coach", api.path, req.Model)
	}
	if len(req.System) != 1 || req.System[0].Text != "You find pages." ||
		len(req.Messages) != 1 || req.Messages[0].Content[0].Text != "The skill to learn: Golang" {
		t.Errorf("system = %+v, messages = %+v; want the texts of the question", req.System, req.Messages)
	}
	if len(req.Tools) != 1 || req.Tools[0].Type != "web_search_20250305" || req.Tools[0].Name != "web_search" || req.Tools[0].MaxUses != 2 {
		t.Errorf("tools = %+v, want the web search tool with at most 2 searches", req.Tools)
	}
	// The answer of a search is its pages, so no JSON shape is asked for.
	if req.OutputConfig.Effort != "low" || req.OutputConfig.Format.Type != "" {
		t.Errorf("output config = %+v, want low effort and no format", req.OutputConfig)
	}
}

func TestClaudeSearchFails(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
		want   string // a part of the error text
		noKey  bool   // the error is coach.ErrNoKey
	}{
		{"every search failed", http.StatusOK, searchMessage(searchCall+","+searchMiss+","+searchText, "end_turn"),
			"the web search failed: max_uses_exceeded", false},
		{"the model did not search", http.StatusOK, searchMessage(searchText, "end_turn"), "did not search the web", false},
		{"web search is switched off for the account", http.StatusBadRequest,
			`{"type": "error", "error": {"type": "invalid_request_error", "message": "web search is not enabled"}}`, "400", false},
		{"the key is refused", http.StatusUnauthorized,
			`{"type": "error", "error": {"type": "authentication_error", "message": "invalid x-api-key"}}`, "401", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := &fakeClaudeAPI{status: tt.status, body: tt.body}
			got, err := api.claude(t).Search(context.Background(), coach.Question{Prompt: "p"})
			if err == nil {
				t.Fatalf("Search = %+v, want an error", got)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %v, want it to hold %q", err, tt.want)
			}
			if got := errors.Is(err, coach.ErrNoKey); got != tt.noKey {
				t.Errorf("the error is coach.ErrNoKey: %t, want %t (error: %v)", got, tt.noKey, err)
			}
		})
	}
}

// TestClaudeSearchKeepsPagesOfACutOffAnswer checks that pages count also when
// the model was stopped before it finished writing.
func TestClaudeSearchKeepsPagesOfACutOffAnswer(t *testing.T) {
	api := &fakeClaudeAPI{status: http.StatusOK, body: searchMessage(searchCall+","+searchHit, "pause_turn")}
	got, err := api.claude(t).Search(context.Background(), coach.Question{Prompt: "p"})
	if err != nil || len(got) != 2 {
		t.Errorf("Search = %+v, %v; want the two pages", got, err)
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
