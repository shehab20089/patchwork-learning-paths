import type { CSSProperties } from "react";
import { useTranslation } from "react-i18next";

import { HoursNote } from "@/components/HoursNote";
import { QuiltBlock } from "@/components/QuiltBlock";
import { Button } from "@/components/ui/button";
import { DialogTitle } from "@/components/ui/dialog";
import { useProfile } from "@/features/profile";
import { PHONE_QUERY } from "@/constants/media";
import { useMediaQuery } from "@/hooks/useMediaQuery";
import { cn } from "@/lib/utils";

import type { Outcome } from "../api/types";
import { usePath } from "../hooks/usePath";
import { usePathStore } from "../stores/usePathStore";
import { planMoment } from "../utils/finishedPath";
import { GoldLine } from "./GoldLine";
import { DoneBadge } from "./QuiltMarks";

/** How wide the picture of all modules may get, in pixels. */
const PICTURE_WIDTH = { desktop: 440, phone: 276 };

/**
 * The moment the learner finishes the path. It takes the place of the module
 * in the dialog, right after the last "Mark done": every module flies
 * together into one picture, and the learner goes on to see the whole path.
 * That the path is done is Go's answer.
 */
export function PathMoment({ outcome }: { outcome: Outcome }) {
  const { t } = useTranslation();
  const { modules, hoursTotal } = usePath();
  const { profile } = useProfile();
  const closeModule = usePathStore((s) => s.closeModule);
  const isPhone = useMediaQuery(PHONE_QUERY);

  const { progress } = outcome;
  const plan = planMoment(
    modules,
    outcome.module.skill.id,
    isPhone ? PICTURE_WIDTH.phone : PICTURE_WIDTH.desktop,
  );
  const profileSkillCount = profile?.skills.length ?? 0;

  return (
    <div className="flex flex-wrap">
      <div className="cutting-mat relative flex min-h-[420px] flex-[1_1_400px] flex-col items-center justify-center gap-[34px] overflow-hidden px-6 py-9 max-sm:gap-[18px] max-sm:px-3 max-sm:pt-[82px] max-sm:pb-[22px] lg:min-h-[640px]">
        {/* Scraps of cloth fall once. They are only seen while they move. */}
        {plan.scraps.map((scrap, index) => (
          <span
            // The scraps never change places, so their place can be their key.
            key={index}
            aria-hidden="true"
            className="pointer-events-none absolute top-0 animate-scrap border border-ink/30 opacity-0"
            style={
              {
                left: `${scrap.left}%`,
                width: scrap.size,
                height: scrap.size,
                background: scrap.colour,
                animationDelay: `${scrap.delay}s`,
                animationDuration: `${scrap.duration}s`,
                "--scrap-x": `${scrap.fall.x}px`,
                "--scrap-y": `${scrap.fall.y}px`,
                "--scrap-from": `${scrap.fall.from}deg`,
                "--scrap-to": `${scrap.fall.to}deg`,
              } as CSSProperties
            }
          />
        ))}

        <div
          role="img"
          aria-label={t("module.moment.pictureLabel", { count: modules.length })}
          className="relative p-3.5"
        >
          {/* A picture keeps its shape in right-to-left languages. */}
          <div
            dir="ltr"
            className="grid gap-1"
            style={{ gridTemplateColumns: `repeat(${plan.columns}, ${plan.size}px)` }}
          >
            {plan.squares.map(({ module, isLast, delay, from }) => (
              <span
                key={module.skill.id}
                className={cn(
                  "relative block",
                  isLast
                    ? "z-[2] animate-land outline-[3px] outline-offset-1 outline-gold"
                    : "animate-join",
                )}
                style={
                  {
                    animationDelay: `${delay}s`,
                    "--join-x": `${from.x}px`,
                    "--join-y": `${from.y}px`,
                    "--join-turn": `${from.turn}deg`,
                    "--join-scale": from.scale,
                  } as CSSProperties
                }
              >
                <QuiltBlock
                  name={module.skill.name}
                  size={plan.size}
                  rounds={module.checksTotal}
                  mode="done"
                />
              </span>
            ))}
            {Array.from({ length: plan.blanks }, (_, index) => (
              <span
                key={`blank-${index}`}
                className="backing-stripes block"
                style={{ width: plan.size, height: plan.size }}
              />
            ))}
          </div>
          <GoldLine inset={0} runAfter={plan.lineAt} />
          <DoneBadge
            className="-end-[18px] -top-5 z-[4] size-[62px] animate-pin ring-[5px] ring-well"
            style={{ animationDelay: `${plan.tickAt}s` }}
          />
        </div>

        <div className="relative flex flex-col items-center gap-1.5 text-center">
          <span className="font-display text-2xl font-extrabold">
            {t("module.moment.modules", {
              done: progress.modulesDone,
              total: progress.modulesTotal,
            })}
          </span>
          <span className="text-[15px] text-mist">
            {t("module.moment.checks", { done: progress.checksDone, total: progress.checksTotal })}
          </span>
          {hoursTotal > 0 && (
            <HoursNote className="text-[15px] text-mint">
              {t("common.hoursOfLearning", { count: hoursTotal })}
            </HoursNote>
          )}
        </div>
      </div>

      <div className="flex min-w-0 flex-[1.7_1_520px] flex-col justify-center gap-[18px] px-11 py-12 max-sm:gap-3 max-sm:px-[18px] max-sm:pt-5 max-sm:pb-[22px]">
        <div className="flex flex-col gap-1.5 sm:pe-14">
          <span className="text-sm font-semibold text-mist">
            {t("module.moment.last", { skill: outcome.module.skill.name })}
          </span>
          <DialogTitle className="text-[34px] leading-[1.12] max-sm:text-[26px]">
            {t("module.moment.title")}
          </DialogTitle>
          <span className="self-start rounded-full bg-mint px-[11px] py-1 text-sm leading-[18px] font-bold text-ink">
            {t("module.moment.chip")}
          </span>
        </div>

        <p className="m-0 text-[17px] leading-relaxed max-sm:text-base">
          {t("module.moment.text", {
            count: progress.modulesTotal,
            goal: profile?.goal?.title ?? t("path.noGoalTitle"),
          })}
        </p>
        {profileSkillCount > 0 && (
          <p className="m-0 text-[17px] leading-relaxed max-sm:text-base">
            {t("module.moment.profileSkills", { count: profileSkillCount })}
          </p>
        )}

        <Button size="xl" className="self-start max-sm:self-stretch" onClick={closeModule}>
          {t("module.moment.see")}
        </Button>
      </div>
    </div>
  );
}
