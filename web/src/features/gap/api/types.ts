import type { Skill, Stage } from "@/types/api";

/** One skill the goal needs and the learner does not have. */
export type MissingSkill = {
  skill: Skill;
  stage: Stage;
  /** A rough estimate of the hours it takes to learn. */
  hours: number;
  /** "goal": the goal names it. "parent": a goal skill builds on it. */
  reason: "goal" | "parent";
  /** The goal skill that builds on this one, when the reason is "parent". */
  for?: Skill;
  /** The reason as a sentence, written by Go. */
  why: string;
};

/** The result of comparing a profile with its goal. Worked out in Go. */
export type Gap = {
  /** A rough estimate of the hours all missing skills take together. */
  hours: number;
  /** The same without the skills the call asked to skip: what the learner's list takes. */
  listHours: number;
  missing: MissingSkill[];
  /** Skills the goal needs that the learner already has. */
  have: Skill[];
};
