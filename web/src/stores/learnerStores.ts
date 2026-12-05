import type { StoreApi } from "zustand";

// Feature stores hold what the screens remember about the learner between
// pages: the status that is highlighted, the suggestions that were declined,
// the dialog that is open. When the learner starts over, all of that has to
// go. A feature store signs up here, so this file does not need to know the
// features.

const resets = new Set<() => void>();

/** Signs a store up to go back to its first state when the learner starts over. */
export function resetOnStartOver<T>(store: StoreApi<T>): void {
  resets.add(() => store.setState(store.getInitialState(), true));
}

/** Puts every signed-up store back to its first state. */
export function resetLearnerStores(): void {
  for (const reset of resets) reset();
}
