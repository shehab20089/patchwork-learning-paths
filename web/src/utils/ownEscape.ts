/**
 * The props of a part that closes itself on Escape, like an open form inside
 * a window. Spread them on its outermost element.
 */
export const OWN_ESCAPE = { "data-own-escape": "" } as const;

/**
 * True when a key was pressed inside a part that handles Escape itself. A
 * window asks this before it closes, so one press closes one thing.
 */
export function hasOwnEscape(target: EventTarget | null): boolean {
  return target instanceof Element && target.closest("[data-own-escape]") !== null;
}
