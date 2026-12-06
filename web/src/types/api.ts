// Shapes of the Go API that more than one feature uses.

export type Skill = { id: number; name: string };

/** One band of a path, such as "Foundations". */
export type Stage = { number: number; name: string };

export type ModuleStatus = "not_started" | "in_progress" | "done";

/** Why a module is in the path. */
export type ModuleSource = "goal" | "parent" | "added" | "coach";

/** One module of a path. Every field is worked out in Go. */
export type PathModule = {
  skill: Skill;
  stage: Stage;
  status: ModuleStatus;
  source: ModuleSource;
  checksDone: number;
  checksTotal: number;
  /** A rough estimate of the hours the whole module takes. */
  hours: number;
  /** The hours still to go. They shrink with every ticked check. */
  hoursLeft: number;
  /** Not started, and waiting for nothing. */
  ready: boolean;
  /** Advice only: modules this one is better learned after. */
  waitsFor: Skill[];
};

/** Who made an answer of the coach: the AI model, or the rules in Go. */
export type CoachSource = "ai" | "rules";

/** Why an answer of the coach comes from the rules. */
export type CoachProblem = {
  code: "off" | "no_key" | "timeout" | "unavailable" | "bad_answer";
  message: string;
  /** False when the same call would fail the same way. Go decides this. */
  canRetry: boolean;
};

/** The body of a failed call. */
export type ApiErrorBody = {
  error: {
    code: string;
    message: string;
    /** A second fixed word, for the few errors with more than one cause to explain. */
    reason?: string;
  };
};
