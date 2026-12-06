import { useId } from "react";
import { Check, Sparkles } from "lucide-react";
import { useTranslation } from "react-i18next";

import {
  CoachBadge,
  CoachCallFailed,
  CoachProblemNote,
  CoachWaiting,
} from "@/components/CoachSource";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";

import type { FoundSkill } from "../api/types";
import type { ExperienceCoachState } from "../hooks/useExperienceCoach";

type ExperienceCoachProps = {
  /** What useExperienceCoach returns. */
  coach: ExperienceCoachState;
  /** The id for the alert, so the text box can point at it. */
  alertId: string;
};

/**
 * The coach reads the background text and suggests skills to add. It lives
 * under the text box. When the AI model fails, Go answers with the skill
 * names it finds in the text: they show in the same place, say that they
 * are not from AI, and offer a retry when one can help.
 */
export function ExperienceCoach({ coach, alertId }: ExperienceCoachProps) {
  const { t } = useTranslation();
  const hintId = useId();

  if (coach.isReading) return <CoachWaiting text={t("experience.reading")} />;
  if (coach.error) return <CoachCallFailed error={coach.error} onRetry={coach.ask} />;
  if (coach.answer) return <FoundCard coach={coach} answer={coach.answer} />;

  return (
    <div className="mt-0.5 flex flex-col items-start gap-2">
      {coach.addedCount > 0 && <AddedStatus count={coach.addedCount} />}
      <Button
        ref={coach.askRef}
        variant="coach"
        className="h-[46px]"
        onClick={coach.ask}
        aria-describedby={hintId}
      >
        <Sparkles className="size-5 text-fabric-violet-l2" />
        {t("experience.ask")}
      </Button>
      {coach.alert && (
        <p id={alertId} role="alert" className="m-0 text-sm font-semibold text-salmon">
          {coach.alert === "short"
            ? t("experience.errors.short")
            : t("validation.experienceTooLong")}
        </p>
      )}
      <p id={hintId} className="m-0 text-[13px] leading-[18px] text-mist">
        {t("experience.hint")}
      </p>
    </div>
  );
}

type FoundCardProps = {
  coach: ExperienceCoachState;
  answer: NonNullable<ExperienceCoachState["answer"]>;
};

/** The answer of the coach: the finds to pick from, or a line that says there are none. */
function FoundCard({ coach, answer }: FoundCardProps) {
  const { t } = useTranslation();
  const foundId = useId();
  const { finds, pickedIds } = coach;
  const fromAi = answer.source === "ai";
  const allPicked = pickedIds.length === finds.length;
  // The text named skills, and every one of them is in the list by now.
  const allKnown = answer.skills.length > 0 || answer.alreadyInList > 0;

  return (
    <div
      aria-live="polite"
      className={cn(
        "flex animate-fade flex-col gap-2 rounded-xl bg-cream px-4 py-3 text-ink",
        !fromAi && "border-[3px] border-dashed border-rust",
      )}
    >
      {coach.isStale && (
        <div className="flex flex-wrap items-center justify-between gap-x-3 rounded-[9px] border-2 border-dashed border-ink/35 py-1 ps-3 pe-1 text-sm leading-5 font-semibold">
          <span>{t("experience.stale")}</span>
          <Button
            variant="link"
            className="h-11 px-1.5 text-sm font-semibold text-ink"
            onClick={coach.ask}
          >
            {t("experience.again")}
          </Button>
        </div>
      )}
      {coach.addedCount > 0 && finds.length > 0 && <AddedStatus count={coach.addedCount} inCard />}
      {answer.problem && <CoachProblemNote problem={answer.problem} />}
      <CoachBadge
        fromAi={fromAi}
        aiLabel={t("experience.fromAi")}
        rulesLabel={t("experience.fromRules")}
      />

      {finds.length > 0 ? (
        <>
          <div className="flex flex-wrap items-center justify-between gap-x-3">
            <p id={foundId} className="m-0 text-[15px] leading-[22px] font-bold">
              {t(coach.addedCount > 0 ? "experience.foundMore" : "experience.found", {
                count: finds.length,
              })}
            </p>
            <Button
              variant="link"
              className="-my-3 h-11 px-1.5 text-sm font-semibold text-ink"
              onClick={allPicked ? coach.clearPicks : coach.pickAll}
            >
              {allPicked ? t("experience.clear") : t("experience.pickAll")}
            </Button>
          </div>
          <p className="m-0 text-[13px] leading-[18px] text-slate">
            {fromAi ? t("experience.guess") : t("experience.rulesNote")}
          </p>
          <ul aria-labelledby={foundId} className="m-0 flex list-none flex-col gap-1.5 p-0">
            {finds.map((find) => (
              <FoundRow
                key={find.skill.id}
                find={find}
                picked={pickedIds.includes(find.skill.id)}
                onToggle={() => coach.toggle(find.skill.id)}
              />
            ))}
          </ul>
        </>
      ) : (
        <>
          <p className="m-0 text-[15px] leading-[22px] font-bold">
            {allKnown ? t("experience.allKnown") : t("experience.nothing")}
          </p>
          {!allKnown && (
            <p className="m-0 text-[13px] leading-[18px] text-slate">
              {t("experience.nothingHint")}
            </p>
          )}
        </>
      )}

      <div className="mt-0.5 flex flex-wrap items-center gap-x-2.5 gap-y-1.5">
        {answer.problem?.canRetry && (
          <Button variant="ink-outline" onClick={coach.ask}>
            {t("coach.retry")}
          </Button>
        )}
        {finds.length > 0 && (
          // Not disabled: a disabled button cannot say why. It says what to do first.
          <Button
            variant="ink"
            className="aria-disabled:opacity-50"
            aria-disabled={pickedIds.length === 0 || undefined}
            onClick={coach.add}
          >
            {pickedIds.length > 0
              ? t("experience.add", { count: pickedIds.length })
              : t("experience.addNone")}
          </Button>
        )}
        <Button
          variant="link"
          className="h-11 px-1.5 text-sm font-semibold text-ink"
          onClick={coach.dismiss}
        >
          {finds.length > 0 ? t("experience.notNow") : t("common.close")}
        </Button>
      </div>
    </div>
  );
}

