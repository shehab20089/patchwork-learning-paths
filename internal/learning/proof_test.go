package learning_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/shehab20089/patchwork-learning-paths/internal/learning"
)

func TestCheckLink(t *testing.T) {
	long := "https://example.com/" + strings.Repeat("a", learning.MaxLinkLength)
	longest := long[:learning.MaxLinkLength]

	accepted := []struct{ name, link, want string }{
		{"a repository", "https://github.com/you/file-tool", "https://github.com/you/file-tool"},
		{"plain http", "http://example.com", "http://example.com"},
		{"spaces around it", "  https://example.com/cv.pdf \n", "https://example.com/cv.pdf"},
		{"a port, a query and a fragment", "https://my-app.example.com:8443/demo?tab=2#top", "https://my-app.example.com:8443/demo?tab=2#top"},
		{"capital letters", "HTTPS://Example.COM/Certificate", "HTTPS://Example.COM/Certificate"},
		{"a host in another script", "https://münchen.example/arbeit", "https://münchen.example/arbeit"},
		{"as long as a link may be", longest, longest},
	}
	for _, tt := range accepted {
		t.Run(tt.name, func(t *testing.T) {
			got, err := learning.CheckLink(tt.link)
			if err != nil || got != tt.want {
				t.Errorf("CheckLink(%q) = %q, %v; want %q", tt.link, got, err, tt.want)
			}
		})
	}

	refused := []struct {
		name, link string
		reason     learning.LinkReason
	}{
		{"nothing", "", learning.LinkEmpty},
		{"only spaces", " \t\n", learning.LinkEmpty},
		{"no scheme", "github.com/you/file-tool", learning.LinkNotWeb},
		{"words", "my project", learning.LinkNotWeb},
		{"a script", "javascript:alert(1)", learning.LinkNotWeb},
		{"a script that looks like a web address", "javascript://example.com/%0Aalert(1)", learning.LinkNotWeb},
		{"a file", "file:///etc/passwd", learning.LinkNotWeb},
		{"mail", "mailto:you@example.com", learning.LinkNotWeb},
		{"another scheme", "ftp://example.com/file", learning.LinkNotWeb},
		{"a scheme without slashes", "https:example.com", learning.LinkNotWeb},
		{"one character too long", long[:learning.MaxLinkLength+1], learning.LinkTooLong},
		{"a space inside", "https://example.com/my work", learning.LinkRefused},
		{"a line break inside", "https://example.com/\nmore", learning.LinkRefused},
		{"a password", "https://you:secret@example.com/", learning.LinkRefused},
		{"a user name", "https://you@example.com/", learning.LinkRefused},
		{"no host", "https:///path", learning.LinkRefused},
		{"a host without a dot", "http://localhost:8080/", learning.LinkRefused},
		{"a host that is only a dot", "https://./", learning.LinkRefused},
		{"a broken escape", "https://example.com/%zz", learning.LinkRefused},
	}
	for _, tt := range refused {
		t.Run(tt.name, func(t *testing.T) {
			got, err := learning.CheckLink(tt.link)
			var bad *learning.LinkError
			if !errors.As(err, &bad) || bad.Reason != tt.reason || got != "" {
				t.Fatalf("CheckLink(%q) = %q, %v; want a LinkError with the reason %q", tt.link, got, err, tt.reason)
			}
			if !errors.Is(err, learning.ErrInvalid) {
				t.Errorf("CheckLink(%q) = %v, want an ErrInvalid too", tt.link, err)
			}
			// The message is shown and logged, so it must not repeat the link.
			if strings.Contains(err.Error(), "secret") {
				t.Errorf("the error %q repeats the link", err)
			}
		})
	}
}

// proofLines returns the proof of a path as "module #check url" lines.
func proofLines(f fixture, p learning.Path) []string {
	var out []string
	for _, proof := range f.pl.View(p).Proof {
		out = append(out, fmt.Sprintf("%s #%d %s", proof.Module.Name, proof.Check, proof.URL))
	}
	return out
}

