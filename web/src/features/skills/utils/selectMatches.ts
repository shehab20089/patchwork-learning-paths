import type { ListedSkill } from "../api/types";

/** The skills to offer: the ones not picked yet, and only the first few. */
export function selectMatches(
  skills: ListedSkill[],
  excludeIds: number[],
  limit = 7,
): ListedSkill[] {
  const excluded = new Set(excludeIds);
  return skills.filter((skill) => !excluded.has(skill.id)).slice(0, limit);
}
