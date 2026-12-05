import { useTranslation } from "react-i18next";

import { ThreadSpinner } from "@/components/ThreadSpinner";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import { getErrorMessage } from "@/utils/getErrorMessage";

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

/** Shown in the place of the answer while the coach works on it. */
export function CoachWaiting({ text }: { text: string }) {
  return (
    <div aria-live="polite" className="flex min-h-[46px] items-center gap-3 px-1">
      <ThreadSpinner />
      <span className="font-semibold">{text}</span>
    </div>
  );
}

/**
 * The call to the Go API failed, so there is no answer at all, not even a
 * basic one. It shows in the place of the answer, with a retry.
 */
export function CoachCallFailed({ error, onRetry }: { error: unknown; onRetry: () => void }) {
  const { t } = useTranslation();
  return (
    <div
      role="alert"
      className="flex animate-fade flex-col gap-2 rounded-xl border-[3px] border-dashed border-rust bg-cream px-3.5 py-3 text-ink"
    >
      <span className="text-[15px] font-bold text-brick">
        {getErrorMessage(error, t("common.unknownError"))}
      </span>
      <Button variant="ink" className="h-10 self-start" onClick={onRetry}>
        {t("common.tryAgain")}
      </Button>
    </div>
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
