import type { ReactNode } from "react";
import { FormProvider } from "react-hook-form";
import { useTranslation } from "react-i18next";

import { AddSkillDialog } from "@/features/skills";
import { cn } from "@/lib/utils";
import type { Skill } from "@/types/api";

import type { ProfileEditorState } from "../hooks/useProfileForm";
import { useProfileStore } from "../stores/useProfileStore";
import { NEW_SKILL } from "../validations/profileSchema";
import { GoalSection } from "./GoalSection";
import { SkillsSection } from "./SkillsSection";

type ProfileEditorProps = {
  /** What useProfileForm returns. */
  editor: ProfileEditorState;
  /** Side by side on a wide screen, or one under the other. */
  layout: "columns" | "stack";
  /** Shown under the goal. */
  goalFooter?: ReactNode;
  /** The learner ticked checks on the path. The hours on the goals leave those out. */
  ticksNote?: boolean;
};

/** The two parts of the skill profile, and the dialog to pick a skill for either. */
export function ProfileEditor({ editor, layout, goalFooter, ticksNote }: ProfileEditorProps) {
  const { t } = useTranslation();
  const picker = useProfileStore((s) => s.picker);
  const openPicker = useProfileStore((s) => s.openPicker);
  const closePicker = useProfileStore((s) => s.closePicker);
  const { form, skills, goalSkills } = editor;

  const pickedIds =
    picker === "goal"
      ? goalSkills.fields.map((field) => field.skillId)
      : skills.fields.map((field) => field.skillId);

  const addPicked = (skill: Skill) => {
    if (picker === "goal") {
      goalSkills.append({ skillId: skill.id, name: skill.name });
    } else {
      skills.append({ skillId: skill.id, name: skill.name, ...NEW_SKILL });
    }
    closePicker();
  };

  return (
    <FormProvider {...form}>
      <div
        className={cn(
          "grid items-start gap-3.5",
          layout === "columns" && "lg:grid-cols-[minmax(0,1.15fr)_minmax(0,1fr)]",
        )}
      >
        <SkillsSection
          fields={skills.fields}
          onAdd={() => openPicker("known")}
          onAddMany={(rows) => skills.append(rows, { shouldFocus: false })}
          onRemove={skills.remove}
        />
        <GoalSection
          goalSkills={goalSkills.fields}
          onAddGoalSkill={() => openPicker("goal")}
          onRemoveGoalSkill={goalSkills.remove}
          footer={goalFooter}
          ticksNote={ticksNote}
        />
      </div>

      <AddSkillDialog
        open={picker !== null}
        onClose={closePicker}
        onPick={addPicked}
        excludeIds={pickedIds}
        title={picker === "goal" ? t("profile.pickGoalSkill") : t("profile.pickKnownSkill")}
      />
    </FormProvider>
  );
}
