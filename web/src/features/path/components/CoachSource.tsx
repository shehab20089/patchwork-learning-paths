import { useTranslation } from "react-i18next";

import { cn } from "@/lib/utils";

import type { CoachProblem } from "../api/types";

/** The label that says who answered: the AI model, or the rules in Go. */
export function CoachBadge({
  fromAi,
  aiLabel,
  rulesLabel,
}: {
  fromAi: boolean;
  aiLabel: string;
  rulesLabel: string;
}) {
  return (
    <span
      className={cn(
        "self-start rounded-md px-[9px] py-1 text-[13px] leading-tight font-bold text-white",
        fromAi ? "bg-violet" : "bg-rust",
      )}
    >
      {fromAi ? aiLabel : rulesLabel}
    </span>
  );
}

/** Says in one sentence why the answer does not come from the AI model. */
export function CoachProblemNote({
  problem,
  className,
}: {
  problem: CoachProblem;
  className?: string;
}) {
  const { t } = useTranslation();
  return (
    <span className={cn("text-[15px] leading-snug font-bold text-brick", className)}>
      {/* Go sends a sentence too. It is used for a code this screen does not know yet. */}
      {t(`coach.problems.${problem.code}`, { defaultValue: problem.message })}
    </span>
  );
}
