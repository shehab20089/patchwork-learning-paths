import { describe, expect, it } from "vitest";

import { isLongRoad, parseDay, toDateLocale, toFinishWords, toPaceSpan } from "./paceWords";

describe("toPaceSpan", () => {
  it("counts in weeks up to a year", () => {
    expect(toPaceSpan(1)).toEqual({ unit: "weeks", count: 1 });
    expect(toPaceSpan(21)).toEqual({ unit: "weeks", count: 21 });
    expect(toPaceSpan(52)).toEqual({ unit: "weeks", count: 52 });
  });

  it("counts the whole years once it is over a year", () => {
    expect(toPaceSpan(53)).toEqual({ unit: "years", count: 1 });
    expect(toPaceSpan(103)).toEqual({ unit: "years", count: 1 });
    expect(toPaceSpan(104)).toEqual({ unit: "years", count: 2 });
    expect(toPaceSpan(181)).toEqual({ unit: "years", count: 3 });
  });
});

describe("isLongRoad", () => {
  it("is true only over a year", () => {
    expect(isLongRoad(52)).toBe(false);
    expect(isLongRoad(53)).toBe(true);
  });
});

describe("parseDay", () => {
  it("reads the day as it stands, in any time zone", () => {
    const day = parseDay("2027-05-02");
    expect([day.getFullYear(), day.getMonth(), day.getDate()]).toEqual([2027, 4, 2]);
  });

  it("reads the first and the last day of a year", () => {
    const first = parseDay("2027-01-01");
    const last = parseDay("2026-12-31");
    expect([first.getFullYear(), first.getMonth(), first.getDate()]).toEqual([2027, 0, 1]);
    expect([last.getFullYear(), last.getMonth(), last.getDate()]).toEqual([2026, 11, 31]);
  });
});

describe("toDateLocale", () => {
  it("puts the day before the month in English", () => {
    expect(toDateLocale("en")).toBe("en-GB");
  });

  it("leaves another language as it is", () => {
    expect(toDateLocale("ar")).toBe("ar");
  });
});

describe("toFinishWords", () => {
  it("names the day when it is within eight weeks", () => {
    expect(toFinishWords({ weeks: 1, finishBy: "2026-12-13" }, "en")).toBe("13 December");
    expect(toFinishWords({ weeks: 2, finishBy: "2026-12-20" }, "en")).toBe("20 December");
  });

  it("adds the year to a day in the next year", () => {
    // Eight weeks from 6 December 2026.
    expect(toFinishWords({ weeks: 8, finishBy: "2027-01-31" }, "en")).toBe("31 January 2027");
  });

  it("leaves the year out when the day is still in this year", () => {
    // Eight weeks from 1 January 2027.
    expect(toFinishWords({ weeks: 8, finishBy: "2027-02-26" }, "en")).toBe("26 February");
  });

  it("names only the month from nine weeks to a year", () => {
    expect(toFinishWords({ weeks: 9, finishBy: "2027-02-07" }, "en")).toBe("February 2027");
    expect(toFinishWords({ weeks: 21, finishBy: "2027-05-02" }, "en")).toBe("May 2027");
    expect(toFinishWords({ weeks: 52, finishBy: "2027-12-05" }, "en")).toBe("December 2027");
  });

  it("names only the year when it is over a year away", () => {
    expect(toFinishWords({ weeks: 53, finishBy: "2027-12-12" }, "en")).toBe("2027");
    expect(toFinishWords({ weeks: 181, finishBy: "2030-05-26" }, "en")).toBe("2030");
  });
});
