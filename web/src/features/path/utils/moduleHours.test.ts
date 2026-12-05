import type { TFunction } from "i18next";
import { describe, expect, it } from "vitest";

import { hoursLabel } from "./moduleHours";

// A stand-in for the translator: it shows the key and the number it got.
const t = ((key: string, options: { count: number }) => `${key} ${options.count}`) as TFunction;

describe("hoursLabel", () => {
  it("says how big a module is before it is started", () => {
    expect(hoursLabel(t, { status: "not_started", hours: 40, hoursLeft: 40 })).toBe(
      "common.hours 40",
    );
  });

  it("says what is left while a module is in progress", () => {
    expect(hoursLabel(t, { status: "in_progress", hours: 40, hoursLeft: 30 })).toBe(
      "common.hoursLeft 30",
    );
  });

  it("says how big a module is when nothing is left", () => {
    expect(hoursLabel(t, { status: "in_progress", hours: 40, hoursLeft: 0 })).toBe(
      "common.hours 40",
    );
    expect(hoursLabel(t, { status: "done", hours: 40, hoursLeft: 0 })).toBe("common.hours 40");
  });
});
