import { describe, expect, it } from "vitest";

import { layoutBlock } from "./quiltBlock";

describe("layoutBlock", () => {
  it("makes two logs for every round", () => {
    expect(layoutBlock(100, 4).logs).toHaveLength(8);
  });

  it("fills the whole square, without gaps or overlaps", () => {
    for (const rounds of [1, 2, 3, 4, 5, 6]) {
      const { centre, logs } = layoutBlock(120, rounds);
      const area = centre.side ** 2 + logs.reduce((sum, log) => sum + log.width * log.height, 0);
      expect(area).toBeCloseTo(120 * 120, 6);
    }
  });

  it("keeps every log inside the block", () => {
    const { logs, size } = layoutBlock(104, 5);
    for (const log of logs) {
      expect(log.x).toBeGreaterThanOrEqual(-1e-9);
      expect(log.y).toBeGreaterThanOrEqual(-1e-9);
      expect(log.x + log.width).toBeLessThanOrEqual(size + 1e-9);
      expect(log.y + log.height).toBeLessThanOrEqual(size + 1e-9);
    }
  });

  it("sews odd rounds on top and right, even rounds below and left", () => {
    const sides = layoutBlock(100, 2).logs.map((log) => `${log.round}:${log.side}`);
    expect(sides).toEqual(["1:top", "1:right", "2:bottom", "2:left"]);
  });

  it("draws at least one round", () => {
    expect(layoutBlock(100, 0).rounds).toBe(1);
  });
});
