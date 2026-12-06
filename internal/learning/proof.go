package learning

import (
	"cmp"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/shehab20089/patchwork-learning-paths/internal/skillgraph"
)

// MaxLinkLength is the most characters a link can have.
const MaxLinkLength = 2048

// Link is a web address the learner put on one check, to show the work the
// check asks for: a repository, a running app, a certificate.
//
// A link is the learner's own note. Nothing in this program opens the
// address, and a link is not progress: it does not tick its check.
type Link struct {
	Check int // counts from 1
	URL   string
}

// LinkReason is a fixed word for why a link was refused.
type LinkReason string

// The reasons a link can be refused for.
const (
	LinkEmpty   LinkReason = "empty"    // nothing but spaces
	LinkNotWeb  LinkReason = "not_web"  // it does not start with http:// or https://
	LinkTooLong LinkReason = "too_long" // more than MaxLinkLength characters
	// LinkRefused is any other problem, such as a space in the address. A
	// screen has one sentence for all of them.
	LinkRefused LinkReason = ""
)

// LinkError is the error for a link the rules refuse. It is an ErrInvalid
// that also says why: get the reason with errors.As.
type LinkError struct {
	Reason LinkReason
	detail string
}

func (e *LinkError) Error() string { return ErrInvalid.Error() + ": " + e.detail }

// Unwrap makes errors.Is(err, ErrInvalid) true for a LinkError.
func (e *LinkError) Unwrap() error { return ErrInvalid }

// CheckLink reports whether the rules accept a link. It returns the link
// without the spaces around it. The error is a *LinkError.
//
// A link is a web address: it starts with http:// or https://, is at most
// MaxLinkLength characters long and names a host with a dot in it, such as
// example.com. It holds no space, and no user name or password: the link is
// saved and shown as it is, and a password must not end up there.
func CheckLink(raw string) (string, error) {
	link := strings.TrimSpace(raw)
	if link == "" {
		return "", &LinkError{Reason: LinkEmpty, detail: "the link is empty"}
	}
	scheme, _, found := strings.Cut(link, "://")
	if scheme = strings.ToLower(scheme); !found || (scheme != "http" && scheme != "https") {
		return "", &LinkError{Reason: LinkNotWeb, detail: "the link does not start with http:// or https://"}
	}
	if utf8.RuneCountInString(link) > MaxLinkLength {
		return "", &LinkError{
			Reason: LinkTooLong,
			detail: fmt.Sprintf("the link is longer than %d characters", MaxLinkLength),
		}
	}

	refused := func(detail string) (string, error) {
		return "", &LinkError{Reason: LinkRefused, detail: detail}
	}
	if strings.ContainsFunc(link, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) {
		return refused("the link has a space or a line break in it")
	}
	// The error of url.Parse repeats the whole link, so it is not passed on.
	u, err := url.Parse(link)
	switch {
	case err != nil:
		return refused("the link is not a web address")
	case u.User != nil:
		return refused("the link holds a user name or a password")
	case !strings.Contains(strings.Trim(u.Hostname(), "."), "."):
		return refused("the link needs a host with a dot in it, such as example.com")
	}
	return link, nil
}

// SetLink puts a link on one check of a module, or replaces the link that is
// there. Checks count from 1.
//
// Any check can have a link, ticked or not. A link changes nothing else: not
// the tick of the check and not the status of the module.
func (pl *Planner) SetLink(p *Path, id skillgraph.ID, check int, link string) error {
	m, err := pl.checkOf(p, id, check)
	if err != nil {
		return err
	}
	link, err = CheckLink(link)
	if err != nil {
		return err
	}
	if i, found := m.linkAt(check); found {
		m.Links[i].URL = link
	} else {
		m.Links = slices.Insert(m.Links, i, Link{Check: check, URL: link})
	}
	return nil
}

// RemoveLink takes the link off one check of a module. A check without a
// link stays as it is.
func (pl *Planner) RemoveLink(p *Path, id skillgraph.ID, check int) error {
	m, err := pl.checkOf(p, id, check)
	if err != nil {
		return err
	}
	if i, found := m.linkAt(check); found {
		m.Links = slices.Delete(m.Links, i, i+1)
	}
	return nil
}

// linkAt looks for the link of a check. Like slices.BinarySearch, it returns
// where the link is, or where it would go, and whether it is there.
func (m *Module) linkAt(check int) (int, bool) {
	return slices.BinarySearchFunc(m.Links, check, func(l Link, check int) int {
		return cmp.Compare(l.Check, check)
	})
}

// Proof is one check of a path that has a link, with the words of the check.
type Proof struct {
	Module skillgraph.Skill
	Check  int
	Text   string
	URL    string
}
