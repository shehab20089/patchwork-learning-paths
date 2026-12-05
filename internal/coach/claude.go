package coach

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

// maxAnswerTokens caps one answer of the model. The answers are short, but
// the model's own thinking counts toward the cap too.
const maxAnswerTokens = 8000

// maxSearches is how often the model may search the web for one question.
// Each search costs money and time, and two are enough for one skill.
const maxSearches = 2

// noCredentialsText is in the error of the SDK when it finds no credentials.
const noCredentialsText = "no Anthropic credentials found"

// Claude is a Model that asks a Claude model through the official SDK.
type Claude struct {
	client anthropic.Client
	model  string
}

// NewClaude returns a Model for the Claude model with the given id, for
// example "claude-opus-5-5".
//
// The SDK finds the credentials itself: the ANTHROPIC_API_KEY environment
// variable, or the sign-in made with "ant auth login". No key passes through
// the flags, the logs or the database of this program. Without credentials
// every Ask fails with ErrNoKey, and the coach answers with rules.
//
// opts are for tests: they point the client at a fake server.
func NewClaude(model string, opts ...option.RequestOption) *Claude {
	return &Claude{client: anthropic.NewClient(opts...), model: model}
}

// Ask sends one question. The model must answer in the JSON shape of the
// schema ("structured output"), and thinks only a little ("low effort"),
// because the questions are small and a learner is waiting.
func (c *Claude) Ask(ctx context.Context, q Question) (string, error) {
	message, err := c.client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     c.model,
		MaxTokens: maxAnswerTokens,
		System:    []anthropic.TextBlockParam{{Text: q.System}},
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(q.Prompt)),
		},
		OutputConfig: anthropic.OutputConfigParam{
			Effort: anthropic.OutputConfigEffortLow,
			Format: anthropic.JSONOutputFormatParam{Schema: q.Schema},
		},
	})
	if err != nil {
		return "", callFailed(err)
	}
	// Any other stop reason means the answer is cut off or refused.
	if message.StopReason != anthropic.StopReasonEndTurn {
		return "", fmt.Errorf("claude: the answer stopped early: %s", message.StopReason)
	}

	// An answer is a list of blocks. Only the text blocks hold the JSON.
	var text strings.Builder
	for _, block := range message.Content {
		if t, ok := block.AsAny().(anthropic.TextBlock); ok {
			text.WriteString(t.Text)
		}
	}
	return text.String(), nil
}

// Search asks the model to search the web and returns the pages the searches
// found. Claude runs the searches on its own side: one call here holds the
// searches and their results.
//
// The pages come from the result blocks of the search tool, not from the text
// the model writes afterwards. A model can write a link that does not exist,
// but it cannot put one into a search result.
func (c *Claude) Search(ctx context.Context, q Question) ([]Page, error) {
	message, err := c.client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     c.model,
		MaxTokens: maxAnswerTokens,
		System:    []anthropic.TextBlockParam{{Text: q.System}},
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(q.Prompt)),
		},
		OutputConfig: anthropic.OutputConfigParam{Effort: anthropic.OutputConfigEffortLow},
		// The basic search tool: the model calls it directly, and each result
		// is a block of its own in the answer.
		Tools: []anthropic.ToolUnionParam{{
			OfWebSearchTool20250305: &anthropic.WebSearchTool20250305Param{
				MaxUses: anthropic.Int(maxSearches),
			},
		}},
	})
	if err != nil {
		return nil, callFailed(err)
	}

	var pages []Page
	var failed []string // the error codes of searches that failed
	for _, block := range message.Content {
		result, ok := block.AsAny().(anthropic.WebSearchToolResultBlock)
		if !ok {
			continue
		}
		// The content of a result is a list of pages, or one error.
		if code := result.Content.ErrorCode; code != "" {
			failed = append(failed, string(code))
			continue
		}
		for _, found := range result.Content.OfWebSearchResultBlockArray {
			pages = append(pages, Page{URL: found.URL, Title: found.Title})
		}
	}
	// The stop reason does not matter here: pages that were found are good,
	// also when the model was cut off while writing about them.
	switch {
	case len(pages) > 0:
		return pages, nil
	case len(failed) > 0:
		return nil, fmt.Errorf("claude: the web search failed: %s", strings.Join(failed, ", "))
	default:
		return nil, errors.New("claude: the model did not search the web")
	}
}

// callFailed turns the error of a call to Claude into the error this package
// reports. A problem with the key becomes ErrNoKey.
//
// Errors go to the log, so the result holds no text from outside this
// program. An error answer of the service carries a message that the service
// wrote, and the SDK's "no credentials" error lists the places it looked in,
// with their file paths. Of an error answer only short facts are kept: the
// status, the kind of error and the id to look the request up with.
func callFailed(err error) error {
	var refused *anthropic.Error
	var network *url.Error
	switch {
	case errors.As(err, &refused):
		text := fmt.Sprintf("the service answered with status %d", refused.StatusCode)
		for _, fact := range [][2]string{
			{"type", string(refused.Type())},
			{"code", string(refused.ErrorCode())},
			{"request", refused.RequestID},
		} {
			if fact[1] != "" {
				text += fmt.Sprintf(", %s %q", fact[0], fact[1])
			}
		}
		if refused.StatusCode == http.StatusUnauthorized {
			return fmt.Errorf("claude: %w: %s", ErrNoKey, text)
		}
		return errors.New("claude: " + text)
	case strings.Contains(err.Error(), noCredentialsText):
		// Without credentials the SDK does not send the request. It keeps the
		// type of that error in an internal package, so errors.Is cannot reach
		// it and the text is all there is to match.
		// TestClaudeAskWithoutCredentials fails when an SDK update changes the
		// text. The coach would then still answer with rules, with the less
		// exact problem "unavailable".
		return fmt.Errorf("claude: %w: the SDK found no credentials", ErrNoKey)
	case errors.As(err, &network), errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
		// No answer came: no connection, or the time ran out. Go wrote this
		// error, and the coach reads the time limit from it.
		return fmt.Errorf("claude: %w", err)
	default:
		return fmt.Errorf("claude: the call failed with an error of type %T", err)
	}
}
