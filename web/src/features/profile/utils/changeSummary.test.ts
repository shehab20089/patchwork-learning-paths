import { describe, expect, it } from "vitest";

import type { PathModule } from "@/types/api";

import { toChangeSummary } from "./changeSummary";

function module(id: number, stage: number, overrides: Partial<PathModule> = {}): PathModule {
  return {
    skill: { id, name: `Skill ${id}` },
    stage: { number: stage, name: `Stage ${stage}` },
    status: "not_started",
    source: "goal",
    checksDone: 0,
    checksTotal: 4,
    hours: 10,
    hoursLeft: 10,
    ready: true,
    waitsFor: [],
    ...overrides,
  };
}

describe("toChangeSummary", () => {
  it("says nothing changes for an empty change", () => {
    expect(toChangeSummary()).toEqual({
      rows: [],
      added: 0,
      removed: 0,
      finishedStay: 0,
      savedChecks: 0,
      hoursLeft: 0,
      hasChanges: false,
    });
  });

  it("groups the modules by stage, lowest stage first", () => {
    const summary = toChangeSummary({
      hoursLeft: 30,
      kept: [module(1, 2, { status: "done", checksDone: 4 }), module(2, 1)],
      added: [module(3, 1)],
      removed: [module(4, 3, { status: "in_progress", checksDone: 2 })],
    });

    expect(summary.rows.map((row) => row.stage.number)).toEqual([1, 2, 3]);
    expect(summary.rows[0].tiles.map((tile) => `${tile.module.skill.id}:${tile.kind}`)).toEqual([
      "2:stays",
      "3:new",
    ]);
    expect(summary.rows[2].tiles[0].kind).toBe("out");
  });

  it("counts what is new, what leaves and what is kept", () => {
    const summary = toChangeSummary({
      hoursLeft: 30,
      kept: [module(1, 2, { status: "done", checksDone: 4 }), module(2, 1)],
      added: [module(3, 1)],
      removed: [module(4, 3, { checksDone: 2 }), module(5, 3, { checksDone: 1 })],
    });

    expect(summary).toMatchObject({
      added: 1,
      removed: 2,
      finishedStay: 1,
      savedChecks: 3,
      hoursLeft: 30,
      hasChanges: true,
    });
  });
});
