package sqlite_test

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/shehab20089/patchwork-learning-paths/internal/catalog"
	"github.com/shehab20089/patchwork-learning-paths/internal/learning"
	"github.com/shehab20089/patchwork-learning-paths/internal/skillgraph"
	"github.com/shehab20089/patchwork-learning-paths/internal/sqlite"
)

// open opens a store on the file at path and closes it when the test ends.
func open(t *testing.T, path string) *sqlite.Store {
	t.Helper()
	store, err := sqlite.Open(context.Background(), path)
	if err != nil {
		t.Fatalf("Open(%s): %v", path, err)
	}
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	})
	return store
}

// newStore opens a store on a new database file.
func newStore(t *testing.T) *sqlite.Store {
	t.Helper()
	return open(t, filepath.Join(t.TempDir(), "test.db"))
}

// sample returns a learner that uses every level, status, source and aside
// value, so a round trip checks all of them against the schema.
func sample() learning.Learner {
	return learning.Learner{
		Profile: learning.Profile{
			Experience: "Six years of front-end work on web shops.",
			Skills: []learning.KnownSkill{
				{Skill: 30, Level: learning.LevelStrong, Years: 6},
				{Skill: 10, Level: learning.LevelWorking, Years: 2},
				{Skill: 20, Level: learning.LevelBasic},
			},
			Goal: learning.Goal{
				Kind:     catalog.KindRole,
				Title:    "Go backend developer",
				Template: "go-backend-developer",
				Skills:   []skillgraph.ID{7, 2, 9},
			},
		},
		Path: learning.Path{Modules: []learning.Module{
			{
				Skill: 7, Status: learning.StatusDone, Source: learning.SourceGoal, Ticked: []int{1, 2, 3},
				Links: []learning.Link{{Check: 1, URL: "https://example.com/tour"}, {Check: 3, URL: "https://example.org/tool"}},
			},
			{Skill: 2, Status: learning.StatusInProgress, Source: learning.SourceParent, Ticked: []int{2, 4}},
			// A link needs no tick, and it stays with a module that is set aside.
			{
				Skill: 9, Status: learning.StatusNotStarted, Source: learning.SourceAdded, Aside: learning.AsideByYou,
				Links: []learning.Link{{Check: 2, URL: "http://example.net/notes?page=2#top"}},
			},
			{Skill: 4, Status: learning.StatusInProgress, Source: learning.SourceCoach, Ticked: []int{1}, Aside: learning.AsideByGoal},
		}},
		HoursPerWeek: 6,
	}
}

// put saves l as the learner of a user.
func put(t *testing.T, store *sqlite.Store, user string, l learning.Learner) {
	t.Helper()
	err := store.Update(context.Background(), user, func(saved *learning.Learner) error {
		*saved = l.Clone()
		return nil
	})
	if err != nil {
		t.Fatalf("Update(%s): %v", user, err)
	}
}

// get loads the learner of a user.
func get(t *testing.T, store *sqlite.Store, user string) learning.Learner {
	t.Helper()
	l, err := store.Learner(context.Background(), user)
	if err != nil {
		t.Fatalf("Learner(%s): %v", user, err)
	}
	return l
}

// wantLearner fails the test if got and want differ. A nil list and an empty
// list count as the same.
func wantLearner(t *testing.T, got, want learning.Learner) {
	t.Helper()
	sameModule := func(a, b learning.Module) bool {
		return a.Skill == b.Skill && a.Status == b.Status && a.Source == b.Source && a.Aside == b.Aside &&
			slices.Equal(a.Ticked, b.Ticked) && slices.Equal(a.Links, b.Links)
	}
	same := got.Profile.Experience == want.Profile.Experience &&
		slices.Equal(got.Profile.Skills, want.Profile.Skills) &&
		got.Profile.Goal.Kind == want.Profile.Goal.Kind &&
		got.Profile.Goal.Title == want.Profile.Goal.Title &&
		got.Profile.Goal.Template == want.Profile.Goal.Template &&
		slices.Equal(got.Profile.Goal.Skills, want.Profile.Goal.Skills) &&
		slices.EqualFunc(got.Path.Modules, want.Path.Modules, sameModule) &&
		got.HoursPerWeek == want.HoursPerWeek
	if !same {
		t.Errorf("learner:\n got  %+v\n want %+v", got, want)
	}
}