func TestLinks(t *testing.T) {
	f := newFixture(t)
	l := f.goBackendLearner()
	p := &l.Path
	golang, docker := f.id("Golang"), f.id("Docker")

	if got := f.pl.View(*p).Proof; len(got) != 0 {
		t.Fatalf("a new path has the proof %+v, want none", got)
	}

	// A link goes on any check, ticked or not, and changes nothing else.
	if err := f.pl.SetLink(p, golang, 2, "  https://example.com/tool  "); err != nil {
		t.Fatalf("SetLink: %v", err)
	}
	detail, err := f.pl.Module(*p, golang)
	if err != nil {
		t.Fatalf("Module: %v", err)
	}
	if detail.Status != learning.StatusNotStarted || detail.ChecksDone != 0 || detail.HoursLeft != detail.Hours {
		t.Errorf("after a link the module is %s with %d checks ticked and %d of %d hours left, want it untouched",
			detail.Status, detail.ChecksDone, detail.HoursLeft, detail.Hours)
	}
	for _, check := range detail.Checks {
		want := ""
		if check.Number == 2 {
			want = "https://example.com/tool"
		}
		if check.Link != want || check.Ticked {
			t.Errorf("check %d has the link %q and ticked = %v, want the link %q and no tick", check.Number, check.Link, check.Ticked, want)
		}
	}

	// The proof of the path is in path order: by module, then by check. It
	// carries the words of the check.
	for _, link := range []struct {
		skill string
		check int
		url   string
	}{
		{"Docker", 1, "https://example.com/image"},
		{"Golang", 3, "https://example.com/service"},
		{"Golang", 1, "https://example.com/tour"},
	} {
		if err := f.pl.SetLink(p, f.id(link.skill), link.check, link.url); err != nil {
			t.Fatalf("SetLink(%s, %d): %v", link.skill, link.check, err)
		}
	}
	wantNames(t, "proof", proofLines(f, *p),
		"Golang #1 https://example.com/tour",
		"Golang #2 https://example.com/tool",
		"Golang #3 https://example.com/service",
		"Docker #1 https://example.com/image",
	)
	if first := f.pl.View(*p).Proof[0]; first.Text == "" || first.Text != detail.Checks[0].Text {
		t.Errorf("the first proof has the words %q, want the words of the check: %q", first.Text, detail.Checks[0].Text)
	}

	// A new link replaces the old one of the same check.
	if err := f.pl.SetLink(p, golang, 2, "https://example.org/better"); err != nil {
		t.Fatalf("SetLink: %v", err)
	}
	if got := proofLines(f, *p)[1]; got != "Golang #2 https://example.org/better" {
		t.Errorf("the replaced link is %q, want the new one", got)
	}

	// Ticks and links do not depend on each other.
	if err := f.pl.SetCheck(p, golang, 2, true); err != nil {
		t.Fatalf("SetCheck: %v", err)
	}
	if err := f.pl.SetCheck(p, golang, 2, false); err != nil {
		t.Fatalf("SetCheck: %v", err)
	}
	if got := len(f.pl.View(*p).Proof); got != 4 {
		t.Errorf("after ticking and unticking a check the path has %d links, want all 4", got)
	}

	// What is refused changes nothing.
	before := proofLines(f, *p)
	var bad *learning.LinkError
	if err := f.pl.SetLink(p, golang, 2, "example.com"); !errors.As(err, &bad) || bad.Reason != learning.LinkNotWeb {
		t.Errorf("SetLink without http = %v, want a LinkError with the reason not_web", err)
	}
	for _, check := range []int{0, -1, len(detail.Checks) + 1} {
		if err := f.pl.SetLink(p, golang, check, "https://example.com"); !errors.Is(err, learning.ErrNotFound) {
			t.Errorf("SetLink on check %d = %v, want ErrNotFound", check, err)
		}
		if err := f.pl.RemoveLink(p, golang, check); !errors.Is(err, learning.ErrNotFound) {
			t.Errorf("RemoveLink on check %d = %v, want ErrNotFound", check, err)
		}
	}
	if err := f.pl.SetLink(p, f.id("Microservices"), 1, "https://example.com"); !errors.Is(err, learning.ErrNotFound) {
		t.Errorf("SetLink on a module that is not in the path = %v, want ErrNotFound", err)
	}
	if got := proofLines(f, *p); !slices.Equal(got, before) {
		t.Errorf("refused changes left the proof\n %v\nwant\n %v", got, before)
	}

	// A copy of the learner shares no links with the learner.
	copied := l.Clone()
	if err := f.pl.SetLink(&copied.Path, golang, 1, "https://example.com/copy"); err != nil {
		t.Fatalf("SetLink: %v", err)
	}
	if got := proofLines(f, *p); !slices.Equal(got, before) {
		t.Errorf("a change to a copy changed the learner: %v", got)
	}

	// A module that leaves the path takes its proof out of sight, and brings
	// it back when it returns: like its ticks.
	if err := f.pl.Remove(p, docker); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if got := len(f.pl.View(*p).Proof); got != 3 {
		t.Errorf("without Docker the path has %d links, want the 3 of Golang", got)
	}
	if err := f.pl.SetLink(p, docker, 1, "https://example.com"); !errors.Is(err, learning.ErrNotFound) {
		t.Errorf("SetLink on a module that was removed = %v, want ErrNotFound", err)
	}
	if err := f.pl.Add(l, docker, learning.SourceAdded); err != nil {
		t.Fatalf("Add: %v", err)
	}
	if got := proofLines(f, *p); !slices.Equal(got, before) {
		t.Errorf("after Docker came back the proof is\n %v\nwant\n %v", got, before)
	}

	// A new goal keeps the proof of the modules that stay.
	if _, err := f.pl.ChangeProfile(l, f.frontEnd("devops-engineer")); err != nil {
		t.Fatalf("ChangeProfile: %v", err)
	}
	if got := proofLines(f, *p); !slices.Contains(got, "Docker #1 https://example.com/image") {
		t.Errorf("after a new goal that needs Docker the proof is %v, want the link on Docker in it", got)
	}

	// Taking a link away, twice: the second time changes nothing.
	for range 2 {
		if err := f.pl.RemoveLink(p, docker, 1); err != nil {
			t.Fatalf("RemoveLink: %v", err)
		}
		if got := proofLines(f, *p); slices.Contains(got, "Docker #1 https://example.com/image") {
			t.Errorf("after RemoveLink the proof still has the link: %v", got)
		}
	}
}

