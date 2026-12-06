// Package coach is the AI coach. It asks a language model for the help the
// rules cannot give: an explanation of a module in terms of what the learner
// already knows, a personal reason for one idea to add to the path, pages on
// the web to learn a module from, and the skills that a text of the learner
// shows they have.
//
// The coach decides nothing. Package learning says what is in a path and
// what may be added. Every model call has a time limit and its answer is
// checked in Go. When the model is off, slow, down or wrong, the caller
// still gets an answer: a basic one made by rules, marked as such.
package coach

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/shehab20089/patchwork-learning-paths/internal/skillgraph"
)

// maxAttempts is how often the coach asks the model for one answer. The
// second attempt is only for an answer that fails the checks.
const maxAttempts = 2

// Model is the language model behind the coach. It is a small interface, so
// the tests can put a fake in its place and the program can wrap the real one
// (see Switch).
type Model interface {
	// Ask sends one question and returns the answer: JSON text that follows
	// the schema of the question.
	Ask(ctx context.Context, q Question) (string, error)
	// Search lets the model search the web for what the question asks, and
	// returns the pages the searches found. What the model writes about them
	// is not returned: only pages that a search really found count. The
	// schema of the question is not used. A search that finds no page is an
	// error.
	Search(ctx context.Context, q Question) ([]Page, error)
}

// Question is one request to the model.
type Question struct {
	System string         // who the model is and how it must answer
	Prompt string         // the question, with the facts it needs
	Schema map[string]any // JSON schema of the answer
}

// Page is one page that a web search found.
type Page struct {
	URL   string
	Title string
}

// ErrNoKey is the error of a Model that has no key for its service, or a key
// the service refuses. A Model wraps it, so the coach can tell the learner
// that asking again does not help.
var ErrNoKey = errors.New("no working key for the AI model")

// Source says who made an answer.
type Source string

// The makers of an answer.
const (
	SourceAI    Source = "ai"    // the model, and the answer passed the checks
	SourceRules Source = "rules" // the rules, as a fallback
)

// Problem says why an answer comes from the rules and not from the model.
type Problem string

// The reasons for a fallback.
const (
	ProblemNone        Problem = ""            // no problem: the model answered
	ProblemOff         Problem = "off"         // the server runs without a model
	ProblemNoKey       Problem = "no_key"      // the server has no working key for the model
	ProblemTimeout     Problem = "timeout"     // the model did not answer in time
	ProblemUnavailable Problem = "unavailable" // the call to the model failed
	ProblemBadAnswer   Problem = "bad_answer"  // the answer did not pass the checks
)

// Message says in one sentence, for the learner, what went wrong.
func (p Problem) Message() string {
	switch p {
	case ProblemNone:
		return ""
	case ProblemOff:
		return "The AI coach is switched off on this server."
	case ProblemNoKey:
		return "The AI coach has no working key on this server."
	case ProblemTimeout:
		return "The AI coach took too long to answer."
	case ProblemBadAnswer:
		return "The AI coach gave an answer that could not be used."
	default:
		return "The AI coach could not be reached."
	}
}

// CanRetry says whether asking again can bring an answer of the model. It
// cannot when the server has no model or no working key: that only changes
// when someone starts the server again.
func (p Problem) CanRetry() bool {
	switch p {
	case ProblemTimeout, ProblemUnavailable, ProblemBadAnswer:
		return true
	default:
		return false
	}
}

// problemOf says which problem a failed call to the model is.
func problemOf(err error) Problem {
	switch {
	case errors.Is(err, ErrNoKey):
		return ProblemNoKey
	case errors.Is(err, context.DeadlineExceeded):
		return ProblemTimeout
	default:
		return ProblemUnavailable
	}
}

// Coach answers with the help of a model, and with rules when the model
// cannot help. It is safe to use from many goroutines.
type Coach struct {
	model   Model // nil when the coach is switched off
	graph   *skillgraph.Graph
	timeout time.Duration
	log     *slog.Logger
}

// New returns a coach. A nil model switches the AI off: every answer then
// comes from the rules. timeout is the time limit for one answer, all
// attempts together. Finding resources takes two steps, a web search and a
// pick, and each step gets this limit.
func New(model Model, g *skillgraph.Graph, timeout time.Duration, log *slog.Logger) *Coach {
	return &Coach{model: model, graph: g, timeout: timeout, log: log}
}

// ask sends a question to the model and decodes the answer into a T. check
// says whether the answer can be used. An answer that fails gets one more
// attempt, and the model is told what was wrong with the first. A call that
// fails gets no second attempt: the model client already retries what is
// worth retrying.
//
// ask is a function and not a method because Go methods cannot have type
// parameters.
func ask[T any](ctx context.Context, c *Coach, what string, q Question, check func(T) error) (T, Problem) {
	var none T
	if c.model == nil {
		return none, ProblemOff
	}
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	prompt := q.Prompt
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		text, err := c.model.Ask(ctx, q)
		if err != nil {
			problem := problemOf(err)
			c.log.WarnContext(ctx, "coach: the model call failed", "for", what, "problem", problem, "error", err)
			return none, problem
		}

		var answer T
		err = decodeAnswer(text, &answer)
		if err == nil {
			err = check(answer)
		}
		if err == nil {
			return answer, ProblemNone
		}
		// The answer itself is not logged: it can repeat what the learner
		// wrote about themselves.
		c.log.WarnContext(ctx, "coach: the answer failed the checks", "for", what, "attempt", attempt, "error", err)
		// The next attempt gets the same question, plus what to fix.
		q.Prompt = fmt.Sprintf("%s\nYour last answer could not be used: %v. Answer again and fix this.\n", prompt, err)
	}
	return none, ProblemBadAnswer
}

// decodeAnswer reads the model's JSON answer. It refuses fields that are not
// in the answer type and anything after the JSON value.
func decodeAnswer(text string, into any) error {
	dec := json.NewDecoder(strings.NewReader(text))
	dec.DisallowUnknownFields()
	if err := dec.Decode(into); err != nil {
		return fmt.Errorf("the answer is not the JSON that was asked for: %w", err)
	}
	// Only the end of the text may follow. More() would not do: it calls a
	// stray "}" or "]" the end of a list and lets it pass.
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return errors.New("the answer has text after its JSON value")
	}
	return nil
}

// checkText reports whether a text of an answer is filled in and not longer
// than limit characters.
func checkText(name, text string, limit int) error {
	switch n := utf8.RuneCountInString(strings.TrimSpace(text)); {
	case n == 0:
		return fmt.Errorf("%s is empty", name)
	case n > limit:
		return fmt.Errorf("%s has %d characters, the limit is %d", name, n, limit)
	}
	return nil
}

// object returns the JSON schema of an object in which every property is
// required and no other property is allowed.
func object(properties map[string]any) map[string]any {
	required := make([]string, 0, len(properties))
	for name := range properties {
		required = append(required, name)
	}
	// Map order is random in Go. Sort, so the same question is always the
	// same bytes.
	slices.Sort(required)
	return map[string]any{
		"type":                 "object",
		"properties":           properties,
		"required":             required,
		"additionalProperties": false,
	}
}

// str returns the JSON schema of a string, with a note for the model on
// what to write in it.
func str(description string) map[string]any {
	return map[string]any{"type": "string", "description": description}
}
