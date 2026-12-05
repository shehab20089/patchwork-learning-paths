import { useState } from "react";
import { useTranslation } from "react-i18next";

import { QuiltBlock } from "@/components/QuiltBlock";
import { ThreadSpinner } from "@/components/ThreadSpinner";
import { Button } from "@/components/ui/button";
import { getErrorMessage } from "@/utils/getErrorMessage";

import { useAddModule } from "../hooks/useAddModule";
import { useCoachSuggestion } from "../hooks/useCoachSuggestion";
import { usePathStore } from "../stores/usePathStore";
import { CoachBadge, CoachProblemNote } from "./CoachSource";
import { Pin } from "./QuiltMarks";

/**
 * A note from the coach, pinned next to the quilt: one skill worth adding.
 * When the AI model fails, Go answers by rules. The note then says so in the
 * same place and offers a retry.
 */
export function CoachNote() {
  const { t } = useTranslation();
  const { suggestion, ask, isAsking, error, clear } = useCoachSuggestion();
  const { addModule, isPending: isAdding } = useAddModule();
  const declineIdea = usePathStore((s) => s.declineIdea);
  const [addedName, setAddedName] = useState<string | null>(null);

  const idea = suggestion?.idea ?? null;
  const close = () => {
    setAddedName(null);
    clear();
  };

  return (
    <div
      aria-live="polite"
      className="paper-shadow relative -rotate-[0.7deg] animate-drop rounded-lg bg-cream px-5 pt-6 pb-5 text-ink"
    >
      <Pin className="absolute start-1/2 -top-[15px] -ms-3" />

      {isAsking && (
        <div className="flex items-center gap-3">
          <ThreadSpinner className="border-violet" />
          <span className="text-[15px] font-semibold">{t("coach.note.asking")}</span>
        </div>
      )}

      {!isAsking && addedName && (
        <div className="flex flex-col gap-2">
          <span className="font-display text-[19px] font-extrabold">
            {t("coach.note.addedTitle", { skill: addedName })}
          </span>
          <span className="text-[15px] leading-snug">{t("coach.note.addedHint")}</span>
          <Button variant="link" className="self-start px-0 text-ink" onClick={close}>
            {t("coach.note.close")}
          </Button>
        </div>
      )}

      {!isAsking && !addedName && error && (
        <div role="alert" className="flex flex-col gap-3">
          <span className="text-[15px] leading-snug font-bold text-brick">
            {getErrorMessage(error, t("common.unknownError"))}
          </span>
          <Button variant="ink" className="self-start" onClick={ask}>
            {t("common.tryAgain")}
          </Button>
        </div>
      )}

      {!isAsking && !addedName && !error && !suggestion && (
        <div className="flex flex-col gap-3">
          <span className="font-display text-[19px] leading-tight font-extrabold">
            {t("coach.note.title")}
          </span>
          <span className="text-[15px] leading-normal">{t("coach.note.intro")}</span>
          <Button variant="ink" className="self-start" onClick={ask}>
            {t("coach.note.ask")}
          </Button>
        </div>
      )}

      {!isAsking && !addedName && !error && suggestion && (
        <div className="flex flex-col gap-3">
          <CoachBadge
            fromAi={suggestion.source === "ai"}
            aiLabel={t("coach.note.fromAi")}
            rulesLabel={t("coach.note.fromRules")}
          />
          {suggestion.problem && (
            <span className="flex flex-col gap-1">
              <CoachProblemNote problem={suggestion.problem} className="text-sm" />
              <span className="text-sm leading-snug font-semibold text-brick">
                {t("coach.note.rulesHint")}
              </span>
            </span>
          )}

          {idea ? (
            <>
              <div className="flex items-center gap-3.5">
                <span className="rounded-sm bg-night p-0">
                  <QuiltBlock name={idea.skill.name} size={60} showGlyph={false} />
                </span>
                <span className="flex flex-col">
                  <span className="font-display text-[21px] leading-tight font-extrabold">
                    {idea.skill.name}
                  </span>
                  <span className="text-[13px] font-semibold text-slate">
                    {t("coach.note.near", { stage: idea.stage.name, skill: idea.near.name })}
                  </span>
                </span>
              </div>
              <span className="text-[15px] leading-normal">{idea.reason}</span>
            </>
          ) : (
            <span className="text-[15px] leading-normal">{t("coach.note.nothing")}</span>
          )}

          <div className="flex flex-wrap gap-2">
            {idea && (
              <Button
                variant="ink"
                disabled={isAdding}
                onClick={() =>
                  addModule(
                    { skillId: idea.skill.id, source: "coach" },
                    { onSuccess: () => setAddedName(idea.skill.name) },
                  )
                }
              >
                {t("coach.note.add")}
              </Button>
            )}
            {suggestion.problem && suggestion.problem.code !== "off" && (
              <Button variant="ink-outline" onClick={ask}>
                {t("coach.retry")}
              </Button>
            )}
            <Button
              variant="link"
              className="px-2 font-semibold text-ink"
              onClick={() => {
                if (idea) declineIdea(idea.skill.id);
                clear();
              }}
            >
              {idea ? t("coach.note.notNow") : t("coach.note.close")}
            </Button>
          </div>
        </div>
      )}
    </div>
  );
}
