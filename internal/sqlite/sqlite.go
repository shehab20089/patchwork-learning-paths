// Package sqlite saves learners in a SQLite database file. Its Store is the
// learning.Store the program runs with.
//
// The driver is modernc.org/sqlite: SQLite translated to Go, so the program
// builds without a C compiler.
package sqlite

import (
	"context"
	"database/sql"
	_ "embed" // for the schema
	"errors"
	"fmt"
	"net/url"

	_ "modernc.org/sqlite" // registers the "sqlite" driver

	"github.com/shehab20089/patchwork-learning-paths/internal/learning"
	"github.com/shehab20089/patchwork-learning-paths/internal/skillgraph"
)

//go:embed schema.sql
var schema string

// Store keeps learners in a SQLite database. It is safe to use from many
// goroutines.
type Store struct {
	db *sql.DB
}

var _ learning.Store = (*Store)(nil)

// Open opens the database file at path and makes sure its tables exist. The
// file is created if it is missing. The caller must Close the store.
func Open(ctx context.Context, path string) (*Store, error) {
	// A transaction that writes takes SQLite's write lock as it begins, and
	// waits up to five seconds for it. That makes "load, change, save" in
	// Update one step: two updates never start from the same old copy of a
	// learner. A read-only transaction (see Learner) does not ask for that
	// lock.
	settings := url.Values{
		"_txlock":       {"immediate"},
		"_busy_timeout": {"5000"},
		"_foreign_keys": {"1"},
	}
	db, err := sql.Open("sqlite", path+"?"+settings.Encode())
	if err != nil {
		return nil, fmt.Errorf("sqlite: open %s: %w", path, err)
	}
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return nil, errors.Join(fmt.Errorf("sqlite: set up %s: %w", path, err), db.Close())
	}
	return &Store{db: db}, nil
}

// Close closes the database file.
func (s *Store) Close() error {
	return s.db.Close()
}

// Learner returns what is saved for a user. A user that is not known yet has
// an empty Learner.
//
// It reads in a read-only transaction. The rows of a learner are in several
// tables, and one transaction shows them as they were at one moment. Because
// it is read-only it does not take the write lock, so a read never waits for
// an update that is still being worked out, or for another read.
func (s *Store) Learner(ctx context.Context, user string) (learning.Learner, error) {
	var l learning.Learner
	err := s.inTx(ctx, &sql.TxOptions{ReadOnly: true}, func(tx *sql.Tx) error {
		var err error
		l, err = load(ctx, tx, user)
		return err
	})
	return l, err
}

// Update loads the learner, lets change edit it and saves the result, all in
// one transaction. If change returns an error, nothing is saved and Update
// returns that error.
func (s *Store) Update(ctx context.Context, user string, change func(*learning.Learner) error) error {
	return s.inTx(ctx, nil, func(tx *sql.Tx) error {
		l, err := load(ctx, tx, user)
		if err != nil {
			return err
		}
		if err := change(&l); err != nil {
			return err
		}
		return save(ctx, tx, user, l)
	})
}

// inTx runs fn in a transaction. The transaction is committed if fn returns
// nil and rolled back if it returns an error. opts is nil for a transaction
// that writes.
func (s *Store) inTx(ctx context.Context, opts *sql.TxOptions, fn func(*sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, opts)
	if err != nil {
		return fmt.Errorf("sqlite: begin: %w", err)
	}
	defer tx.Rollback() // does nothing after Commit

	if err := fn(tx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("sqlite: commit: %w", err)
	}
	return nil
}

// load reads one learner. A user without a row is an empty Learner.
func load(ctx context.Context, tx *sql.Tx, user string) (learning.Learner, error) {
	l, err := read(ctx, tx, user)
	if err != nil {
		return learning.Learner{}, fmt.Errorf("sqlite: load learner: %w", err)
	}
	return l, nil
}

