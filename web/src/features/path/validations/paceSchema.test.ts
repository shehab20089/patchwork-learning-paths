import { describe, expect, it } from "vitest";

import { MAX_HOURS_PER_WEEK, paceSchema } from "./paceSchema";

function messagesOf(hours: string): string[] {
  const result = paceSchema.safeParse({ hours });
  return result.success ? [] : result.error.issues.map((issue) => issue.message);
}

describe("paceSchema", () => {
  it("accepts every whole number from 1 to the most hours in a week", () => {
    expect(messagesOf("1")).toEqual([]);
    expect(messagesOf("6")).toEqual([]);
    expect(messagesOf(String(MAX_HOURS_PER_WEEK))).toEqual([]);
  });

  it("drops the spaces around the number", () => {
    const result = paceSchema.safeParse({ hours: " 12 " });
    expect(result.success && result.data.hours).toBe("12");
  });

  it("asks for a number when nothing was typed", () => {
    expect(messagesOf("")).toEqual(["validation.paceEmpty"]);
    expect(messagesOf("   ")).toEqual(["validation.paceEmpty"]);
  });

  it("asks for a whole number", () => {
    for (const typed of ["2.5", "2,5", "six", "-3", "1e1", "6h", "+6"]) {
      expect(messagesOf(typed)).toEqual(["validation.paceWhole"]);
    }
  });

  it("names the range for a number outside it", () => {
    expect(messagesOf("0")).toEqual(["validation.paceRange"]);
    expect(messagesOf("00")).toEqual(["validation.paceRange"]);
    expect(messagesOf(String(MAX_HOURS_PER_WEEK + 1))).toEqual(["validation.paceRange"]);
    expect(messagesOf("999")).toEqual(["validation.paceRange"]);
  });

  it("gives one message at a time", () => {
    for (const typed of ["", "x", "0", "81"]) {
      expect(messagesOf(typed)).toHaveLength(1);
    }
  });
});