func TestUnknownUserIsEmpty(t *testing.T) {
	store := newStore(t)
	wantLearner(t, get(t, store, "nobody"), learning.Learner{})
}

func TestUpdateSavesALearner(t *testing.T) {
	store := newStore(t)
	put(t, store, "demo", sample())
	wantLearner(t, get(t, store, "demo"), sample())
}

func TestUpdateGetsWhatWasSaved(t *testing.T) {
	store := newStore(t)
	put(t, store, "demo", sample())

	err := store.Update(context.Background(), "demo", func(l *learning.Learner) error {
		wantLearner(t, *l, sample())
		return nil
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
}

func TestUpdateReplacesWhatWasSaved(t *testing.T) {
	store := newStore(t)
	put(t, store, "demo", sample())

	smaller := learning.Learner{
		Profile: learning.Profile{
			Skills: []learning.KnownSkill{{Skill: 10, Level: learning.LevelStrong, Years: 3}},
		},
		Path: learning.Path{Modules: []learning.Module{
			{Skill: 2, Status: learning.StatusInProgress, Source: learning.SourceParent, Ticked: []int{4}},
		}},
	}
	put(t, store, "demo", smaller)
	wantLearner(t, get(t, store, "demo"), smaller)
}

func TestUpdateSavesNothingWhenTheChangeFails(t *testing.T) {
	store := newStore(t)
	put(t, store, "demo", sample())

	failed := errors.New("the rule said no")
	err := store.Update(context.Background(), "demo", func(l *learning.Learner) error {
		l.Profile.Experience = "changed"
		l.Path.Modules = nil
		return failed
	})
	if !errors.Is(err, failed) {
		t.Fatalf("Update = %v, want the error of the change", err)
	}
	wantLearner(t, get(t, store, "demo"), sample())

	// The same holds for a user that was not saved before.
	err = store.Update(context.Background(), "new", func(l *learning.Learner) error {
		l.Profile.Experience = "changed"
		return failed
	})
	if !errors.Is(err, failed) {
		t.Fatalf("Update = %v, want the error of the change", err)
	}
	wantLearner(t, get(t, store, "new"), learning.Learner{})
}

func TestUsersAreKeptApart(t *testing.T) {
	store := newStore(t)
	other := learning.Learner{Profile: learning.Profile{Experience: "Someone else."}}
	put(t, store, "demo", sample())
	put(t, store, "other", other)

	wantLearner(t, get(t, store, "demo"), sample())
	wantLearner(t, get(t, store, "other"), other)
}

// TestDataSurvivesARestart closes the store and opens the same file again,
// in a folder with a space in its name.
func TestDataSurvivesARestart(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "my data")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "patchwork.db")

	first := open(t, path)
	put(t, first, "demo", sample())
	if err := first.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	second := open(t, path)
	wantLearner(t, get(t, second, "demo"), sample())
}

// TestThePaceIsSavedChangedAndTakenAway follows the hours a week of one
// learner. A learner without a pace has no row in the paces table.
func TestThePaceIsSavedChangedAndTakenAway(t *testing.T) {
	store := newStore(t)
	l := sample()
	for _, hours := range []int{6, 12, 0, 80, 0} {
		l.HoursPerWeek = hours
		put(t, store, "demo", l)
		wantLearner(t, get(t, store, "demo"), l)
	}
}

// TestTheLinksAreSavedChangedAndTakenAway follows the links of one learner.
func TestTheLinksAreSavedChangedAndTakenAway(t *testing.T) {
	store := newStore(t)
	l := sample()
	for _, links := range [][]learning.Link{
		{{Check: 2, URL: "https://example.com/first"}},
		{{Check: 2, URL: "https://example.com/second"}, {Check: 3, URL: "https://example.com/third"}},
		nil,
	} {
		l.Path.Modules[0].Links = links
		put(t, store, "demo", l)
		wantLearner(t, get(t, store, "demo"), l)
	}

	// A module that leaves the learner takes its links with it.
	l.Path.Modules = l.Path.Modules[:2]
	put(t, store, "demo", l)
	wantLearner(t, get(t, store, "demo"), l)
}

