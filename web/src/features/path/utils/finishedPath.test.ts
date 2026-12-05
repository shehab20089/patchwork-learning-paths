import { describe, expect, it } from "vitest";

import type { PathModule } from "@/types/api";

import { countBySource, edgeStripes, planMoment } from "./finishedPath";

function module(id: number, overrides: Partial<PathModule> = {}): PathModule {
  return {
    skill: { id, name: `Skill ${id}` },
    stage: { number: 1, name: "Foundations" },
    status: "done",
    source: "goal",
    checksDone: 3,
    checksTotal: 3,
    hours: 10,
    hoursLeft: 10,
    ready: false,
    waitsFor: [],
    ...overrides,
  };
}

function modules(count: number): PathModule[] {
  return Array.from({ length: count }, (_, index) => module(index + 1));
}

describe("countBySource", () => {
  it("counts a module the goal needs first as one for the goal", () => {
    const counts = countBySource([
      module(1),
      module(2, { source: "parent" }),
      module(3, { source: "coach" }),
      module(4, { source: "added" }),
      module(5, { source: "added" }),
    ]);
    expect(counts).toEqual({ goal: 2, coach: 1, added: 2 });
  });
});

describe("edgeStripes", () => {
  it("gives every module one stripe of 24 pixels", () => {
    const stripes = edgeStripes(["Golang", "Docker"]);
    expect(stripes).toBe(
      "repeating-linear-gradient(135deg, var(--color-fabric-teal-d1) 0px 24px, var(--color-fabric-coral-d1) 24px 48px)",
    );
  });

  it("still gives one module a striped edge", () => {
    expect(edgeStripes(["Golang"])).toBe(
      "repeating-linear-gradient(135deg, var(--color-fabric-teal-d1) 0px 24px, var(--color-fabric-teal-l1) 24px 48px)",
    );
  });

  it("gives no edge without modules", () => {
    expect(edgeStripes([])).toBe("none");
  });
});

describe("planMoment", () => {
  it("makes a picture about as wide as it is high", () => {
    const plan = planMoment(modules(10), 10, 440);
    expect({ columns: plan.columns, size: plan.size, blanks: plan.blanks }).toEqual({
      columns: 4,
      size: 96,
      blanks: 2,
    });
  });

  it("makes the squares smaller when the picture would be too wide", () => {
    expect(planMoment(modules(10), 10, 276).size).toBe(66);
    expect(planMoment(modules(30), 30, 440).size).toBe(70);
  });

  it("lets the last finished module land after all the others", () => {
    const plan = planMoment(modules(5), 2, 440);
    const last = plan.squares.filter((square) => square.isLast);
    expect(last.map((square) => square.module.skill.id)).toEqual([2]);

    const others = plan.squares.filter((square) => !square.isLast).map((square) => square.delay);
    expect(others).toEqual([0.15, 0.22, 0.29, 0.36]);
    expect(last[0].delay).toBeGreaterThan(Math.max(...others));
    expect(plan.lineAt).toBeGreaterThan(last[0].delay);
    expect(plan.tickAt).toBeGreaterThan(plan.lineAt);
  });

  it("brings every square in from its own side of the picture", () => {
    // Three by three: the corners, the edges and the middle.
    const from = planMoment(modules(9), 9, 440).squares.map((square) => square.from);
    expect(from[0]).toEqual({ x: -56, y: -48, turn: -10, scale: 0.82 });
    expect(from[1]).toEqual({ x: 0, y: -48, turn: 7, scale: 0.82 });
    expect(from[4]).toEqual({ x: 0, y: 0, turn: 0, scale: 0.5 });
    expect(from[8]).toEqual({ x: 56, y: 48, turn: -10, scale: 0.82 });
  });

  it("plans a path of one module", () => {
    const plan = planMoment(modules(1), 1, 440);
    expect({ columns: plan.columns, blanks: plan.blanks }).toEqual({ columns: 1, blanks: 0 });
    expect(plan.squares[0]).toMatchObject({ isLast: true, delay: 0.4 });
    expect(plan.scraps).toHaveLength(14);
  });

  it("plans nothing for no modules", () => {
    const plan = planMoment([], 1, 440);
    expect(plan.squares).toEqual([]);
    expect(plan.scraps).toEqual([]);
  });
});
