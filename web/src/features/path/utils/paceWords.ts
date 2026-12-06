import type { Pace } from "../api/types";

const WEEKS_IN_A_YEAR = 52;
/** Up to this many weeks the day is named. After that the month is exact enough. */
const LAST_WEEK_WITH_A_DAY = 8;

/** How long the rest of the path takes, in the unit a person would say it in. */
export type PaceSpan = { unit: "weeks" | "years"; count: number };

/** Whole weeks up to a year. Over a year, the whole years that have surely passed. */
export function toPaceSpan(weeks: number): PaceSpan {
  if (weeks > WEEKS_IN_A_YEAR) {
    return { unit: "years", count: Math.floor(weeks / WEEKS_IN_A_YEAR) };
  }
  return { unit: "weeks", count: weeks };
}

/** True when the rest of the path takes more than a year at this pace. */
export function isLongRoad(weeks: number): boolean {
  return weeks > WEEKS_IN_A_YEAR;
}

/**
 * Reads a day like "2027-05-02" as that day on the learner's own calendar.
 * new Date("2027-05-02") is midnight in UTC, which is the day before in
 * time zones west of it.
 */
export function parseDay(day: string): Date {
  const [year = NaN, month = NaN, date = NaN] = day.split("-").map(Number);
  return new Date(year, month - 1, date);
}

/** English names the day before the month here, as "13 December". */
export function toDateLocale(language: string): string {
  return language === "en" ? "en-GB" : language;
}

/**
 * The day a pace ends, in words that get less exact the further away it is:
 * "13 December" within eight weeks, "May 2027" within a year, "2030" after.
 * The clock of the browser is never read: Go counted the weeks from today.
 */
export function toFinishWords(pace: Pick<Pace, "weeks" | "finishBy">, language: string): string {
  const finish = parseDay(pace.finishBy);
  const say = (parts: Intl.DateTimeFormatOptions) =>
    new Intl.DateTimeFormat(toDateLocale(language), parts).format(finish);

  if (isLongRoad(pace.weeks)) return say({ year: "numeric" });
  if (pace.weeks > LAST_WEEK_WITH_A_DAY) return say({ month: "long", year: "numeric" });

  // Today is the last day minus the weeks, so the year of today is known.
  const today = new Date(
    finish.getFullYear(),
    finish.getMonth(),
    finish.getDate() - 7 * pace.weeks,
  );
  const endsThisYear = today.getFullYear() === finish.getFullYear();
  return say({ day: "numeric", month: "long", ...(endsThisYear ? {} : { year: "numeric" }) });
}
