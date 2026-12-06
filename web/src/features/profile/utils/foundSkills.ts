import type { FoundSkill } from "../api/types";
import {
  MAX_EXPERIENCE_LENGTH,
  NEW_SKILL,
  type KnownSkillFormValues,
} from "../validations/profileSchema";

/** The shortest text the coach reads. Go has the same limit and checks it again. */
export const MIN_COACH_TEXT_LENGTH = 20;

export type TextProblem = "short" | "long";

/**
 * Says why the coach cannot read a text, or null when it can. Spaces around
 * the text do not count: they are not sent.
 */
export function textProblem(text: string): TextProblem | null {
  // Go counts characters, not UTF-16 units: an emoji is one.
  const length = Array.from(text.trim()).length;
  if (length < MIN_COACH_TEXT_LENGTH) return "short";
  if (length > MAX_EXPERIENCE_LENGTH) return "long";
  return null;
}

/** Whether the text in the box is no longer the one the coach read. */
export function isStale(askedText: string, text: string): boolean {
  return askedText !== text.trim();
}

/**
 * The finds the learner can still add: the ones that are not in the list by
 * now. The list grows while the answer is on the screen.
 */
export function newFinds(found: FoundSkill[], haveIds: number[]): FoundSkill[] {
  return found.filter((find) => !haveIds.includes(find.skill.id));
}

/**
 * The rows that picked finds become in the form. A level or years the coach
 * could not tell start as for a skill added by hand.
 */
export function toSkillRows(finds: FoundSkill[]): KnownSkillFormValues[] {
  return finds.map((find) => ({
    skillId: find.skill.id,
    name: find.skill.name,
    level: find.level ?? NEW_SKILL.level,
    years: find.years ?? NEW_SKILL.years,
  }));
}
