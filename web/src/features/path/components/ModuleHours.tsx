import { useTranslation } from "react-i18next";

import { SizeBar } from "@/components/SizeBar";
import { cn } from "@/lib/utils";
import type { PathModule } from "@/types/api";

import { BAR_TONE, hoursKindOf, hoursWords, type HoursKind } from "../utils/moduleHours";
import { stateOf } from "../utils/moduleState";

const INK: Record<HoursKind, string> = {
  size: "text-mist",
  toGo: "font-semibold text-gold",
  allTicked: "font-semibold text-mint",
};

type ModuleHoursProps = {
  module: PathModule;
  /** "tile": the words over a full bar, under a square. "line": a short bar with the words beside it. */
  layout: "tile" | "line";
};

/**
 * How long a module takes: a few words and a size bar. It shows nothing when
 * the hours are not known.
 */
export function ModuleHours({ module, layout }: ModuleHoursProps) {
  const { t } = useTranslation();
  const kind = hoursKindOf(module);
  // A line has nothing to add once nothing is left.
  if (!kind || (layout === "line" && kind === "allTicked")) return null;

  const tone = BAR_TONE[stateOf(module)];
  const words = (
    <span className={cn("text-[13px] leading-[18px] whitespace-nowrap", INK[kind])}>
      {hoursWords(t, module, kind)}
    </span>
  );

  if (layout === "line") {
    return (
      <span className="mt-[3px] flex items-center gap-2">
        <SizeBar
          hours={module.hours}
          hoursLeft={module.hoursLeft}
          tone={tone}
          className="h-[5px] w-14"
        />
        {words}
      </span>
    );
  }
  return (
    <span className="flex flex-col items-center gap-1">
      {words}
      <SizeBar hours={module.hours} hoursLeft={module.hoursLeft} tone={tone} />
    </span>
  );
}