// TestServiceLinks checks that a link is saved with the learner, and that a
// refused link saves nothing.
func TestServiceLinks(t *testing.T) {
	f := newFixture(t)
	store := newMemStore()
	store.learners["demo"] = *f.goBackendLearner()
	svc := learning.NewService(f.pl, store)
	ctx := context.Background()
	golang := f.id("Golang")

	detail, err := svc.SetLink(ctx, "demo", golang, 1, "https://example.com/tour")
	if err != nil {
		t.Fatalf("SetLink: %v", err)
	}
	if detail.Skill.ID != golang || detail.Checks[0].Link != "https://example.com/tour" {
		t.Errorf("SetLink answers with %s and the link %q, want Golang with the link", detail.Skill.Name, detail.Checks[0].Link)
	}
	view, err := svc.Path(ctx, "demo")
	if err != nil || len(view.Proof) != 1 || view.Proof[0].URL != "https://example.com/tour" {
		t.Fatalf("Path = proof %+v, %v; want the saved link", view.Proof, err)
	}

	saves := store.saves
	var bad *learning.LinkError
	if _, err := svc.SetLink(ctx, "demo", golang, 1, " "); !errors.As(err, &bad) || bad.Reason != learning.LinkEmpty {
		t.Errorf("SetLink with an empty link = %v, want a LinkError with the reason empty", err)
	}
	if _, err := svc.RemoveLink(ctx, "demo", golang, 99); !errors.Is(err, learning.ErrNotFound) {
		t.Errorf("RemoveLink on check 99 = %v, want ErrNotFound", err)
	}
	if store.saves != saves {
		t.Errorf("refused changes were saved %d times, want 0", store.saves-saves)
	}

	if detail, err = svc.RemoveLink(ctx, "demo", golang, 1); err != nil || detail.Checks[0].Link != "" {
		t.Errorf("RemoveLink = the link %q, %v; want no link", detail.Checks[0].Link, err)
	}
	if view, err = svc.Path(ctx, "demo"); err != nil || len(view.Proof) != 0 {
		t.Errorf("after RemoveLink: proof %+v, %v; want none", view.Proof, err)
	}
}
