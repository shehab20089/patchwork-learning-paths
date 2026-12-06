import type { Resources } from "../api/types";

/** Go refuses a call that lists more addresses than this. */
export const MAX_LINKS_TO_LEAVE_OUT = 30;

/**
 * The addresses a search for other links has to leave out: the ones the
 * learner got before and the ones on screen now, each once. When there are
 * more than Go takes, the oldest are dropped.
 */
export function linksToLeaveOut(before: readonly string[], onScreen: readonly string[]): string[] {
  const all = [...new Set([...before, ...onScreen])];
  return all.slice(-MAX_LINKS_TO_LEAVE_OUT);
}

/**
 * How a search for other links ended:
 * - found: the AI coach picked pages the learner did not get before
 * - nothingNew: the search worked, but every page it found was shown before
 * - notFromAi: the AI coach failed, and Go answered with ready-made searches
 */
export type OtherLinksOutcome = "found" | "nothingNew" | "notFromAi";

/** Names the case. Only "found" may take the place of the links on screen. */
export function otherLinksOutcome(answer: Resources): OtherLinksOutcome {
  if (answer.source !== "ai") return "notFromAi";
  return answer.resources.length > 0 ? "found" : "nothingNew";
}
