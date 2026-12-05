import type { TFunction } from "i18next";
import { describe, expect, it } from "vitest";

import { hoursKindOf, hoursWords } from "./moduleHours";

// A stand-in for the translator: it shows the key and the number it got.
const t = ((key: string, options?: { count: number }) =>
  options ? `${key} ${options.count}` : key) as unknown as TFunction;

describe("hoursKindOf", () => {
  it("says how big a module is before it is started and when it is done", () => {
    expect(hoursKindOf({ status: "not_started", hours: 40, hoursLeft: 40 })).toBe("size");
    expect(hoursKindOf({ status: "done", hours: 40, hoursLeft: 0 })).toBe("size");
  });

  it("says what is left while a module is in progress", () => {
    expect(hoursKindOf({ status: "in_progress", hours: 40, hoursLeft: 30 })).toBe("toGo");
  });

  it("says that every check is ticked when nothing is left", () => {
    expect(hoursKindOf({ status: "in_progress", hours: 40, hoursLeft: 0 })).toBe("allTicked");
  });

  it("says nothing when the hours are not known", () => {
    expect(hoursKindOf({ status: "not_started", hours: 0, hoursLeft: 0 })).toBeNull();
  });
});

describe("hoursWords", () => {
  const module = { status: "in_progress", hours: 40, hoursLeft: 30 } as const;

  it("uses the whole module for its size and the rest for what is to go", () => {
    expect(hoursWords(t, module, "size")).toBe("common.hours 40");
    expect(hoursWords(t, module, "toGo")).toBe("common.hoursToGo 30");
  });

  it("never says zero hours", () => {
    expect(hoursWords(t, { ...module, hoursLeft: 0 }, "allTicked")).toBe("path.hoursAllTicked");
  });
});
