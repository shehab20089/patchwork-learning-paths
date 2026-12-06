import type { GoalFit } from "../api/types";

/**
 * The skill ids to compare the goals for: each once, smallest first. Go only
 * looks at which skills a learner has, so the order they were added in, their
 * level and their years must not ask for a new answer.
 */
export function toCompareSkillIds(skills: { skillId: number }[]): number[] {
  return [...new Set(skills.map((skill) => skill.skillId))].sort((a, b) => a - b);
}

/** The answers of Go by the id of the ready-made goal. */
export function fitsByTemplate(fits: GoalFit[] | undefined): Record<string, GoalFit> {
  return Object.fromEntries((fits ?? []).map((fit) => [fit.template, fit]));
}
