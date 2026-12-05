import { useTranslation } from "react-i18next";

import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";

import type { ModuleDetail } from "../api/types";
import { useRemoveModule } from "../hooks/useRemoveModule";
import { useSetCheck } from "../hooks/useSetCheck";
import { useStartModule } from "../hooks/useStartModule";
import { usePathStore } from "../stores/usePathStore";
import { CoachExplanation } from "./CoachExplanation";
import { CoachResources } from "./CoachResources";

type ModuleWorkProps = {
  module: ModuleDetail;
  knownSkillNames: string[];
  isFinishing: boolean;
  onFinish: () => void;
};

/** The working side of an open module: what to learn, the coach, the checks and the actions. */
export function ModuleWork({ module, knownSkillNames, isFinishing, onFinish }: ModuleWorkProps) {
  const { t } = useTranslation();
  const skillId = module.skill.id;
  const closeModule = usePathStore((s) => s.closeModule);
  const { startModule, isPending: isStarting } = useStartModule();
  const { setCheck, isPending: isTicking } = useSetCheck(skillId);
  const { removeModule, isPending: isRemoving } = useRemoveModule();

  const checksLeft = module.checksTotal - module.checksDone;
  const isDone = module.status === "done";

  return (
    <>
      <div className="flex flex-col gap-2">
        <h3 className="m-0 text-[15px] font-bold text-gold">{t("module.learn")}</h3>
        <ul className="m-0 flex list-none flex-wrap gap-2 p-0">
          {module.learn.map((topic) => (
            <li
              key={topic}
              className="rounded-[9px] border-2 border-dashed border-cream/30 px-3 py-[7px] text-[15px]"
            >
              {topic}
            </li>
          ))}
        </ul>
        {module.general && <p className="m-0 text-sm text-mist">{t("module.general")}</p>}
      </div>

      <CoachExplanation skillId={skillId} knownSkillNames={knownSkillNames} />
      <CoachResources skillId={skillId} />

      <div className="flex flex-col gap-[7px]">
        <h3 className="m-0 text-[15px] font-bold text-gold">{t("module.doneWhen")}</h3>
        {module.checks.map((check) => (
          <label
            key={check.number}
            className={cn(
              "flex min-h-11 cursor-pointer items-center gap-[13px] rounded-[11px] border-2 px-3.5 py-1.5",
              check.ticked ? "border-mint/60 bg-mint/15" : "border-cream/20 bg-cream/7",
            )}
          >
            <input
              type="checkbox"
              checked={check.ticked}
              disabled={isTicking || isFinishing}
              onChange={(event) => setCheck(check.number, event.target.checked)}
              className="size-[21px] shrink-0 accent-mint"
            />
            <span className="text-base">{check.text}</span>
          </label>
        ))}
      </div>

      <div className="flex flex-wrap items-center gap-3">
        {module.status === "not_started" && (
          <>
            <Button size="lg" disabled={isStarting} onClick={() => startModule(skillId)}>
              {t("module.start")}
            </Button>
            <span className="text-sm text-mist">{t("module.startHint")}</span>
          </>
        )}
        {module.status === "in_progress" && (
          <>
            <Button
              size="lg"
              variant={checksLeft === 0 ? "mint" : "outline"}
              className="px-7"
              disabled={checksLeft > 0 || isFinishing}
              onClick={onFinish}
            >
              {t("module.markDone")}
            </Button>
            <span className="text-sm text-mist">
              {checksLeft > 0
                ? t("module.checksLeft", { count: checksLeft })
                : t("module.allTicked")}
            </span>
          </>
        )}
        {isDone && <span className="text-sm text-mist">{t("module.reopenHint")}</span>}

        {!isDone && (
          <Button
            variant="link"
            className="ms-auto px-1.5 text-sm font-semibold text-mist"
            disabled={isRemoving}
            onClick={() => removeModule(skillId, { onSuccess: closeModule })}
          >
            {t("module.remove")}
          </Button>
        )}
      </div>
    </>
  );
}
