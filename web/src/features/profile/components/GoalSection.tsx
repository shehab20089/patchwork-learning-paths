import type { ReactNode } from "react";
import { Plus, X } from "lucide-react";
import { useFormContext, useWatch, type FieldArrayWithId } from "react-hook-form";
import { useTranslation } from "react-i18next";

import { QuiltBlock } from "@/components/QuiltBlock";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { cn } from "@/lib/utils";

import type { GoalKind } from "../api/types";
import { useGoalTemplates } from "../hooks/useGoalTemplates";
import { GOAL_KINDS, MAX_TITLE_LENGTH, type ProfileFormValues } from "../validations/profileSchema";

type GoalSectionProps = {
  goalSkills: FieldArrayWithId<ProfileFormValues, "goal.skills">[];
  onAddGoalSkill: () => void;
  onRemoveGoalSkill: (index: number) => void;
  /** Shown under the goal, for example the button that goes on. */
  footer?: ReactNode;
};

/** The goal: a ready-made one from the catalog, or one in the learner's own words. */
export function GoalSection({
  goalSkills,
  onAddGoalSkill,
  onRemoveGoalSkill,
  footer,
}: GoalSectionProps) {
  const { t } = useTranslation();
  const { control, register, setValue, formState } = useFormContext<ProfileFormValues>();
  const goal = useWatch({ control, name: "goal" });
  const { templates, isLoading, error } = useGoalTemplates();
  const errors = formState.errors.goal;
  const skillsError = errors?.skills?.root?.message ?? errors?.skills?.message;

  const change = { shouldDirty: true, shouldValidate: formState.isSubmitted };
  const pickKind = (kind: GoalKind) => {
    // The kind that is already picked: nothing changes, and the goal stays.
    if (kind === goal.kind) return;
    setValue("goal.kind", kind, change);
    // The ready-made goals differ per kind, so the old pick no longer shows.
    if (goal.mode === "template") setValue("goal.template", "", change);
  };
  const pickTemplate = (id: string) => {
    setValue("goal.mode", "template", change);
    setValue("goal.template", id, change);
  };
  const pickOwn = () => {
    setValue("goal.mode", "own", change);
    setValue("goal.template", "", change);
  };

  const isOwn = goal.mode === "own";

  return (
    <section className="flex flex-col gap-2 rounded-[18px] border-2 border-dashed border-cream/20 bg-panel px-[18px] pt-[13px] pb-[14px]">
      <h2 className="m-0 font-display text-[19px] font-semibold">{t("profile.goalTitle")}</h2>

      <div
        role="group"
        aria-label={t("profile.goalKind")}
        className="flex gap-1 rounded-xl bg-well p-1"
      >
        {GOAL_KINDS.map((kind) => (
          <button
            key={kind}
            type="button"
            aria-pressed={goal.kind === kind}
            onClick={() => pickKind(kind)}
            className={cn(
              "h-[38px] flex-1 rounded-[9px] text-[15px] font-bold",
              goal.kind === kind ? "bg-cream text-ink" : "text-mist hover:text-cream",
            )}
          >
            {t(`profile.kinds.${kind}`)}
          </button>
        ))}
      </div>

      {isLoading && <p className="m-0 py-2 text-sm text-mist">{t("common.loading")}</p>}
      {error && (
        <p role="alert" className="m-0 py-2 text-sm font-semibold text-salmon">
          {t("profile.templatesFailed")}
        </p>
      )}

      <div role="radiogroup" aria-label={t("profile.goalTitle")} className="flex flex-col gap-2">
        {templates
          .filter((template) => template.kind === goal.kind)
          .map((template) => (
            <GoalOption
              key={template.id}
              checked={!isOwn && goal.template === template.id}
              onPick={() => pickTemplate(template.id)}
              title={template.title}
              summary={template.summary}
            />
          ))}
        <GoalOption
          checked={isOwn}
          onPick={pickOwn}
          title={t(`profile.ownGoal.${goal.kind}`)}
          summary={t("profile.ownGoalHint")}
        />
      </div>

      {errors?.template?.message && (
        <p role="alert" className="m-0 text-sm font-semibold text-salmon">
          {t(errors.template.message)}
        </p>
      )}

      {isOwn && (
        <div className="flex flex-col gap-2 rounded-xl bg-cream/7 p-3">
          <label className="flex flex-col gap-1.5">
            <span className="text-sm font-semibold text-mist">{t("profile.ownTitleLabel")}</span>
            <Input
              {...register("goal.title")}
              maxLength={MAX_TITLE_LENGTH}
              placeholder={t(`profile.ownTitlePlaceholder.${goal.kind}`)}
              aria-invalid={errors?.title ? true : undefined}
              className="h-11 rounded-xl border-2 border-cream/25 bg-cream px-3.5 text-base text-ink placeholder:text-slate md:text-base dark:bg-cream"
            />
          </label>
          {errors?.title?.message && (
            <p role="alert" className="m-0 text-sm font-semibold text-salmon">
              {t(errors.title.message)}
            </p>
          )}

          <span className="text-sm font-semibold text-mist">{t("profile.ownSkillsLabel")}</span>
          <ul className="m-0 flex list-none flex-wrap gap-2 p-0">
            {goalSkills.map((field, index) => (
              <li
                key={field.id}
                className="flex items-center gap-2 rounded-[10px] bg-well py-1 ps-1.5 pe-1 text-sm font-bold"
              >
                <QuiltBlock name={field.name} size={26} rounds={2} />
                {field.name}
                <Button
                  variant="ghost"
                  size="icon-sm"
                  className="size-7"
                  onClick={() => onRemoveGoalSkill(index)}
                  aria-label={t("profile.removeSkill", { skill: field.name })}
                >
                  <X className="size-3 text-mist" strokeWidth={3} />
                </Button>
              </li>
            ))}
            <li>
              <Button variant="dashed" size="sm" className="h-9" onClick={onAddGoalSkill}>
                <Plus className="size-3.5" strokeWidth={3} />
                {t("profile.addGoalSkill")}
              </Button>
            </li>
          </ul>
          {skillsError && (
            <p role="alert" className="m-0 text-sm font-semibold text-salmon">
              {t(skillsError)}
            </p>
          )}
        </div>
      )}

      {footer}
    </section>
  );
}

type GoalOptionProps = { checked: boolean; onPick: () => void; title: string; summary: string };

function GoalOption({ checked, onPick, title, summary }: GoalOptionProps) {
  return (
    <button
      type="button"
      role="radio"
      aria-checked={checked}
      onClick={onPick}
      className={cn(
        "flex min-h-[54px] items-center gap-3.5 rounded-xl border-2 px-3.5 py-1.5 text-start",
        checked ? "border-gold bg-gold/12" : "border-cream/20 hover:border-cream/45",
      )}
    >
      <span
        aria-hidden="true"
        className={cn(
          "size-[18px] shrink-0 rounded-full border-2 border-cream shadow-[inset_0_0_0_3px_var(--color-panel)]",
          checked ? "bg-gold" : "bg-transparent",
        )}
      />
      <span className="flex flex-col gap-0.5">
        <span className="font-bold">{title}</span>
        <span className="text-sm text-mist">{summary}</span>
      </span>
    </button>
  );
}
