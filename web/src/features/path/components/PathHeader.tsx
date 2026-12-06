import { useTranslation } from "react-i18next";

import { HoursNote } from "@/components/HoursNote";
import { QuiltBlock } from "@/components/QuiltBlock";
import { cn } from "@/lib/utils";
import type { PathModule } from "@/types/api";

import type { Progress } from "../api/types";
import { usePathStore } from "../stores/usePathStore";
import { countByState, MODULE_STATES } from "../utils/moduleState";
import { DownloadPath } from "./DownloadPath";
import { PaceSlot } from "./PaceSlot";
import { PathProgress } from "./PathProgress";

type PathHeaderProps = {
  /** The title of the goal. Missing while the profile is loading. */
  goalTitle?: string;
  progress: Progress;
  /** Rough hours of the whole path and of what is still to go, as Go adds them up. */
  hoursTotal: number;
  hoursLeft: number;
  modules: PathModule[];
};

/** The goal, the overall progress, and a legend that can highlight one status. */
export function PathHeader({
  goalTitle,
  progress,
  hoursTotal,
  hoursLeft,
  modules,
}: PathHeaderProps) {
  const { t } = useTranslation();
  const filter = usePathStore((s) => s.filter);
  const toggleFilter = usePathStore((s) => s.toggleFilter);
  const counts = countByState(modules);
  // Before the first tick the whole path is still to go, so one number says it all.
  const hasStarted = hoursLeft < hoursTotal;

  return (
    <div className="flex flex-wrap items-end justify-between gap-6">
      <div className="flex flex-col gap-1.5">
        <span className="text-sm font-semibold text-mist">{t("path.toward")}</span>
        <h1 className="m-0 font-display text-[32px] leading-[1.1] font-extrabold">
          {goalTitle ?? t("path.noGoalTitle")}
        </h1>
        <div className="flex flex-wrap items-center gap-3.5">
          <PathProgress progress={progress} />
        </div>
        {/* The time has a line of its own, so the legend stays beside the title. */}
        {hoursLeft > 0 && (
          <p className="m-0 flex flex-wrap items-center gap-x-2">
            <HoursNote className="text-[15px] text-gold">
              {hasStarted
                ? t("common.hoursToGo", { count: hoursLeft })
                : t("common.hoursOfLearning", { count: hoursTotal })}
            </HoursNote>
            {hasStarted && (
              <span className="text-sm text-mist">
                {t("path.hoursOfTotal", { total: hoursTotal })}
              </span>
            )}
          </p>
        )}
        <PaceSlot />
        {/* Last, so it does not move when the pace opens or changes. */}
        {modules.length > 0 && <DownloadPath look="link" />}
      </div>

      <div role="group" aria-label={t("path.legendLabel")} className="flex flex-wrap gap-2.5">
        {MODULE_STATES.map((state) => (
          <button
            key={state}
            type="button"
            aria-pressed={filter === state}
            onClick={() => toggleFilter(state)}
            className={cn(
              "flex min-h-[52px] items-center gap-[11px] rounded-xl border-2 py-1.5 ps-[11px] pe-4 text-start",
              filter === state ? "border-gold bg-gold/12" : "border-cream/20 hover:border-cream/45",
            )}
          >
            <QuiltBlock
              name=""
              fabric="teal"
              size={32}
              rounds={2}
              sewn={1}
              mode={state}
              showGlyph={false}
            />
            <span className="flex flex-col">
              <b className="text-lg leading-tight">{counts[state]}</b>
              <span className="text-sm text-mist">{t(`path.states.${state}`)}</span>
            </span>
          </button>
        ))}
      </div>
    </div>
  );
}