// TestAnOlderFileGetsTheNewTables opens a database file from before the pace
// and the links existed: it has no table for them. Opening it adds the
// tables and keeps what was saved.
func TestAnOlderFileGetsTheNewTables(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	old := sample()
	old.HoursPerWeek = 0
	for i := range old.Path.Modules {
		old.Path.Modules[i].Links = nil
	}

	first := open(t, path)
	put(t, first, "demo", old)
	if err := first.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	// Make the file look like an older one.
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("open the file: %v", err)
	}
	for _, table := range []string{"paces", "links"} {
		if _, err := db.Exec("DROP TABLE " + table); err != nil {
			t.Fatalf("drop the %s table: %v", table, err)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close the file: %v", err)
	}

	second := open(t, path)
	wantLearner(t, get(t, second, "demo"), old)
	old.HoursPerWeek = 6
	old.Path.Modules[0].Links = []learning.Link{{Check: 1, URL: "https://example.com/tour"}}
	put(t, second, "demo", old)
	wantLearner(t, get(t, second, "demo"), old)
}

func TestOpenFailsWhenTheFolderIsMissing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "test.db")
	store, err := sqlite.Open(context.Background(), path)
	if err == nil {
		store.Close()
		t.Fatal("Open in a missing folder succeeded, want an error")
	}
}

// TestUpdatesAtTheSameTimeLoseNothing lets many goroutines add a module to
// the same learner. Each Update must start from the result of the one before.
func TestUpdatesAtTheSameTimeLoseNothing(t *testing.T) {
	store := newStore(t)
	const writers = 25

	var wg sync.WaitGroup
	errs := make([]error, writers)
	for i := range writers {
		wg.Go(func() {
			errs[i] = store.Update(context.Background(), "demo", func(l *learning.Learner) error {
				l.Path.Modules = append(l.Path.Modules, learning.Module{
					Skill: skillgraph.ID(i + 1), Status: learning.StatusNotStarted, Source: learning.SourceAdded,
				})
				return nil
			})
		})
	}
	wg.Wait()

	if err := errors.Join(errs...); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if got := len(get(t, store, "demo").Path.Modules); got != writers {
		t.Errorf("the learner has %d modules after %d updates, want %d", got, writers, writers)
	}
}

func TestACancelledContextStopsTheCall(t *testing.T) {
	store := newStore(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := store.Learner(ctx, "demo"); !errors.Is(err, context.Canceled) {
		t.Errorf("Learner with a cancelled context = %v, want context.Canceled", err)
	}
	err := store.Update(ctx, "demo", func(*learning.Learner) error { return nil })
	if !errors.Is(err, context.Canceled) {
		t.Errorf("Update with a cancelled context = %v, want context.Canceled", err)
	}
}

// TestAReadDoesNotWaitForAnUpdate reads a learner while an update of the same
// learner is being worked out. A read does not ask for the write lock, so it
// answers at once, with what was saved before the update.
func TestAReadDoesNotWaitForAnUpdate(t *testing.T) {
	store := newStore(t)
	want := sample()
	put(t, store, "demo", want)

	// A read that waited for the write lock would give up after the busy
	// timeout of five seconds. This context ends before that.
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	var during learning.Learner
	err := store.Update(ctx, "demo", func(l *learning.Learner) error {
		l.Profile.Experience = "Changed by the update."
		var err error
		during, err = store.Learner(ctx, "demo")
		return err
	})
	if err != nil {
		t.Fatalf("a read during an update: %v", err)
	}
	wantLearner(t, during, want)
	if got := get(t, store, "demo").Profile.Experience; got != "Changed by the update." {
		t.Errorf("experience after the update = %q, want the changed text", got)
	}
}
