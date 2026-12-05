import { lazy as reactLazy, type ComponentType } from "react";

const RELOAD_KEY = "patchwork-last-chunk-reload";
const RELOAD_AT_MOST_EVERY_MS = 10_000;

/**
 * React.lazy for pages. When the file of a page cannot be loaded (usually a
 * new build replaced it), the page reloads once to pick up the new files.
 */
export function lazy<Props extends object>(load: () => Promise<{ default: ComponentType<Props> }>) {
  return reactLazy(async () => {
    try {
      return await load();
    } catch (error) {
      const lastReload = Number(sessionStorage.getItem(RELOAD_KEY) ?? 0);
      if (Date.now() - lastReload < RELOAD_AT_MOST_EVERY_MS) throw error;
      sessionStorage.setItem(RELOAD_KEY, String(Date.now()));
      window.location.reload();
      // Show nothing for the moment until the reload takes over.
      const Nothing: ComponentType<Props> = () => null;
      return { default: Nothing };
    }
  });
}
