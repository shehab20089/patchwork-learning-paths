import { useTranslation } from "react-i18next";
import { useNavigate } from "react-router";

import { ErrorState } from "@/components/ErrorState";
import { PageLoader } from "@/components/PageLoader";
import { usePath } from "@/features/path";
import { ROUTER_CONSTANTS, type PathLocationState } from "@/constants/routerConstants";

import type { Profile } from "../api/types";
import { ChangePreview } from "../components/ChangePreview";
import { ProfileEditor } from "../components/ProfileEditor";
import { StartOver } from "../components/StartOver";
import { useProfile } from "../hooks/useProfile";
import { useProfileForm } from "../hooks/useProfileForm";

/**
 * The Profile page: edit the profile and see what it does to the path before
 * applying it. At the bottom is the way to start over.
 */
export default function ProfilePage() {
  const { t } = useTranslation();
  const { profile, isLoading, error, refetch } = useProfile();

  return (
    <main className="mx-auto flex max-w-[1264px] flex-col gap-3.5 px-6 pt-4 pb-6">
      <div className="flex flex-col gap-1.5">
        <h1 className="m-0 font-display text-[32px] leading-[1.15] font-extrabold">
          {t("profile.pageTitle")}
        </h1>
        <p className="m-0 text-mist">{t("profile.pageSub")}</p>
      </div>

      {isLoading && <PageLoader />}
      {error && <ErrorState error={error} onRetry={() => void refetch()} />}
      {profile && <ProfileWorkbench profile={profile} />}
      {profile && <StartOver />}
    </main>
  );
}

function ProfileWorkbench({ profile }: { profile: Profile }) {
  const navigate = useNavigate();
  const { hoursLeft, hoursTotal } = usePath();
  const editor = useProfileForm({
    profile,
    onSuccess: ({ change }) => {
      // The path page marks the modules that are new.
      const state: PathLocationState = {
        newModuleIds: change.added.map((module) => module.skill.id),
      };
      void navigate(ROUTER_CONSTANTS.PATH.HOME, { state });
    },
  });

  return (
    <form
      onSubmit={editor.onSubmit}
      noValidate
      className="grid items-start gap-3.5 lg:grid-cols-[minmax(0,1.15fr)_minmax(0,1fr)]"
    >
      {/* With ticks, My path shows fewer hours for the goal than the goals here do. */}
      <ProfileEditor editor={editor} layout="stack" ticksNote={hoursLeft < hoursTotal} />
      <ChangePreview
        draft={editor.draft}
        isDirty={editor.isDirty}
        isSaving={editor.isPending}
        onKeep={editor.reset}
      />
    </form>
  );
}
