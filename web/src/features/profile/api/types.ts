import type { PathModule, Skill } from "@/types/api";

// The shapes the Go API uses for a profile.

export type Level = "basic" | "working" | "strong";
export type GoalKind = "role" | "project" | "stack";

export type KnownSkill = { skill: Skill; level: Level; years: number };

export type Goal = {
  kind: GoalKind;
  title: string;
  /** The id of the ready-made goal it came from. Missing for a goal in the learner's own words. */
  template?: string;
  skills: Skill[];
};

export type Profile = {
  experience: string;
  skills: KnownSkill[];
  /** Null while the learner has not picked a goal. */
  goal: Goal | null;
};

/** A ready-made goal from the catalog. */
export type GoalTemplate = {
  id: string;
  kind: GoalKind;
  title: string;
  summary: string;
  skills: Skill[];
};

export type GoalTemplatesResponse = { goalTemplates: GoalTemplate[] };

/** How far one ready-made goal is from the skills a learner has. Worked out in Go. */
export type GoalFit = {
  /** The id of the ready-made goal. */
  template: string;
  /** A rough estimate of the hours for everything still to learn. */
  hours: number;
  /** How many skills there are to learn: the goal's own and the ones they build on. */
  missing: number;
  /** How many of the goal's own skills the learner already has. */
  have: number;
  /** True for the goal with the fewest hours among the goals of its kind. */
  closest: boolean;
};

export type CompareGoalsResponse = { goals: GoalFit[] };

/** A goal in a request: a ready-made one by id, or one in the learner's own words. */
export type GoalBody = { template: string } | { kind: GoalKind; title: string; skillIds: number[] };

/** The body of every call that takes a profile. */
export type ProfileBody = {
  experience: string;
  skills: { skillId: number; level: Level; years: number }[];
  goal: GoalBody | null;
};

/** What a new profile does to the path. Worked out in Go. */
export type PathChange = {
  added: PathModule[];
  removed: PathModule[];
  kept: PathModule[];
  /** A rough estimate of the hours still to go on the path after the change. */
  hoursLeft: number;
};

export type SaveProfileResponse = { profile: Profile; change: PathChange };
export type PreviewProfileResponse = { change: PathChange };
