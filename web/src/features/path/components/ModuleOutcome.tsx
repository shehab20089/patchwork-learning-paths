import { useTranslation } from "react-i18next";

import { QuiltBlock } from "@/components/QuiltBlock";
import { Button } from "@/components/ui/button";
import type { PathModule } from "@/types/api";

import type { Outcome } from "../api/types";
import { useStartModule } from "../hooks/useStartModule";
import { usePathStore } from "../stores/usePathStore";

/**
 * Shown right after a module is marked done: what it opened up, what could
 * come next and what is still in progress. All of it is Go's answer.
 */
export function ModuleOutcome({ outcome }: { outcome: Outcome }) {
  const { t } = useTranslation();
  const openModule = usePathStore((s) => s.openModule);
  const closeModule = usePathStore((s) => s.closeModule);
  const { startModule, isPending } = useStartModule();

  const { progress, unlocked, next, pathDone } = outcome;
  const inProgress = next
    .filter((step) => step.because === "in_progress")
    .map((step) => step.module);
  // What opened up comes first. Without it: what Go lists as ready.
  const hasUnlocked = unlocked.length > 0;
  const toStart = hasUnlocked
    ? unlocked
    : next.filter((step) => step.because !== "in_progress").map((step) => step.module);

  const start = (module: PathModule) =>
    startModule(module.skill.id, { onSuccess: () => openModule(module.skill.id) });

  return (
    <div className="flex animate-fade flex-col gap-5">
      <p className="m-0 text-[17px] leading-relaxed">
        {pathDone
          ? t("module.outcome.pathDone", { total: progress.modulesTotal })
          : t("module.outcome.cheer", { done: progress.modulesDone, total: progress.modulesTotal })}
      </p>

      {toStart.length > 0 && (
        <div className="flex flex-col gap-2.5">
          <h3 className="m-0 font-display text-[21px] font-extrabold text-gold">
            {hasUnlocked ? t("module.outcome.opensUp") : t("module.outcome.couldTakeNext")}
          </h3>
          <ul className="m-0 grid list-none gap-3 p-0 sm:grid-cols-2">
            {toStart.map((module) => (
              <li
                key={module.skill.id}
                className="flex min-h-24 items-center gap-3.5 rounded-[14px] border-2 border-cream/20 bg-cream/8 p-3"
              >
                <QuiltBlock
                  name={module.skill.name}
                  size={64}
                  rounds={module.checksTotal}
                  mode="ready"
                  showGlyph={false}
                />
                <span className="flex min-w-0 flex-1 flex-col gap-1.5">
                  <span className="text-[17px] leading-tight font-bold">{module.skill.name}</span>
                  <span className="text-[13px] leading-snug text-mist">
                    {t("common.stage", { number: module.stage.number, name: module.stage.name })}
                  </span>
                  <Button
                    size="sm"
                    className="self-start"
                    disabled={isPending}
                    onClick={() => start(module)}
                  >
                    {t("path.start")}
                  </Button>
                </span>
              </li>
            ))}
          </ul>
        </div>
      )}

      {inProgress.length > 0 && (
        <div className="flex flex-col gap-2">
          <h3 className="m-0 text-[15px] font-bold text-mist">{t("module.outcome.stillSewing")}</h3>
          {inProgress.map((module) => (
            <button
              key={module.skill.id}
              type="button"
              onClick={() => openModule(module.skill.id)}
              className="flex min-h-[46px] items-center justify-between gap-3 rounded-[11px] border-2 border-dashed border-gold px-4 py-1.5 text-start hover:bg-gold/10"
            >
              <span className="font-bold">{module.skill.name}</span>
              <span className="text-sm text-mist">
                {t("path.status.doing", { done: module.checksDone, total: module.checksTotal })}
              </span>
            </button>
          ))}
        </div>
      )}

      <Button variant="outline" size="lg" className="self-start border-cream" onClick={closeModule}>
        {t("module.outcome.back")}
      </Button>
    </div>
  );
}
