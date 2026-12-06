import { useTranslation } from "react-i18next";

import { Button } from "@/components/ui/button";

type GoalFitsNoteProps = {
  /** The first numbers are on their way. */
  isLoading: boolean;
  /** Go could not be asked for the numbers. */
  hasFailed: boolean;
  /** The learner has listed at least one skill. */
  hasSkills: boolean;
  /** The learner ticked checks on the path, which these numbers leave out. */
  ticksNote: boolean;
  onRetry: () => void;
};

/** One line above the goals: what the hours on them are counted from. */
export function GoalFitsNote({
  isLoading,
  hasFailed,
  hasSkills,
  ticksNote,
  onRetry,
}: GoalFitsNoteProps) {
  const { t } = useTranslation();

  if (hasFailed) {
    // Nothing is blocked: a goal can still be picked. So it is not shown as an error.
    return (
      <p role="alert" className="m-0 text-sm text-mist">
        {t("profile.compare.noteFailed")}{" "}
        <Button
          variant="link"
          className="-my-3 h-11 px-1 text-sm font-semibold text-cream"
          onClick={onRetry}
        >
          {t("common.tryAgain")}
        </Button>
      </p>
    );
  }
  if (isLoading) {
    return <p className="m-0 text-sm text-mist">{t("profile.compare.noteLoading")}</p>;
  }
  return (
    <p className="m-0 text-sm text-mist">
      {t(hasSkills ? "profile.compare.note" : "profile.compare.noteNoSkills")}
      {ticksNote && ` ${t("profile.compare.noteTicks")}`}
    </p>
  );
}
