package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"

	"github.com/shehab20089/patchwork-learning-paths/internal/learning"
	"github.com/shehab20089/patchwork-learning-paths/internal/skillgraph"
)

// maxBodyBytes is the largest request body the API reads. No request here
// comes close to it.
const maxBodyBytes = 1 << 20 // 1 MB

// Errors of the API itself. The rules have their own errors in package
// learning.
var (
	errBadRequest  = errors.New("bad request")
	errNoRoute     = errors.New("no such route")
	errWrongMethod = errors.New("method not allowed")
	errCrossOrigin = errors.New("this request comes from a page of another site, and only the pages of this server may change something")
)

func badRequestf(format string, args ...any) error {
	return fmt.Errorf("%w: %s", errBadRequest, fmt.Sprintf(format, args...))
}

func notFoundf(format string, args ...any) error {
	return fmt.Errorf("%w: %s", errNoRoute, fmt.Sprintf(format, args...))
}

// handlerFunc is a handler that returns an error instead of writing the
// error answer itself. handle writes it, so every failure has the same shape.
type handlerFunc func(w http.ResponseWriter, r *http.Request) error

func (a *API) handle(h handlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := h(w, r); err != nil {
			a.writeError(w, r, err)
		}
	})
}

// errorJSON is the body of every failed request.
type errorJSON struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	// Code is a fixed word a program can test for.
	Code string `json:"code"`
	// Message is a sentence for a person.
	Message string `json:"message"`
	// Reason is a second fixed word, for the errors that have more than one
	// cause a screen can explain. Most errors have none.
	Reason string `json:"reason,omitempty"`
}

// writeError maps an error to a status code and writes it as JSON. errors.Is
// looks through the wrapping, so the rules can add details to their errors.
func (a *API) writeError(w http.ResponseWriter, r *http.Request, err error) {
	var status int
	var code, reason string
	var badLink *learning.LinkError
	switch {
	case errors.Is(err, errBadRequest):
		status, code = http.StatusBadRequest, "bad_request"
	// A refused link is an ErrInvalid too, so this case comes first.
	case errors.As(err, &badLink):
		status, code, reason = http.StatusBadRequest, "bad_link", string(badLink.Reason)
	case errors.Is(err, learning.ErrInvalid):
		status, code = http.StatusBadRequest, "invalid"
	case errors.Is(err, errCrossOrigin):
		status, code = http.StatusForbidden, "cross_origin"
	case errors.Is(err, errNoRoute), errors.Is(err, learning.ErrNotFound):
		status, code = http.StatusNotFound, "not_found"
	case errors.Is(err, errWrongMethod):
		status, code = http.StatusMethodNotAllowed, "method_not_allowed"
	case errors.Is(err, learning.ErrNoPath):
		status, code = http.StatusNotFound, "no_path"
	case errors.Is(err, learning.ErrChecksOpen):
		status, code = http.StatusConflict, "checks_open"
	case errors.Is(err, context.Canceled):
		// The caller went away. Nobody reads an answer.
		return
	default:
		status, code = http.StatusInternalServerError, "internal"
	}

	message := err.Error()
	if status == http.StatusInternalServerError {
		// The details go to the log, not to the caller.
		a.log.ErrorContext(r.Context(), "request failed", "method", r.Method, "path", r.URL.Path, "error", err)
		message = "Something went wrong on the server."
	}
	if err := writeJSON(w, status, errorJSON{Error: errorDetail{Code: code, Message: message, Reason: reason}}); err != nil {
		a.log.ErrorContext(r.Context(), "write the error answer", "error", err)
	}
}

// writeJSON writes v as the JSON body of an answer.
func writeJSON(w http.ResponseWriter, status int, v any) error {
	// Encode first: if that fails, no half answer has been sent yet.
	body, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("encode the answer: %w", err)
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	// A failed write means the caller went away. There is nobody to tell.
	_, _ = w.Write(append(body, '\n'))
	return nil
}

// decode reads the JSON body of a request into a T. It refuses fields it
// does not know, so a typo in a field name is an error and not silence.
func decode[T any](w http.ResponseWriter, r *http.Request) (T, error) {
	var none T
	// A pointer tells the body "null" from a body with empty fields: null
	// leaves the pointer nil. Without it, null would be read as a T with
	// nothing filled in, and a call such as "save this profile" would go on.
	var v *T
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&v); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return none, badRequestf("the body is larger than %d bytes", tooLarge.Limit)
		}
		return none, badRequestf("the body is not the JSON this call expects: %v", err)
	}
	if v == nil {
		return none, badRequestf("the body is null, not the JSON this call expects")
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return none, badRequestf("the body holds more than one JSON value")
	}
	return *v, nil
}

// userPattern is what a user id may look like. The id is part of the URL
// and the key of the saved data.
var userPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,39}$`)

// userOf returns the user id in the path of a request.
func userOf(r *http.Request) (string, error) {
	user := r.PathValue("user")
	if !userPattern.MatchString(user) {
		return "", badRequestf("a user id is 1 to 40 lower-case letters, digits or dashes, and does not start with a dash")
	}
	return user, nil
}

// skillOf returns the skill id in the path of a request.
func skillOf(r *http.Request) (skillgraph.ID, error) {
	id, err := strconv.Atoi(r.PathValue("skill"))
	if err != nil {
		return 0, badRequestf("the skill id %q is not a number", r.PathValue("skill"))
	}
	return skillgraph.ID(id), nil
}

// checkOf returns the number of the check in the path of a request.
func checkOf(r *http.Request) (int, error) {
	check, err := strconv.Atoi(r.PathValue("check"))
	if err != nil {
		return 0, badRequestf("the check number %q is not a number", r.PathValue("check"))
	}
	return check, nil
}

// userAndSkill returns the user id and the skill id in the path of a request.
func userAndSkill(r *http.Request) (string, skillgraph.ID, error) {
	user, err := userOf(r)
	if err != nil {
		return "", 0, err
	}
	id, err := skillOf(r)
	if err != nil {
		return "", 0, err
	}
	return user, id, nil
}

// mapSlice converts every item of in with f. The result is never nil, so it
// becomes [] in JSON and not null.
func mapSlice[T, U any](in []T, f func(T) U) []U {
	out := make([]U, 0, len(in))
	for _, v := range in {
		out = append(out, f(v))
	}
	return out
}
