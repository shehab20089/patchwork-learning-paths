import { RefreshCw } from "lucide-react";
import { useTranslation } from "react-i18next";

import { CoachProblemNote } from "@/components/CoachSource";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import { getErrorMessage } from "@/utils/getErrorMessage";

import type { Resource } from "../api/types";
import { useFindOtherResources } from "../hooks/useFindOtherResources";

/**
 * Lets the learner ask for other links than the ones the AI coach found. The
 * links on screen stay until other pages are found: a search that fails, or
 * finds nothing new, says so here and changes nothing.
 */
export function CoachOtherLinks({ skillId, onScreen }: { skillId: number; onScreen: Resource[] }) {
  const { t } = useTranslation();
  const { findOther, isFindingOther, outcome, problem, error } = useFindOtherResources(skillId);

  return (
    <div className="flex flex-col items-start gap-2 border-t-2 border-dashed border-ink/20 pt-3">
      <Button
        variant="ink-outline"
        className="h-10"
        disabled={isFindingOther}
        onClick={() => findOther(onScreen)}
      >
        <RefreshCw
          aria-hidden="true"
          className={cn("size-4", isFindingOther && "animate-spin")}
          strokeWidth={2.5}
        />
        {t("coach.resources.findOther")}
      </Button>

      {isFindingOther && (
        <span className="text-[15px] leading-snug font-semibold text-slate">
          {t("coach.resources.findingOther")}
        </span>
      )}

      {/* The call to the Go API failed: there is no answer at all. */}
      {error && (
        <span role="alert" className="text-[15px] leading-snug font-bold text-brick">
          {getErrorMessage(error, t("common.unknownError"))} {t("coach.resources.kept")}
        </span>
      )}

      {outcome === "notFromAi" && (
        <span className="text-[15px] leading-snug font-bold text-brick">
          {problem && <CoachProblemNote problem={problem} />} {t("coach.resources.kept")}
        </span>
      )}

      {outcome === "nothingNew" && (
        <span className="text-[15px] leading-snug font-semibold text-slate">
          {t("coach.resources.nothingNew")} {t("coach.resources.kept")}
        </span>
      )}
    </div>
  );
}
