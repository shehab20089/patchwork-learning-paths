import { useTranslation } from "react-i18next";

import { HoursNote } from "@/components/HoursNote";

type ListHoursProps = {
  /** Rough hours for the gap skills that are still on the list. Go adds them up. */
  hours: number;
  /** Skills the learner added by hand. They get their hours when the path is built. */
  addedCount: number;
};

/**
 * How long the list takes, under the title of step 2. It follows every skill
 * that leaves the list or comes back. An empty list shows nothing.
 */
export function ListHours({ hours, addedCount }: ListHoursProps) {
  const { t } = useTranslation();
  if (hours <= 0 && addedCount === 0) return null;

  return (
    <div className="flex flex-col gap-1">
      <p aria-live="polite" className="m-0 flex flex-wrap items-center gap-x-3.5 gap-y-1">
        <HoursNote className="text-[17px] font-bold text-gold">
          {hours > 0 ? t("common.hoursOfLearning", { count: hours }) : t("gap.cut.onlyAdded")}
        </HoursNote>
        {hours > 0 && addedCount > 0 && (
          <span className="text-sm text-cream">
            {t("gap.cut.addedHours", { count: addedCount })}
          </span>
        )}
      </p>
      {hours > 0 && <p className="m-0 text-[13px] text-mist">{t("gap.hoursNote")}</p>}
    </div>
  );
}
