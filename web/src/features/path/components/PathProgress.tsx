import { useTranslation } from "react-i18next";

import type { Progress } from "../api/types";
import { percentDone } from "../utils/moduleState";

/** How far the whole path is: a bar of the ticked checks, and the numbers in words. */
export function PathProgress({ progress }: { progress: Progress }) {
  const { t } = useTranslation();
  const percent = percentDone(progress.checksDone, progress.checksTotal);

  return (
    <>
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
    </>
  );
}
