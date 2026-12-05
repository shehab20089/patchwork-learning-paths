import { Minus, Plus, X } from "lucide-react";
import { Controller, useFormContext, type FieldArrayWithId } from "react-hook-form";
import { useTranslation } from "react-i18next";

import { QuiltBlock } from "@/components/QuiltBlock";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";

import type { Level } from "../api/types";
import { LEVELS, MAX_YEARS, type ProfileFormValues } from "../validations/profileSchema";

type SkillsSectionProps = {
  fields: FieldArrayWithId<ProfileFormValues, "skills">[];
  onAdd: () => void;
  onRemove: (index: number) => void;
};

/** The skills the learner already has, each with a level and years. */
export function SkillsSection({ fields, onAdd, onRemove }: SkillsSectionProps) {
  const { t } = useTranslation();
  const { control, register, formState } = useFormContext<ProfileFormValues>();
  const experienceError = formState.errors.experience?.message;

  return (
    <section className="flex flex-col gap-[7px] rounded-[18px] border-2 border-dashed border-cream/20 bg-panel px-[18px] pt-[13px] pb-[14px]">
      <h2 className="m-0 font-display text-[19px] font-semibold">{t("profile.skillsTitle")}</h2>

      {fields.length === 0 && <p className="m-0 py-1 text-sm text-mist">{t("profile.noSkills")}</p>}

      {fields.map((field, index) => (
        <div
          key={field.id}
          className="flex min-h-[42px] flex-wrap items-center gap-2.5 rounded-xl bg-cream/7 py-[3px] ps-2.5 pe-2"
        >
          <QuiltBlock name={field.name} size={34} fabric="linen" />
          <span className="min-w-24 flex-1 text-[15px] leading-tight font-bold">{field.name}</span>

          <Controller
            control={control}
            name={`skills.${index}.level`}
            render={({ field: level }) => (
              <LevelPicker skillName={field.name} value={level.value} onChange={level.onChange} />
            )}
          />
          <Controller
            control={control}
            name={`skills.${index}.years`}
            render={({ field: years }) => (
              <YearsStepper skillName={field.name} value={years.value} onChange={years.onChange} />
            )}
          />

          <Button
            variant="ghost"
            size="icon-sm"
            onClick={() => onRemove(index)}
            aria-label={t("profile.removeSkill", { skill: field.name })}
          >
            <X className="size-3.5 text-mist" strokeWidth={3} />
          </Button>
        </div>
      ))}

      <Button variant="dashed" className="h-10" onClick={onAdd}>
        <Plus className="size-4" strokeWidth={3} />
        {t("profile.addSkill")}
      </Button>

      <label className="mt-2 flex flex-col gap-1.5">
        <span className="text-sm font-semibold text-mist">{t("profile.experienceLabel")}</span>
        <textarea
          {...register("experience")}
          rows={2}
          placeholder={t("profile.experiencePlaceholder")}
          aria-invalid={experienceError ? true : undefined}
          className="resize-y rounded-xl border-2 border-cream/25 bg-well px-3.5 py-2.5 text-[15px] text-cream placeholder:text-mist/60"
        />
        {experienceError && (
          <span role="alert" className="text-sm font-semibold text-salmon">
            {t(experienceError)}
          </span>
        )}
      </label>
    </section>
  );
}

type LevelPickerProps = { skillName: string; value: Level; onChange: (level: Level) => void };

function LevelPicker({ skillName, value, onChange }: LevelPickerProps) {
  const { t } = useTranslation();

  return (
    <div
      role="group"
      aria-label={t("profile.levelOf", { skill: skillName })}
      className="flex shrink-0 gap-0.5 rounded-[10px] bg-well p-[3px]"
    >
      {LEVELS.map((level) => (
        <button
          key={level}
          type="button"
          aria-pressed={value === level}
          onClick={() => onChange(level)}
          className={cn(
            "h-[30px] rounded-lg px-2 text-[13px] font-bold",
            value === level ? "bg-gold text-ink" : "text-mist hover:text-cream",
          )}
        >
          {t(`profile.levels.${level}`)}
        </button>
      ))}
    </div>
  );
}

type YearsStepperProps = { skillName: string; value: number; onChange: (years: number) => void };

function YearsStepper({ skillName, value, onChange }: YearsStepperProps) {
  const { t } = useTranslation();
  const stepClass =
    "flex h-8 w-[30px] items-center justify-center rounded-lg border-2 border-cream/25 hover:bg-cream/10 disabled:opacity-40";

  return (
    <div className="flex shrink-0 items-center gap-0.5">
      <button
        type="button"
        className={stepClass}
        disabled={value <= 0}
        onClick={() => onChange(value - 1)}
        aria-label={t("profile.fewerYears", { skill: skillName })}
      >
        <Minus className="size-3.5" strokeWidth={3} />
      </button>
      <span className="w-[52px] text-center text-sm">{t("profile.years", { count: value })}</span>
      <button
        type="button"
        className={stepClass}
        disabled={value >= MAX_YEARS}
        onClick={() => onChange(value + 1)}
        aria-label={t("profile.moreYears", { skill: skillName })}
      >
        <Plus className="size-3.5" strokeWidth={3} />
      </button>
    </div>
  );
}
