import { useTranslation } from "react-i18next";

import { HoursNote } from "@/components/HoursNote";
import { QuiltBlock } from "@/components/QuiltBlock";
import { SizeBar } from "@/components/SizeBar";
import type { ProfileBody } from "@/features/profile";
import { getErrorMessage } from "@/utils/getErrorMessage";

import { useDraftGap } from "../hooks/useDraftGap";

/**
 * The gap while the learner is still editing: the blocks the quilt would be
 * made of. It follows every change of the skills and the goal.
 */
export function PatternPreview({ draft }: { draft: ProfileBody }) {
  const { t } = useTranslation();
  const { missing, have, hours, hasGoal, isLoading, error } = useDraftGap(draft);

  return (
    <section
      aria-live="polite"
      className="flex flex-col gap-4 rounded-[22px] border-[10px] border-frame bg-quilt px-[18px] pt-3.5 pb-[18px] max-sm:border-[6px] max-sm:px-3"
    >
      <div className="flex flex-col gap-1">
        <h2 className="m-0 font-display text-[19px] font-extrabold">
          {hasGoal
            ? t("gap.pattern.title", { count: missing.length })
            : t("gap.pattern.titleNoGoal")}
        </h2>
        {hours > 0 && (
          <p className="m-0 flex flex-wrap items-center gap-x-3 gap-y-0.5">
            <HoursNote className="text-[15px] text-gold">
              {t("common.hoursOfLearning", { count: hours })}
            </HoursNote>
            <span className="text-[13px] text-mist">{t("gap.hoursNote")}</span>
          </p>
        )}
        {have.length > 0 && (
          <p className="m-0 text-sm text-mist">
            {t("gap.covered", { skills: have.map((skill) => skill.name).join(", ") })}
          </p>
        )}
      </div>

      {isLoading && <p className="m-0 text-mist">{t("common.loading")}</p>}
      {error && (
        <p role="alert" className="m-0 font-semibold text-salmon">
          {getErrorMessage(error, t("common.unknownError"))}
        </p>
      )}
      {hasGoal && !isLoading && !error && missing.length === 0 && (
        <p className="m-0 text-mist">{t("gap.pattern.nothingMissing")}</p>
      )}

      {/* A phone shows three squares in a row, whatever its width. */}
      <ul className="m-0 flex list-none flex-wrap gap-x-3 gap-y-4 p-0 max-sm:grid max-sm:grid-cols-3 max-sm:gap-x-2">
        {missing.map((item) => (
          <li
            key={item.skill.id}
            className="flex w-[100px] flex-col items-center gap-2 max-sm:w-auto"
          >
            <QuiltBlock name={item.skill.name} size={68} className="animate-drop" />
            <span className="flex flex-col items-center gap-1">
              <span className="text-center text-[13px] leading-tight font-semibold">
                {item.skill.name}
              </span>
              <SizeBar hours={item.hours} className="h-[5px] w-[68px]" />
              {item.hours > 0 && (
                <span className="text-center text-[13px] leading-[18px] whitespace-nowrap text-mist max-sm:whitespace-normal">
                  {t("common.hours", { count: item.hours })}
                </span>
              )}
            </span>
          </li>
        ))}
      </ul>
    </section>
  );
}
