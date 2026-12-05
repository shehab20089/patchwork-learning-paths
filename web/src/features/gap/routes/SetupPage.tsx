import { Plus } from "lucide-react";
import { useTranslation } from "react-i18next";
import { useNavigate } from "react-router";
import { useShallow } from "zustand/react/shallow";

import { ErrorState } from "@/components/ErrorState";
import { PageLoader } from "@/components/PageLoader";
import { Button } from "@/components/ui/button";
import { usePiecePath } from "@/features/path";
import { ProfileEditor, useProfile, useProfileForm, type Profile } from "@/features/profile";
import { AddSkillDialog } from "@/features/skills";
import { ROUTER_CONSTANTS } from "@/constants/routerConstants";

import { CutList } from "../components/CutList";
import { ListHours } from "../components/ListHours";
import { PatternPreview } from "../components/PatternPreview";
import { useSavedGap } from "../hooks/useSavedGap";
import { useSetupStore } from "../stores/useSetupStore";
import { toCutList } from "../utils/cutList";

/**
 * Setup, in two steps. Step 1: the skill profile, with the gap shown live.
 * Step 2: the gap as a list the learner can edit before the path is pieced.
 */
export default function SetupPage() {
  const step = useSetupStore((s) => s.step);
  const { profile, isLoading, error, refetch } = useProfile();

  return (
    <main className="mx-auto flex max-w-[1264px] flex-col gap-3.5 px-6 pt-4 pb-8">
      {isLoading && <PageLoader />}
      {error && <ErrorState error={error} onRetry={() => void refetch()} />}
      {profile && (step === 1 ? <BringStep profile={profile} /> : <CutStep />)}
    </main>
  );
}

function StepHeader({ step, title, sub }: { step: number; title: string; sub: string }) {
  const { t } = useTranslation();

  return (
    <div className="flex flex-col gap-1.5">
      <span className="text-sm font-semibold text-gold">{t("gap.step", { step, total: 2 })}</span>
      <h1 className="m-0 font-display text-[32px] leading-[1.15] font-extrabold">{title}</h1>
      <p className="m-0 text-mist">{sub}</p>
    </div>
  );
}

function BringStep({ profile }: { profile: Profile }) {
  const { t } = useTranslation();
  const goToStep = useSetupStore((s) => s.goToStep);
  const editor = useProfileForm({ profile, onSuccess: () => goToStep(2) });

  return (
    <form onSubmit={editor.onSubmit} noValidate className="flex flex-col gap-3.5">
      <StepHeader step={1} title={t("gap.bring.title")} sub={t("gap.bring.sub")} />
      <ProfileEditor
        editor={editor}
        layout="columns"
        goalFooter={
          <Button type="submit" size="xl" className="mt-2" disabled={editor.isPending}>
            {editor.isPending ? t("common.saving") : t("gap.bring.findGaps")}
          </Button>
        }
      />
      <PatternPreview draft={editor.draft} />
    </form>
  );
}

function CutStep() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { removedIds, added, isAddingSkill } = useSetupStore(
    useShallow((s) => ({
      removedIds: s.removedIds,
      added: s.added,
      isAddingSkill: s.isAddingSkill,
    })),
  );
  // Go is told what was left out, and answers with the hours of the list.
  const { gap, isLoading, error, refetch } = useSavedGap(removedIds);
  const { piecePath, isPending } = usePiecePath();
  const goToStep = useSetupStore((s) => s.goToStep);
  const removeSkill = useSetupStore((s) => s.removeSkill);
  const addSkill = useSetupStore((s) => s.addSkill);
  const restoreSkill = useSetupStore((s) => s.restoreSkill);
  const restoreRemoved = useSetupStore((s) => s.restoreRemoved);
  const openAddSkill = useSetupStore((s) => s.openAddSkill);
  const closeAddSkill = useSetupStore((s) => s.closeAddSkill);
  const reset = useSetupStore((s) => s.reset);

  const cutList = toCutList(gap, removedIds, added);
  const count = cutList.skillIds.length;

  const piece = () =>
    piecePath(cutList.skillIds, {
      onSuccess: () => {
        reset();
        void navigate(ROUTER_CONSTANTS.PATH.HOME);
      },
    });

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-col gap-2">
        <StepHeader step={2} title={t("gap.cut.title", { count })} sub={t("gap.cut.sub")} />
        {gap && <ListHours hours={gap.listHours} addedCount={cutList.added.length} />}
        {gap && gap.have.length > 0 && (
          <span className="self-start rounded-lg border-2 border-mint/40 bg-mint/15 px-3 py-1.5 text-sm font-semibold text-mint">
            {t("gap.covered", { skills: gap.have.map((skill) => skill.name).join(", ") })}
          </span>
        )}
      </div>

      {isLoading && <PageLoader />}
      {error && <ErrorState error={error} onRetry={() => void refetch()} />}
      {gap && <CutList cutList={cutList} onRemove={removeSkill} onRestore={restoreSkill} />}

      <div className="flex flex-wrap items-center gap-3">
        <Button variant="link" size="lg" className="px-4" onClick={() => goToStep(1)}>
          {t("common.back")}
        </Button>
        <Button variant="dashed" size="lg" onClick={openAddSkill}>
          <Plus className="size-4" strokeWidth={3} />
          {t("gap.cut.add")}
        </Button>
        {/* One removed skill has its own "Bring back" in the list. */}
        {cutList.removedCount > 1 && (
          <Button variant="link" className="text-mist" onClick={restoreRemoved}>
            {t("gap.cut.restore", { count: cutList.removedCount })}
          </Button>
        )}
        {/* Not before the gap is here: the list would hold only what was added by hand. */}
        <Button
          size="xl"
          className="ms-auto"
          disabled={!gap || count === 0 || isPending}
          onClick={piece}
        >
          {isPending ? t("common.saving") : t("gap.cut.piece")}
        </Button>
      </div>

      <AddSkillDialog
        open={isAddingSkill}
        onClose={closeAddSkill}
        onPick={addSkill}
        excludeIds={cutList.skillIds}
      />
    </div>
  );
}
