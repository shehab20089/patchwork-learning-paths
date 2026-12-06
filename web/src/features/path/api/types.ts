import type { ModuleSource, PathModule, Skill, Stage } from "@/types/api";

// The shapes the Go API uses for a path, its modules and the coach.

export type Progress = {
  modulesDone: number;
  modulesTotal: number;
  checksDone: number;
  checksTotal: number;
};

/** Why Go suggests a module as a next step. */
export type NextReason = "in_progress" | "unlocked" | "ready";

export type NextStep = { module: PathModule; because: NextReason };

/**
 * How long the rest of the path takes for a learner who studies the same
 * hours every week. Go works it out again with every answer.
 */
export type Pace = {
  hoursPerWeek: number;
  /** The hours left at this pace, rounded up to whole weeks. */
  weeks: number;
  /** The day those weeks end, counted from today, as "2027-05-02". */
  finishBy: string;
};

/** A whole path. A learner without a path has no modules. */
export type Path = {
  progress: Progress;
  /** A rough estimate of the hours all modules take together. */
  hoursTotal: number;
  /** The hours still to go on the whole path. */
  hoursLeft: number;
  /** In the order Go suggests to learn them. */
  modules: PathModule[];
  next: NextStep[];
  /** True when there are modules and every one of them is done. Go decides this. */
  done: boolean;
  /** Null while the learner has not said how many hours a week they study. */
  pace: Pace | null;
  /** The checks the learner put a link on, in the order of the path. */
  proof: Proof[];
};

/** One check with a link: the learner's own proof of the work. */
export type Proof = {
  moduleId: number;
  moduleName: string;
  /** The number of the check in its module. */
  check: number;
  /** The words of the check. */
  text: string;
  url: string;
};

export type Check = {
  number: number;
  text: string;
  ticked: boolean;
  /** A web address the learner added to show the work. Null without one. */
  link: string | null;
};

/** One module with what to learn and its checks. */
export type ModuleDetail = PathModule & {
  learn: string[];
  checks: Check[];
  /** True when the content was made from the name of the skill. */
  general: boolean;
};

/** The answer to marking a module done. */
export type Outcome = {
  module: PathModule;
  progress: Progress;
  /** Modules that became ready because this one is done. */
  unlocked: PathModule[];
  next: NextStep[];
  pathDone: boolean;
};

/** Who may add a module to a path that exists. */
export type AddSource = Extract<ModuleSource, "added" | "coach">;

/** "ai" when the model answered, "rules" when Go answered without it. */
export type CoachSource = "ai" | "rules";

/** Why an answer of the coach comes from the rules. */
export type CoachProblem = {
  code: "off" | "no_key" | "timeout" | "unavailable" | "bad_answer";
  message: string;
  /** False when the same call would fail the same way. Go decides this. */
  canRetry: boolean;
};

export type Bridge = { from: Skill; note: string };

/** Why a module matters for this learner and how to begin. */
export type Explanation = {
  source: CoachSource;
  problem: CoachProblem | null;
  summary: string;
  /** Ties from skills the learner has to the skill of the module. */
  bridges: Bridge[];
  firstStep: string;
};

/**
 * What a learning resource is. "search" is a ready-made web search and not a
 * page: Go gives it when the AI model could not find pages.
 */
export type ResourceKind =
  "docs" | "tutorial" | "course" | "video" | "practice" | "article" | "search";

export type Resource = {
  kind: ResourceKind;
  title: string;
  url: string;
  /** The host of the address, for example "go.dev". */
  site: string;
  /** Why it fits this learner, or what the search looks for. */
  why: string;
};

/** Places on the web to learn the skill of a module. */
export type Resources = {
  source: CoachSource;
  problem: CoachProblem | null;
  /** The one to start with comes first. */
  resources: Resource[];
};

export type Idea = { skill: Skill; stage: Stage; reason: string; near: Skill };

/** One skill the learner could add to the path. */
export type Suggestion = {
  source: CoachSource;
  problem: CoachProblem | null;
  /** Null when there is nothing to suggest. */
  idea: Idea | null;
};
