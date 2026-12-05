export const ROUTER_CONSTANTS = {
  PATH: { HOME: "/" },
  SETUP: { HOME: "/setup" },
  PROFILE: { HOME: "/profile" },
} as const;

/** What a page may hand to the path page when it sends the learner there. */
export type PathLocationState = {
  /** Modules that just came into the path. Their blocks get a "New" tag. */
  newModuleIds?: number[];
};
