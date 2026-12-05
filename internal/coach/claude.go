package coach

import (
	"context"
	"fmt"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

// maxAnswerTokens caps one answer of the model. The answers are short, but
// the model's own thinking counts toward the cap too.
const maxAnswerTokens = 8000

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
// every Ask fails, and the coach answers with rules.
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
		return "", fmt.Errorf("claude: %w", err)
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
