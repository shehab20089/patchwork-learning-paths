import { useEffect } from "react";
import { useLocation } from "react-router";

import { ErrorState } from "@/components/ErrorState";
import { PageLoader } from "@/components/PageLoader";
import { useProfile } from "@/features/profile";
import { AddSkillDialog } from "@/features/skills";
import type { PathLocationState } from "@/constants/routerConstants";

import { BroughtFabric } from "../components/BroughtFabric";
import { CoachNote } from "../components/CoachNote";
import { FinishedHeader } from "../components/FinishedHeader";
import { FinishedPath } from "../components/FinishedPath";
import { ModuleDialog } from "../components/ModuleDialog";
import { NextUp } from "../components/NextUp";
import { PathHeader } from "../components/PathHeader";
import { ProofCard } from "../components/ProofCard";
import { Quilt } from "../components/Quilt";
import { WhatNext } from "../components/WhatNext";
import { useAddModule } from "../hooks/useAddModule";
import { usePath } from "../hooks/usePath";
import { usePathStore } from "../stores/usePathStore";

/**
 * My path: the modules, what comes next, the coach, and the open module.
 * Once Go says the path is done, the page shows the finished path instead:
 * what the learner started with, what they learned, and what they can do now.
 */
export default function PathPage() {
  const {
    modules,
    progress,
    hoursTotal,
    hoursLeft,
    next,
    proof,
    isDone,
    isLoading,
    error,
    refetch,
  } = usePath();
  const { profile } = useProfile();
  const { addModule } = useAddModule();
  const isAddingSkill = usePathStore((s) => s.isAddingSkill);
  const closeAddSkill = usePathStore((s) => s.closeAddSkill);
  // The entrance of a finished path waits until the dialog with the moment is closed.
  const playEntrance = usePathStore((s) => s.justFinished && s.openModuleId === null);
  const endEntrance = usePathStore((s) => s.endEntrance);
  const location = useLocation();
  const newModuleIds = (location.state as PathLocationState | null)?.newModuleIds ?? [];

  // The finished path opens at its top, where the goal and the big tick are.
  useEffect(() => {
    if (playEntrance) window.scrollTo({ top: 0 });
  }, [playEntrance]);

  if (isLoading) return <PageLoader />;
  if (error) {
    return (
      <main className="mx-auto max-w-[1264px] p-6">
        <ErrorState error={error} onRetry={() => void refetch()} />
      </main>
    );
  }

  const knownSkills = profile?.skills ?? [];

  return (
    <main className="mx-auto flex max-w-[1264px] flex-col gap-3.5 px-6 pt-3.5 pb-8">
      {isDone ? (
        <FinishedHeader
          goal={profile?.goal}
          progress={progress}
          hoursTotal={hoursTotal}
          entrance={playEntrance}
        />
      ) : (
        <PathHeader
          goalTitle={profile?.goal?.title}
          progress={progress}
          hoursTotal={hoursTotal}
          hoursLeft={hoursLeft}
          modules={modules}
        />
      )}

      <div className="flex flex-wrap items-start gap-6">
        {isDone ? (
          <div className="flex min-w-0 flex-[1_1_640px] flex-col gap-6 lg:max-w-[872px]">
            <FinishedPath
              modules={modules}
              profileSkills={knownSkills}
              entrance={playEntrance}
              onEntranceEnd={endEntrance}
            />
            <ProofCard proof={proof} />
          </div>
        ) : (
          <Quilt modules={modules} newModuleIds={newModuleIds} />
        )}
        {/* The keys keep the note of the coach, and its answer, when the page changes its look. */}
        <aside className="flex flex-[1_1_300px] flex-col gap-[18px] lg:max-w-[340px]">
          {!isDone && <NextUp key="next" steps={next} />}
          <CoachNote key="coach" />
          {isDone ? (
            <WhatNext key="what-next" />
          ) : (
            <BroughtFabric key="brought" skills={knownSkills} />
          )}
        </aside>
      </div>

      <ModuleDialog knownSkillNames={knownSkills.map((known) => known.skill.name)} />
      <AddSkillDialog
        open={isAddingSkill}
        onClose={closeAddSkill}
        onPick={(skill) =>
          addModule({ skillId: skill.id, source: "added" }, { onSuccess: closeAddSkill })
        }
        excludeIds={modules.map((module) => module.skill.id)}
      />
    </main>
  );
}
