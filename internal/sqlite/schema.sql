-- One row per learner: the profile fields that hold a single value.
CREATE TABLE IF NOT EXISTS learners (
    id            TEXT PRIMARY KEY,
    experience    TEXT NOT NULL,
    goal_kind     TEXT NOT NULL CHECK (goal_kind IN ('', 'role', 'project', 'stack')),
    goal_title    TEXT NOT NULL,
    goal_template TEXT NOT NULL
) STRICT, WITHOUT ROWID;

-- The skills a learner already has. position keeps the order they were given in.
CREATE TABLE IF NOT EXISTS known_skills (
    learner_id TEXT    NOT NULL REFERENCES learners (id) ON DELETE CASCADE,
    skill_id   INTEGER NOT NULL,
    position   INTEGER NOT NULL,
    level      TEXT    NOT NULL CHECK (level IN ('basic', 'working', 'strong')),
    years      INTEGER NOT NULL CHECK (years >= 0),
    PRIMARY KEY (learner_id, skill_id)
) STRICT, WITHOUT ROWID;

-- The skills the learner's goal needs.
CREATE TABLE IF NOT EXISTS goal_skills (
    learner_id TEXT    NOT NULL REFERENCES learners (id) ON DELETE CASCADE,
    skill_id   INTEGER NOT NULL,
    position   INTEGER NOT NULL,
    PRIMARY KEY (learner_id, skill_id)
) STRICT, WITHOUT ROWID;

-- How many hours a week a learner plans to study. A learner who did not say
-- has no row. It is a table of its own, so a database file from before the
-- pace existed needs no change: this table is simply added to it.
CREATE TABLE IF NOT EXISTS paces (
    learner_id     TEXT    PRIMARY KEY REFERENCES learners (id) ON DELETE CASCADE,
    hours_per_week INTEGER NOT NULL CHECK (hours_per_week > 0)
) STRICT, WITHOUT ROWID;

-- The modules of a learner's path. A module that was set aside stays here
-- with its status, so it can come back.
CREATE TABLE IF NOT EXISTS modules (
    learner_id TEXT    NOT NULL REFERENCES learners (id) ON DELETE CASCADE,
    skill_id   INTEGER NOT NULL,
    position   INTEGER NOT NULL,
    status     TEXT    NOT NULL CHECK (status IN ('not_started', 'in_progress', 'done')),
    source     TEXT    NOT NULL CHECK (source IN ('goal', 'parent', 'added', 'coach')),
    aside      TEXT    NOT NULL CHECK (aside IN ('', 'you', 'goal_change')),
    PRIMARY KEY (learner_id, skill_id)
) STRICT, WITHOUT ROWID;

-- The ticked checks of a module. Checks count from 1.
CREATE TABLE IF NOT EXISTS ticks (
    learner_id TEXT    NOT NULL,
    skill_id   INTEGER NOT NULL,
    check_no   INTEGER NOT NULL CHECK (check_no >= 1),
    PRIMARY KEY (learner_id, skill_id, check_no),
    FOREIGN KEY (learner_id, skill_id) REFERENCES modules (learner_id, skill_id) ON DELETE CASCADE
) STRICT, WITHOUT ROWID;

-- The links a learner put on checks, to show the work. A check can have a
-- link without a tick. Like the paces, it is a table of its own, so an older
-- database file needs no change.
CREATE TABLE IF NOT EXISTS links (
    learner_id TEXT    NOT NULL,
    skill_id   INTEGER NOT NULL,
    check_no   INTEGER NOT NULL CHECK (check_no >= 1),
    url        TEXT    NOT NULL CHECK (url <> ''),
    PRIMARY KEY (learner_id, skill_id, check_no),
    FOREIGN KEY (learner_id, skill_id) REFERENCES modules (learner_id, skill_id) ON DELETE CASCADE
) STRICT, WITHOUT ROWID;
