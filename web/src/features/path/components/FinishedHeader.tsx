import { Check } from "lucide-react";
import { useTranslation } from "react-i18next";

import { HoursNote } from "@/components/HoursNote";
import type { Goal } from "@/features/profile";
import { cn } from "@/lib/utils";

import type { Progress } from "../api/types";
import { DownloadPath } from "./DownloadPath";
import { PathProgress } from "./PathProgress";

type FinishedHeaderProps = {
  /** The goal of the learner. Missing while the profile is loading. */
  goal?: Goal | null;
  progress: Progress;
  /** Rough hours of all modules together, as Go adds them up. */
  hoursTotal: number;
  /** Let the tick drop on, as part of the entrance. */
  entrance: boolean;
};

/** The top of My path once every module is done: the goal, with a big tick. */
export function FinishedHeader({ goal, progress, hoursTotal, entrance }: FinishedHeaderProps) {
  const { t } = useTranslation();

  return (
    <div className="flex animate-fade items-center gap-[22px] px-1.5 py-0.5 max-sm:items-start max-sm:gap-3.5">
      <span
        aria-hidden="true"
        className={cn(
          "flex size-[68px] shrink-0 items-center justify-center rounded-full bg-mint text-forest ring-4 ring-night outline-2 outline-offset-4 outline-mint/55 max-sm:mt-1 max-sm:size-12",
          entrance && "animate-pin [animation-delay:0.7s]",
        )}
      >
        <Check className="size-[38px] max-sm:size-[26px]" strokeWidth={3.4} />
      </span>

      <div className="flex min-w-0 flex-col gap-1">
        <p className="m-0 flex flex-wrap items-baseline gap-x-2.5 text-[15px] font-semibold text-mist">
          <b className="font-display text-[23px] font-extrabold text-gold max-sm:w-full">
            {t("path.done.cheer")}
          </b>
          <span>{t("path.done.toward")}</span>
        </p>
        <h1 className="m-0 font-display text-4xl leading-[1.12] font-extrabold wrap-anywhere max-sm:text-[27px]">
          {goal?.title ?? t("path.noGoalTitle")}
        </h1>
        <div className="flex flex-wrap items-center gap-x-3.5 gap-y-2">
          {goal && (
            <span className="rounded-full bg-cream px-[11px] py-1 text-sm leading-[18px] font-bold text-ink">
              {t(`profile.kinds.${goal.kind}`)}
            </span>
          )}
          <PathProgress progress={progress} />
          {hoursTotal > 0 && (
            <HoursNote className="text-[15px] text-mint max-sm:w-full">
              {t("common.hoursOfLearning", { count: hoursTotal })}
            </HoursNote>
          )}
        </div>
        <DownloadPath look="button" />
      </div>
    </div>
  );
}