func read(ctx context.Context, tx *sql.Tx, user string) (learning.Learner, error) {
	var l learning.Learner
	goal := &l.Profile.Goal
	err := tx.QueryRowContext(ctx,
		`SELECT experience, goal_kind, goal_title, goal_template FROM learners WHERE id = ?`, user,
	).Scan(&l.Profile.Experience, &goal.Kind, &goal.Title, &goal.Template)
	if errors.Is(err, sql.ErrNoRows) {
		return learning.Learner{}, nil
	}
	if err != nil {
		return learning.Learner{}, err
	}

	// A learner without a pace has no row, and HoursPerWeek stays 0.
	err = tx.QueryRowContext(ctx, `SELECT hours_per_week FROM paces WHERE learner_id = ?`, user).Scan(&l.HoursPerWeek)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return learning.Learner{}, err
	}

	l.Profile.Skills, err = query(ctx, tx,
		func(rows *sql.Rows) (k learning.KnownSkill, err error) {
			return k, rows.Scan(&k.Skill, &k.Level, &k.Years)
		},
		`SELECT skill_id, level, years FROM known_skills WHERE learner_id = ? ORDER BY position`, user)
	if err != nil {
		return learning.Learner{}, err
	}

	goal.Skills, err = query(ctx, tx,
		func(rows *sql.Rows) (id skillgraph.ID, err error) {
			return id, rows.Scan(&id)
		},
		`SELECT skill_id FROM goal_skills WHERE learner_id = ? ORDER BY position`, user)
	if err != nil {
		return learning.Learner{}, err
	}

	l.Path.Modules, err = query(ctx, tx,
		func(rows *sql.Rows) (m learning.Module, err error) {
			return m, rows.Scan(&m.Skill, &m.Status, &m.Source, &m.Aside)
		},
		`SELECT skill_id, status, source, aside FROM modules WHERE learner_id = ? ORDER BY position`, user)
	if err != nil {
		return learning.Learner{}, err
	}

	// The rules need the ticks and the links of a module in rising order of
	// the checks.
	type mark struct {
		skill skillgraph.ID
		check int
		url   string // of a link
	}
	at := make(map[skillgraph.ID]int, len(l.Path.Modules))
	for i, m := range l.Path.Modules {
		at[m.Skill] = i
	}

	ticks, err := query(ctx, tx,
		func(rows *sql.Rows) (t mark, err error) {
			return t, rows.Scan(&t.skill, &t.check)
		},
		`SELECT skill_id, check_no FROM ticks WHERE learner_id = ? ORDER BY skill_id, check_no`, user)
	if err != nil {
		return learning.Learner{}, err
	}
	for _, t := range ticks {
		m := &l.Path.Modules[at[t.skill]]
		m.Ticked = append(m.Ticked, t.check)
	}

	links, err := query(ctx, tx,
		func(rows *sql.Rows) (k mark, err error) {
			return k, rows.Scan(&k.skill, &k.check, &k.url)
		},
		`SELECT skill_id, check_no, url FROM links WHERE learner_id = ? ORDER BY skill_id, check_no`, user)
	if err != nil {
		return learning.Learner{}, err
	}
	for _, k := range links {
		m := &l.Path.Modules[at[k.skill]]
		m.Links = append(m.Links, learning.Link{Check: k.check, URL: k.url})
	}
	return l, nil
}

// query runs a SELECT and turns every row into a T with scan.
func query[T any](ctx context.Context, tx *sql.Tx, scan func(*sql.Rows) (T, error), text string, args ...any) ([]T, error) {
	rows, err := tx.QueryContext(ctx, text, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []T
	for rows.Next() {
		v, err := scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// save writes one learner. A learner is small (the skill graph has 100
// skills), so save replaces the learner's rows instead of working out which
// ones changed.
func save(ctx context.Context, tx *sql.Tx, user string, l learning.Learner) error {
	exec := func(text string, args ...any) error {
		if _, err := tx.ExecContext(ctx, text, args...); err != nil {
			return fmt.Errorf("sqlite: save learner: %w", err)
		}
		return nil
	}

	goal := l.Profile.Goal
	err := exec(`
		INSERT INTO learners (id, experience, goal_kind, goal_title, goal_template)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT (id) DO UPDATE SET
			experience    = excluded.experience,
			goal_kind     = excluded.goal_kind,
			goal_title    = excluded.goal_title,
			goal_template = excluded.goal_template`,
		user, l.Profile.Experience, goal.Kind, goal.Title, goal.Template)
	if err != nil {
		return err
	}

	if err := exec(`DELETE FROM paces WHERE learner_id = ?`, user); err != nil {
		return err
	}
	if l.HoursPerWeek > 0 {
		err := exec(`INSERT INTO paces (learner_id, hours_per_week) VALUES (?, ?)`, user, l.HoursPerWeek)
		if err != nil {
			return err
		}
	}

	if err := exec(`DELETE FROM known_skills WHERE learner_id = ?`, user); err != nil {
		return err
	}
	for i, k := range l.Profile.Skills {
		err := exec(`INSERT INTO known_skills (learner_id, skill_id, position, level, years) VALUES (?, ?, ?, ?, ?)`,
			user, k.Skill, i, k.Level, k.Years)
		if err != nil {
			return err
		}
	}

	if err := exec(`DELETE FROM goal_skills WHERE learner_id = ?`, user); err != nil {
		return err
	}
	for i, id := range goal.Skills {
		err := exec(`INSERT INTO goal_skills (learner_id, skill_id, position) VALUES (?, ?, ?)`, user, id, i)
		if err != nil {
			return err
		}
	}

	// Deleting a module deletes its ticks and its links with it.
	if err := exec(`DELETE FROM modules WHERE learner_id = ?`, user); err != nil {
		return err
	}
	for i, m := range l.Path.Modules {
		err := exec(`INSERT INTO modules (learner_id, skill_id, position, status, source, aside) VALUES (?, ?, ?, ?, ?, ?)`,
			user, m.Skill, i, m.Status, m.Source, m.Aside)
		if err != nil {
			return err
		}
		for _, check := range m.Ticked {
			err := exec(`INSERT INTO ticks (learner_id, skill_id, check_no) VALUES (?, ?, ?)`, user, m.Skill, check)
			if err != nil {
				return err
			}
		}
		for _, link := range m.Links {
			err := exec(`INSERT INTO links (learner_id, skill_id, check_no, url) VALUES (?, ?, ?, ?)`,
				user, m.Skill, link.Check, link.URL)
			if err != nil {
				return err
			}
		}
	}
	return nil
}
