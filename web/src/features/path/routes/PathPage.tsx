import { useLocation } from "react-router";

import { ErrorState } from "@/components/ErrorState";
import { PageLoader } from "@/components/PageLoader";
import { useProfile } from "@/features/profile";
import { AddSkillDialog } from "@/features/skills";
import type { PathLocationState } from "@/constants/routerConstants";

import { BroughtFabric } from "../components/BroughtFabric";
import { CoachNote } from "../components/CoachNote";
import { ModuleDialog } from "../components/ModuleDialog";
import { NextUp } from "../components/NextUp";
import { PathHeader } from "../components/PathHeader";
import { Quilt } from "../components/Quilt";
import { useAddModule } from "../hooks/useAddModule";
import { usePath } from "../hooks/usePath";
import { usePathStore } from "../stores/usePathStore";

/** My path: the quilt, what comes next, the coach, and the open module. */
export default function PathPage() {
  const { modules, progress, next, hasPath, isLoading, error, refetch } = usePath();
  const { profile } = useProfile();
  const { addModule } = useAddModule();
  const isAddingSkill = usePathStore((s) => s.isAddingSkill);
  const closeAddSkill = usePathStore((s) => s.closeAddSkill);
  const location = useLocation();
  const newModuleIds = (location.state as PathLocationState | null)?.newModuleIds ?? [];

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
      <PathHeader goalTitle={profile?.goal?.title} progress={progress} modules={modules} />

      <div className="flex flex-wrap items-start gap-6">
        <Quilt modules={modules} newModuleIds={newModuleIds} />
        <aside className="flex flex-[1_1_300px] flex-col gap-[18px] lg:max-w-[340px]">
          <NextUp
            steps={next}
            isPathDone={hasPath && progress.modulesDone === progress.modulesTotal}
          />
          <CoachNote />
          <BroughtFabric skills={knownSkills} />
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
