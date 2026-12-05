import { useSyncExternalStore } from "react";

/**
 * Whether a CSS media query matches right now. Use it only where CSS cannot
 * do the job, for example for a size that is worked out in code.
 */
export function useMediaQuery(query: string): boolean {
  return useSyncExternalStore(
    (onChange) => {
      const list = window.matchMedia(query);
      list.addEventListener("change", onChange);
      return () => list.removeEventListener("change", onChange);
    },
    () => window.matchMedia(query).matches,
  );
}
