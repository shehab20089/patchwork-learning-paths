import type { TFunction } from "i18next";

import type { PathModule } from "@/types/api";

/**
 * How long a module takes, in words. Go works out the hours and the hours
 * left: this only picks the sentence. A module that is under way says what
 * is left, any other module says how big it is.
 */
export function hoursLabel(
  t: TFunction,
  module: Pick<PathModule, "status" | "hours" | "hoursLeft">,
): string {
  return module.status === "in_progress" && module.hoursLeft > 0
    ? t("common.hoursLeft", { count: module.hoursLeft })
    : t("common.hours", { count: module.hours });
}
