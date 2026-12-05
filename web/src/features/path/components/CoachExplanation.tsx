import { Sparkles } from "lucide-react";
import { useTranslation } from "react-i18next";

import { ThreadSpinner } from "@/components/ThreadSpinner";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import { getErrorMessage } from "@/utils/getErrorMessage";

import { useExplainModule } from "../hooks/useExplainModule";
import { CoachBadge, CoachProblemNote } from "./CoachSource";

type CoachExplanationProps = {
  skillId: number;
  /** Names of the skills the learner has. The coach builds on them. */
  knownSkillNames: string[];
};

/**
 * The coach explains a module with what the learner already knows. When the
 * AI model fails, Go answers by rules: the basic answer then shows in the
 * same place, says that it is not from AI, and offers a retry.
 */
export function CoachExplanation({ skillId, knownSkillNames }: CoachExplanationProps) {
  const { t } = useTranslation();
  const { explanation, explain, isExplaining, error } = useExplainModule(skillId);

  // "Uses your React.js, TypeScript, CSS and 2 more"
  const shown = knownSkillNames.slice(0, 3).join(", ");
  const more = knownSkillNames.length - 3;
  const usesText =
    knownSkillNames.length === 0
      ? t("coach.explain.usesNothing")
      : more > 0
        ? t("coach.explain.usesMore", { skills: shown, count: more })
        : t("coach.explain.uses", { skills: shown });

  if (isExplaining) {
    return (
      <div aria-live="polite" className="flex min-h-[46px] items-center gap-3 px-1">
        <ThreadSpinner />
        <span className="font-semibold">{t("coach.explain.asking")}</span>
      </div>
    );
  }

  if (error) {
    return (
      <div
        role="alert"
        className="flex animate-fade flex-col gap-2 rounded-xl border-[3px] border-dashed border-rust bg-cream px-3.5 py-3 text-ink"
      >
        <span className="text-[15px] font-bold text-brick">
          {getErrorMessage(error, t("common.unknownError"))}
        </span>
        <Button variant="ink" className="h-10 self-start" onClick={explain}>
          {t("common.tryAgain")}
        </Button>
      </div>
    );
  }

  if (!explanation) {
    return (
      <div className="flex flex-wrap items-center gap-3.5">
        <Button variant="coach" className="h-[46px]" onClick={explain}>
          <Sparkles className="size-5 text-fabric-violet-l2" />
          {t("coach.explain.ask")}
        </Button>
        <span className="text-sm text-mist">{usesText}</span>
      </div>
    );
  }

  const fromAi = explanation.source === "ai";
  return (
    <div
      aria-live="polite"
      className={cn(
        "flex animate-fade flex-col gap-2 rounded-xl bg-cream px-4 py-3 text-ink",
        !fromAi && "border-[3px] border-dashed border-rust",
      )}
    >
      {explanation.problem && <CoachProblemNote problem={explanation.problem} />}
      <CoachBadge
        fromAi={fromAi}
        aiLabel={t("coach.explain.fromAi")}
        rulesLabel={t("coach.explain.fromRules")}
      />
      <p className="m-0 text-[15px] leading-normal">{explanation.summary}</p>

      {explanation.bridges.length > 0 && (
        <ul className="m-0 flex list-none flex-col gap-1 p-0">
          {explanation.bridges.map((bridge) => (
            <li key={bridge.from.id} className="text-[15px] leading-normal">
              <b>{t("coach.explain.bridge", { skill: bridge.from.name })}</b> {bridge.note}
            </li>
          ))}
        </ul>
      )}

      {explanation.firstStep && (
        <p className="m-0 text-[15px] leading-normal">
          <b>{t("coach.explain.firstStep")}</b> {explanation.firstStep}
        </p>
      )}

      {explanation.problem && explanation.problem.code !== "off" && (
        <Button variant="ink" className="h-10 self-start" onClick={explain}>
          {t("coach.retry")}
        </Button>
      )}
    </div>
  );
}
