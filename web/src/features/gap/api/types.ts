import type { Skill, Stage } from "@/types/api";

/** One skill the goal needs and the learner does not have. */
export type MissingSkill = {
  skill: Skill;
  stage: Stage;
  /** "goal": the goal names it. "parent": a goal skill builds on it. */
  reason: "goal" | "parent";
  /** The goal skill that builds on this one, when the reason is "parent". */
  for?: Skill;
  /** The reason as a sentence, written by Go. */
  why: string;
};

/** The result of comparing a profile with its goal. Worked out in Go. */
export type Gap = {
  missing: MissingSkill[];
  /** Skills the goal needs that the learner already has. */
  have: Skill[];
};
