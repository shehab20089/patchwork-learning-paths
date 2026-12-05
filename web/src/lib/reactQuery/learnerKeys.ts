/**
 * The root of every query key that holds data about the learner. The key
 * factories of the features build on it, so one call can refresh all of it
 * after a change that touches everything, such as a new profile.
 */
export const learnerKeys = {
  all: ["learner"] as const,
  /** Answers of the coach. They are thrown away when the profile changes. */
  coach: () => [...learnerKeys.all, "coach"] as const,
};
