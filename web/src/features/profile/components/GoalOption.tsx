import { useId } from "react";
import { Check } from "lucide-react";
import { useTranslation } from "react-i18next";

import { HoursNote } from "@/components/HoursNote";
import { cn } from "@/lib/utils";

import type { GoalFit } from "../api/types";

type GoalOptionProps = {
  checked: boolean;
  onPick: () => void;
  title: string;
  summary: string;
  /**
   * How far the goal is from the learner's skills. Missing for a goal in the
   * learner's own words, and when Go could not be asked.
   */
  fit?: GoalFit;
  /** How many skills the goal itself names. */
  total?: number;
  /** The first numbers are on their way. */
  loading?: boolean;
  /** The numbers on screen belong to the skills of a moment ago. */
  updating?: boolean;
};

/** One goal to pick. A ready-made goal also says how far it is for this learner. */
export function GoalOption({
  checked,
  onPick,
  title,
  summary,
  fit,
  total = 0,
  loading = false,
  updating = false,
}: GoalOptionProps) {
  const { t } = useTranslation();
  const titleId = useId();
  const pillId = useId();
  const summaryId = useId();
  const numbersId = useId();
  // Ids of parts that are not on screen are left out by the browser.
  const describedBy = [fit?.closest && pillId, summaryId, fit && numbersId]
    .filter(Boolean)
    .join(" ");

  return (
    <button
      type="button"
      role="radio"
      aria-checked={checked}
      aria-labelledby={titleId}
      aria-describedby={describedBy}
      onClick={onPick}
      className={cn(
        "flex min-h-[54px] items-start gap-3.5 rounded-xl border-2 px-3.5 py-1.5 text-start",
        checked ? "border-gold bg-gold/12" : "border-cream/20 hover:border-cream/45",
      )}
    >
      <span
        aria-hidden="true"
        className={cn(
          "mt-0.5 size-[18px] shrink-0 rounded-full border-2 border-cream shadow-[inset_0_0_0_3px_var(--color-panel)]",
          checked ? "bg-gold" : "bg-transparent",
        )}
      />
      <span className="flex flex-col gap-0.5">
        <span className="flex flex-wrap items-center gap-x-2.5 gap-y-0.5">
          <span id={titleId} className="font-bold">
            {title}
          </span>
          {fit?.closest && (
            <span
              id={pillId}
              className="inline-flex items-center rounded-md border border-mint/45 bg-mint/15 px-2 py-px text-[13px] leading-[18px] font-bold whitespace-nowrap text-mint"
            >
              {t("profile.compare.fewest")}
            </span>
          )}
        </span>
        <span id={summaryId} className="text-sm text-mist">
          {summary}
        </span>

        {loading && (
          <span aria-hidden="true" className="mt-1.5 flex min-h-[22px] items-center gap-3">
            <span className="h-3 w-[104px] rounded-md bg-cream/18 motion-safe:animate-pulse" />
            <span className="h-3 w-[84px] rounded-md bg-cream/18 motion-safe:animate-pulse" />
          </span>
        )}
        {!loading && fit && (
          // The delay keeps a fast answer from dimming the numbers at all. The spaces
          // between the parts are for a screen reader: a row of boxes shows none.
          <span
            id={numbersId}
            className={cn(
              "mt-1.5 flex min-h-[22px] flex-wrap items-center gap-x-3.5 gap-y-0.5 transition-opacity delay-150 duration-200 motion-reduce:transition-none",
              updating && "opacity-60",
            )}
          >
            {fit.hours > 0 ? (
              <>
                <HoursNote
                  className={cn("text-[15px] font-bold", checked ? "text-gold" : "text-cream")}
                >
                  {t("common.hours", { count: fit.hours })}
                </HoursNote>{" "}
                <span className="text-[13px] leading-[18px] whitespace-nowrap text-mist">
                  {t("profile.compare.toLearn", { count: fit.missing })}
                </span>{" "}
                {fit.have > 0 && (
                  <span className="text-[13px] leading-[18px] font-semibold whitespace-nowrap text-mint">
                    {t("profile.compare.have", { have: fit.have, count: total })}
                  </span>
                )}
              </>
            ) : (
              // Nothing left to learn is said in words, never as "0 hours".
              <span className="inline-flex items-center gap-1.5 text-sm font-semibold text-mint">
                <Check aria-hidden="true" className="size-[15px] shrink-0" strokeWidth={3.4} />
                {t("profile.compare.covered")}
              </span>
            )}
          </span>
        )}
      </span>
    </button>
  );
}
