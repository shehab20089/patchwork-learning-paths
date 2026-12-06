import { ExternalLink, Search } from "lucide-react";
import { useTranslation } from "react-i18next";

import {
  CoachBadge,
  CoachCallFailed,
  CoachProblemNote,
  CoachWaiting,
} from "@/components/CoachSource";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";

import { useFindResources } from "../hooks/useFindResources";
import { CoachOtherLinks } from "./CoachOtherLinks";

/**
 * The coach finds places on the web to learn a module from. With AI these
 * are pages a web search found, picked for this learner. When the AI model
 * fails, Go answers with ready-made searches: they show in the same place,
 * say that they are not from AI, and offer a retry.
 */
export function CoachResources({ skillId }: { skillId: number }) {
  const { t } = useTranslation();
  const { found, find, isFinding, error } = useFindResources(skillId);

  if (isFinding) return <CoachWaiting text={t("coach.resources.finding")} />;
  if (error) return <CoachCallFailed error={error} onRetry={find} />;

  if (!found) {
    return (
      <div className="flex flex-wrap items-center gap-3.5">
        <Button variant="coach" className="h-[46px]" onClick={find}>
          <Search className="size-5 text-fabric-violet-l2" />
          {t("coach.resources.find")}
        </Button>
        <span className="text-sm text-mist">{t("coach.resources.hint")}</span>
      </div>
    );
  }

  const fromAi = found.source === "ai";
  return (
    <div
      aria-live="polite"
      className={cn(
        "flex animate-fade flex-col gap-2.5 rounded-xl bg-cream px-4 py-3 text-ink",
        !fromAi && "border-[3px] border-dashed border-rust",
      )}
    >
      {found.problem && <CoachProblemNote problem={found.problem} />}
      <CoachBadge
        fromAi={fromAi}
        aiLabel={t("coach.resources.fromAi")}
        rulesLabel={t("coach.resources.fromRules")}
      />

      <ul className="m-0 flex list-none flex-col gap-2.5 p-0">
        {found.resources.map((resource) => (
          <li key={resource.url} className="flex flex-col gap-0.5">
            <span className="flex flex-wrap items-baseline gap-x-2.5 gap-y-0.5">
              <a
                href={resource.url}
                target="_blank"
                rel="noopener noreferrer"
                className="text-[15px] leading-snug font-bold text-violet underline underline-offset-2 hover:opacity-80"
              >
                {resource.title}
                {/* Inline, so the icon follows the last word when a long title wraps. */}
                <ExternalLink
                  aria-hidden="true"
                  className="ms-1.5 inline size-3.5 align-[-1px]"
                  strokeWidth={2.5}
                />
                <span className="sr-only">{t("coach.resources.newTab")}</span>
              </a>
              <span className="text-[13px] font-semibold text-slate">
                {t("coach.resources.from", {
                  kind: t(`coach.resources.kinds.${resource.kind}`),
                  site: resource.site,
                })}
              </span>
            </span>
            <span className="text-[15px] leading-normal">{resource.why}</span>
          </li>
        ))}
      </ul>

      {found.problem?.canRetry && (
        <Button variant="ink" className="h-10 self-start" onClick={find}>
          {t("coach.retry")}
        </Button>
      )}

      {/* Only pages the AI coach found can be swapped for other ones. */}
      {fromAi && <CoachOtherLinks skillId={skillId} onScreen={found.resources} />}
    </div>
  );
}
