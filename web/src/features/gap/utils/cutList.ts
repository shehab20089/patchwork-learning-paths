import type { Skill, Stage } from "@/types/api";

import type { Gap, MissingSkill } from "../api/types";

export type CutColumn = { stage: Stage; cards: MissingSkill[] };

/** The gap after the learner's own edits: what the path will be pieced from. */
export type CutList = {
  /** One column per stage of the gap, lowest stage first. A column can be empty. */
  columns: CutColumn[];
  /** Skills the learner added by hand. Go gives them a stage when it pieces the path. */
  added: Skill[];
  /** How many gap skills the learner took out. */
  removedCount: number;
  /** Every skill to learn, gap skills first. */
  skillIds: number[];
};

/**
 * Applies the learner's edits to the gap. Which skills are missing is
 * decided in Go: this only leaves out what the learner removed and adds what
 * they picked.
 */
export function toCutList(gap: Gap | undefined, removedIds: number[], added: Skill[]): CutList {
  const missing = gap?.missing ?? [];
  const removed = new Set(removedIds);

  const columns = new Map<number, CutColumn>();
  for (const item of missing) {
    const column = columns.get(item.stage.number) ?? { stage: item.stage, cards: [] };
    if (!removed.has(item.skill.id)) column.cards.push(item);
    columns.set(item.stage.number, column);
  }

  const kept = missing.filter((item) => !removed.has(item.skill.id));
  const keptIds = new Set(kept.map((item) => item.skill.id));
  // A skill of the gap that the learner picks by hand is simply a gap skill.
  const extra = added.filter((skill) => !keptIds.has(skill.id));

  return {
    columns: [...columns.values()].sort((a, b) => a.stage.number - b.stage.number),
    added: extra,
    removedCount: missing.length - kept.length,
    skillIds: [...keptIds, ...extra.map((skill) => skill.id)],
  };
}