type FoundRowProps = { find: FoundSkill; picked: boolean; onToggle: () => void };

/** One find: a tick box, the skill, and from the AI its guess and the learner's own words. */
function FoundRow({ find, picked, onToggle }: FoundRowProps) {
  const { t } = useTranslation();
  const nameId = useId();
  const guessId = useId();
  const quoteId = useId();

  return (
    <li>
      <label className="flex min-h-11 cursor-pointer items-start gap-3 rounded-[11px] border-2 border-ink/15 bg-ink/5 px-3 py-2 has-checked:border-violet/60 has-checked:bg-violet/10">
        <input
          type="checkbox"
          checked={picked}
          onChange={onToggle}
          aria-labelledby={nameId}
          aria-describedby={cn(find.level !== null && guessId, find.quote && quoteId) || undefined}
          className="mt-px size-[21px] shrink-0 accent-violet"
        />
        <span className="flex min-w-0 flex-col gap-0.5">
          <span className="flex flex-wrap items-center gap-x-2 gap-y-0.5">
            <span id={nameId} className="text-base leading-6 font-bold">
              {find.skill.name}
            </span>
            {find.level !== null && (
              <span
                id={guessId}
                className="rounded-md bg-ink/10 px-2 py-px text-[13px] leading-[18px] font-bold whitespace-nowrap"
              >
                {find.years
                  ? t("path.done.skillLine", {
                      level: t(`profile.levels.${find.level}`),
                      years: t("profile.years", { count: find.years }),
                    })
                  : t(`profile.levels.${find.level}`)}
              </span>
            )}
          </span>
          {find.quote && (
            <span id={quoteId} className="text-[13px] leading-[18px] break-words text-slate">
              {t("experience.quote", { text: find.quote })}
            </span>
          )}
        </span>
      </label>
    </li>
  );
}

/** Says how many skills went into the list. Under the box it also says what to do next. */
function AddedStatus({ count, inCard }: { count: number; inCard?: boolean }) {
  const { t } = useTranslation();
  return (
    <p
      role="status"
      className={cn(
        "m-0 flex items-start gap-2",
        inCard
          ? "text-[15px] leading-[22px] font-bold"
          : "mt-0.5 text-sm leading-5 font-semibold text-mint",
      )}
    >
      <span className="flex size-5 shrink-0 items-center justify-center rounded-full bg-mint text-forest">
        <Check className="size-3" strokeWidth={4} />
      </span>
      <span>
        {t("experience.added", { count })}
        {!inCard && <span className="font-normal text-mist"> {t("experience.addedHint")}</span>}
      </span>
    </p>
  );
}
