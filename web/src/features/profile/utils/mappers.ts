import type { Goal, GoalBody, Profile, ProfileBody } from "../api/types";
import type { GoalFormValues, ProfileFormValues } from "../validations/profileSchema";

/** The goal of a learner who has not picked one yet. */
export const EMPTY_GOAL: GoalFormValues = {
  mode: "template",
  kind: "role",
  template: "",
  title: "",
  skills: [],
};

/** Turns the saved profile into the values of the form. */
export function toFormValues(profile: Profile | undefined): ProfileFormValues {
  return {
    experience: profile?.experience ?? "",
    skills: (profile?.skills ?? []).map((known) => ({
      skillId: known.skill.id,
      name: known.skill.name,
      level: known.level,
      years: known.years,
    })),
    goal: toGoalValues(profile?.goal ?? null),
  };
}

function toGoalValues(goal: Goal | null): GoalFormValues {
  if (!goal) return EMPTY_GOAL;
  if (goal.template) return { ...EMPTY_GOAL, kind: goal.kind, template: goal.template };
  return {
    mode: "own",
    kind: goal.kind,
    template: "",
    title: goal.title,
    skills: goal.skills.map((skill) => ({ skillId: skill.id, name: skill.name })),
  };
}

/**
 * Turns the values of the form into the body the API takes. A goal that is
 * not complete yet is sent as "no goal", so a draft can be sent while the
 * learner is still editing.
 */
export function toProfileBody(values: ProfileFormValues): ProfileBody {
  return {
    experience: values.experience.trim(),
    skills: values.skills.map((known) => ({
      skillId: known.skillId,
      level: known.level,
      years: known.years,
    })),
    goal: toGoalBody(values.goal),
  };
}

function toGoalBody(goal: GoalFormValues): GoalBody | null {
  if (goal.mode === "template") {
    return goal.template ? { template: goal.template } : null;
  }
  const title = goal.title.trim();
  if (!title || goal.skills.length === 0) return null;
  return { kind: goal.kind, title, skillIds: goal.skills.map((skill) => skill.skillId) };
}
