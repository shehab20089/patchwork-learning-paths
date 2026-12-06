import { X } from "lucide-react";
import { useTranslation } from "react-i18next";

import { ErrorState } from "@/components/ErrorState";
import { PageLoader } from "@/components/PageLoader";
import { QuiltBlock } from "@/components/QuiltBlock";
import { SizeBar } from "@/components/SizeBar";
import { Button } from "@/components/ui/button";
import { Dialog, DialogClose, DialogContent, DialogTitle } from "@/components/ui/dialog";
import { cn } from "@/lib/utils";
import { hasOwnEscape } from "@/utils/ownEscape";

import type { ModuleDetail } from "../api/types";
import { useFinishModule } from "../hooks/useFinishModule";
import { useModule } from "../hooks/useModule";
import { usePathStore } from "../stores/usePathStore";
import { BAR_TONE, hoursKindOf } from "../utils/moduleHours";
import { stateOf, type ModuleState } from "../utils/moduleState";
import { ModuleOutcome } from "./ModuleOutcome";
import { ModuleWork } from "./ModuleWork";
import { PathMoment } from "./PathMoment";
import { DoneBadge } from "./QuiltMarks";

const CHIP: Record<ModuleState, string> = {
  done: "bg-mint",
  doing: "bg-gold",
  ready: "bg-cream",
  later: "bg-mist",
};

/** The open module. Any component opens it through the path store. */
export function ModuleDialog({ knownSkillNames }: { knownSkillNames: string[] }) {
  const { t } = useTranslation();
  const openModuleId = usePathStore((s) => s.openModuleId);
  const closeModule = usePathStore((s) => s.closeModule);

  return (
    <Dialog open={openModuleId !== null} onOpenChange={(isOpen) => !isOpen && closeModule()}>
      <DialogContent
        aria-describedby={undefined}
        className="max-w-[1136px] overflow-hidden border-2 border-cream/25 bg-sheet"
        // An open form inside the window closes itself on Escape. The window stays.
        onEscapeKeyDown={(event) => {
          if (hasOwnEscape(event.target)) event.preventDefault();
        }}
      >
        <DialogClose asChild>
          <Button
            variant="outline"
            size="icon"
            className="absolute end-5 top-5 z-10 size-11 border-cream/35"
            aria-label={t("module.close")}
          >
            <X className="size-4" strokeWidth={3} />
          </Button>
        </DialogClose>
        {/* The key gives every module a sheet of its own, with no state left from the one before. */}
        {openModuleId !== null && (
          <ModuleSheet
            key={openModuleId}
            skillId={openModuleId}
            knownSkillNames={knownSkillNames}
          />
        )}
      </DialogContent>
    </Dialog>
  );
}

function ModuleSheet({ skillId, knownSkillNames }: { skillId: number; knownSkillNames: string[] }) {
  const { t } = useTranslation();
  const { module, isLoading, error, refetch } = useModule(skillId);
  const { finishModule, outcome, isPending: isFinishing } = useFinishModule(skillId);

  if (isLoading || !module) {
    return (
      <div className="p-8">
        <DialogTitle className="sr-only">{t("common.loading")}</DialogTitle>
        {error ? <ErrorState error={error} onRetry={() => void refetch()} /> : <PageLoader />}
      </div>
    );
  }

  // That was the last module: the whole path takes the place of the module.
  if (outcome?.pathDone) return <PathMoment outcome={outcome} />;

  const state = stateOf(module);
  const [waitsFor] = module.waitsFor;

  return (
    <div className="flex flex-wrap">
      <div className="cutting-mat flex min-h-[420px] flex-[1_1_400px] flex-col items-center justify-center gap-[34px] px-6 py-9 lg:min-h-[640px]">
        <div
          role="img"
          aria-label={t("module.blockLabel", {
            done: module.checksDone,
            total: module.checksTotal,
          })}
          className="relative"
        >
          <QuiltBlock
            name={module.skill.name}
            size={300}
            rounds={module.checksTotal}
            sewn={module.checksDone}
            mode={state}
            animate
          />
          {state === "done" && (
            <DoneBadge className="-end-5 -top-5 size-[62px] animate-pin ring-[5px] ring-well" />
          )}
        </div>
        <div className="flex flex-col items-center gap-1.5 text-center">
          <span className="font-display text-2xl font-extrabold">
            {t("module.rounds", { done: module.checksDone, total: module.checksTotal })}
          </span>
          <span className="max-w-[310px] text-[15px] leading-snug text-mist">
            {state === "later" && waitsFor
              ? t("module.hints.later", { skill: waitsFor.name })
              : t(`module.hints.${state}`)}
          </span>
        </div>
      </div>

      <div className="flex min-w-0 flex-[1.7_1_520px] flex-col gap-4 px-8 pt-6 pb-[26px]">
        <div className="flex flex-col gap-1.5 pe-14">
          <span className="text-sm font-semibold text-mist">
            {t("common.stage", { number: module.stage.number, name: module.stage.name })}
          </span>
          <DialogTitle className="text-[34px] leading-[1.1]">
            {outcome ? t("module.outcome.title", { skill: module.skill.name }) : module.skill.name}
          </DialogTitle>
          <div className="flex flex-wrap items-center gap-x-3 gap-y-1.5">
            <span
              className={cn("rounded-full px-[11px] py-1 text-sm font-bold text-ink", CHIP[state])}
            >
              {t(`path.states.${state}`)}
            </span>
            <ModuleTime module={module} state={state} />
          </div>
          {module.status !== "done" && module.hoursLeft > 0 && (
            <p className="m-0 text-[13px] text-mist">{t("module.hoursNote")}</p>
          )}
        </div>

        {outcome ? (
          <ModuleOutcome outcome={outcome} />
        ) : (
          <ModuleWork
            module={module}
            knownSkillNames={knownSkillNames}
            isFinishing={isFinishing}
            onFinish={finishModule}
          />
        )}
      </div>
    </div>
  );
}

/**
 * The time of the open module, beside its status: the size bar, and in words
 * what is to go, how big the module is, or what it took.
 */
function ModuleTime({ module, state }: { module: ModuleDetail; state: ModuleState }) {
  const { t } = useTranslation();
  const kind = hoursKindOf(module);
  if (!kind) return null;

  const nothingLeft = state === "done" || kind === "allTicked";

  return (
    <>
      <SizeBar hours={module.hours} hoursLeft={module.hoursLeft} tone={BAR_TONE[state]} />
      <span className="inline-flex flex-wrap items-baseline gap-x-2 text-sm">
        {nothingLeft && (
          <span className="font-semibold text-mint">
            {t("common.hoursOfLearning", { count: module.hours })}
          </span>
        )}
        {!nothingLeft && kind === "toGo" && (
          <>
            <span className="font-semibold text-gold">
              {t("common.hoursToGo", { count: module.hoursLeft })}
            </span>
            {module.hoursLeft < module.hours && (
              <span className="text-mist">{t("path.hoursOfTotal", { total: module.hours })}</span>
            )}
          </>
        )}
        {!nothingLeft && kind === "size" && (
          <span className="font-semibold text-cream">
            {t("common.hours", { count: module.hours })}
          </span>
        )}
      </span>
    </>
  );
}
