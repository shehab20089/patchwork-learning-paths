import { describe, expect, it } from "vitest";

import type { Gap, MissingSkill } from "../api/types";
import { toCutList } from "./cutList";

function missing(id: number, stage: number): MissingSkill {
  return {
    skill: { id, name: `Skill ${id}` },
    stage: { number: stage, name: `Stage ${stage}` },
    hours: 10,
    reason: "goal",
    why: "Your goal needs it.",
  };
}

const gap: Gap = {
  hours: 40,
  listHours: 40,
  missing: [missing(1, 1), missing(2, 2), missing(3, 2), missing(4, 3)],
  have: [{ id: 9, name: "Git" }],
};

describe("toCutList", () => {
  it("is empty while the gap is loading", () => {
    expect(toCutList(undefined, [], [])).toEqual({
      columns: [],
      added: [],
      removedCount: 0,
      skillIds: [],
    });
  });

  it("makes one column per stage, lowest stage first", () => {
    const { columns, skillIds } = toCutList(gap, [], []);

    expect(columns.map((column) => column.stage.number)).toEqual([1, 2, 3]);
    expect(columns[1].cards.map((card) => card.skill.id)).toEqual([2, 3]);
    expect(skillIds).toEqual([1, 2, 3, 4]);
  });

  it("marks what the learner removed, and keeps it in its place", () => {
    const cutList = toCutList(gap, [4, 2], []);

    expect(cutList.columns[2].cards).toEqual([{ ...missing(4, 3), isRemoved: true }]);
    expect(cutList.columns[1].cards.map((card) => card.isRemoved)).toEqual([true, false]);
    expect(cutList.removedCount).toBe(2);
    expect(cutList.skillIds).toEqual([1, 3]);
  });

  it("adds what the learner picked by hand, after the gap skills", () => {
    const docker = { id: 10, name: "Docker" };
    const cutList = toCutList(gap, [], [docker]);

    expect(cutList.added).toEqual([docker]);
    expect(cutList.skillIds).toEqual([1, 2, 3, 4, 10]);
  });

  it("does not list a gap skill twice when the learner also picks it by hand", () => {
    const cutList = toCutList(gap, [], [{ id: 2, name: "Skill 2" }]);

    expect(cutList.added).toEqual([]);
    expect(cutList.skillIds).toEqual([1, 2, 3, 4]);
  });
});
