import type { TFunction } from "i18next";

import type { SizeBarTone } from "@/components/SizeBar";
import type { PathModule } from "@/types/api";

import type { ModuleState } from "./moduleState";

/**
 * What a module says about its time:
 * - size: how big it is ("about 40 hours")
 * - toGo: what is left while it is in progress ("about 15 hours to go")
 * - allTicked: in progress with nothing left, so it only waits for "Mark done"
 */
export type HoursKind = "size" | "toGo" | "allTicked";

type ModuleTime = Pick<PathModule, "status" | "hours" | "hoursLeft">;

/**
 * Names the case. Go works out the hours and the hours left. The answer is
 * null when the hours are not known, and the screen then shows nothing.
 */
export function hoursKindOf(module: ModuleTime): HoursKind | null {
  if (!(module.hours > 0)) return null;
  if (module.status !== "in_progress") return "size";
  return module.hoursLeft > 0 ? "toGo" : "allTicked";
}

/** The words for a case. They always read as rough: "about". */
export function hoursWords(t: TFunction, module: ModuleTime, kind: HoursKind): string {
  switch (kind) {
    case "size":
      return t("common.hours", { count: module.hours });
    case "toGo":
      return t("common.hoursToGo", { count: module.hoursLeft });
    case "allTicked":
      return t("path.hoursAllTicked");
  }
}

/** The colour of the part of a size bar that is still to go. A done module has no such part. */
export const BAR_TONE: Record<ModuleState, SizeBarTone> = {
  done: "cream",
  doing: "gold",
  ready: "cream",
  later: "quiet",
};
