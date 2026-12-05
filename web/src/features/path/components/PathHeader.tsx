import { useTranslation } from "react-i18next";

import { QuiltBlock } from "@/components/QuiltBlock";
import { cn } from "@/lib/utils";
import type { PathModule } from "@/types/api";

import type { Progress } from "../api/types";
import { usePathStore } from "../stores/usePathStore";
import { countByState, MODULE_STATES, percentDone } from "../utils/moduleState";

type PathHeaderProps = {
  /** The title of the goal. Missing while the profile is loading. */
  goalTitle?: string;
  progress: Progress;
  modules: PathModule[];
};

/** The goal, the overall progress, and a legend that can highlight one status. */
export function PathHeader({ goalTitle, progress, modules }: PathHeaderProps) {
  const { t } = useTranslation();
  const filter = usePathStore((s) => s.filter);
  const toggleFilter = usePathStore((s) => s.toggleFilter);
  const counts = countByState(modules);
  const percent = percentDone(progress.checksDone, progress.checksTotal);

  return (
    <div className="flex flex-wrap items-end justify-between gap-6">
      <div className="flex flex-col gap-1.5">
        <span className="text-sm font-semibold text-mist">{t("path.toward")}</span>
        <h1 className="m-0 font-display text-[32px] leading-[1.1] font-extrabold">
          {goalTitle ?? t("path.noGoalTitle")}
        </h1>
        <div className="flex flex-wrap items-center gap-3.5">
          <span
            role="progressbar"
            aria-valuemin={0}
            aria-valuemax={100}
            aria-valuenow={percent}
            aria-label={t("path.progressLabel")}
            className="relative block h-2 w-[300px] max-w-full overflow-hidden rounded bg-cream/15"
          >
            <span
              className="absolute inset-y-0 start-0 bg-gold transition-[width] duration-700"
              style={{ width: `${percent}%` }}
            />
            {/* Gaps that make the bar look like a row of stitches. */}
            <span className="absolute inset-0 bg-[repeating-linear-gradient(90deg,transparent_0_9px,var(--color-night)_9px_12px)]" />
          </span>
          <span className="text-[15px]">
            {t("path.progress", {
              done: progress.modulesDone,
              total: progress.modulesTotal,
              checksDone: progress.checksDone,
              checksTotal: progress.checksTotal,
            })}
          </span>
        </div>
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
