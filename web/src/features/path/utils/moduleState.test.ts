import { describe, expect, it } from "vitest";

import type { PathModule } from "@/types/api";

import { countByState, percentDone, stateOf, toStageRows } from "./moduleState";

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
    ready: false,
    waitsFor: [],
    ...overrides,
  };
}

const done = module(1, 1, { status: "done", checksDone: 4 });
const doing = module(2, 1, { status: "in_progress", checksDone: 1 });
const ready = module(3, 2, { ready: true });
const later = module(4, 3, { waitsFor: [{ id: 3, name: "Skill 3" }] });

describe("stateOf", () => {
  it("names each case of a module", () => {
    expect([done, doing, ready, later].map(stateOf)).toEqual(["done", "doing", "ready", "later"]);
  });
});

describe("countByState", () => {
  it("counts the modules per state", () => {
    expect(countByState([done, doing, ready, later, later])).toEqual({
      done: 1,
      doing: 1,
      ready: 1,
      later: 2,
    });
  });
});

describe("toStageRows", () => {
  it("makes one row per stage, lowest first, and numbers the modules in path order", () => {
    const rows = toStageRows([done, doing, ready, later]);

    expect(rows.map((row) => row.stage.number)).toEqual([1, 2, 3]);
    expect(rows[0].tiles.map((tile) => tile.order)).toEqual([1, 2]);
    expect(rows[2].tiles[0]).toEqual({ module: later, order: 4 });
  });

  it("has no rows for an empty path", () => {
    expect(toStageRows([])).toEqual([]);
  });
});

describe("percentDone", () => {
  it("rounds to a whole percent", () => {
    expect(percentDone(1, 3)).toBe(33);
    expect(percentDone(8, 8)).toBe(100);
  });

  it("is zero when there is nothing to tick", () => {
    expect(percentDone(0, 0)).toBe(0);
  });
});
