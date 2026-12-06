import { z } from "zod";

// The same limits as the Go service. Go checks them again: this copy only
// lets the form speak up before a request is sent. Messages are translation keys.

export const LEVELS = ["basic", "working", "strong"] as const;
export const GOAL_KINDS = ["role", "project", "stack"] as const;
export const MAX_YEARS = 60;
export const MAX_TITLE_LENGTH = 120;
export const MAX_EXPERIENCE_LENGTH = 2000;
/** How a skill starts when the learner adds it without a level or years. */
export const NEW_SKILL = { level: "working", years: 1 } as const;

/** A skill picked from the skill graph. The name is kept to show it. */
const pickedSkillSchema = z.object({
  skillId: z.number().int().positive(),
  name: z.string(),
});

const knownSkillSchema = pickedSkillSchema.extend({
  level: z.enum(LEVELS),
  years: z.number().int().min(0, "validation.yearsRange").max(MAX_YEARS, "validation.yearsRange"),
});

/**
 * The goal is a ready-made one ("template") or one in the learner's own
 * words ("own"), which needs a title and the skills it takes.
 */
const goalSchema = z
  .object({
    mode: z.enum(["template", "own"]),
    kind: z.enum(GOAL_KINDS),
    template: z.string(),
    title: z.string().max(MAX_TITLE_LENGTH, "validation.goalTitleTooLong"),
    skills: z.array(pickedSkillSchema),
  })
  .superRefine((goal, ctx) => {
    if (goal.mode === "template") {
      if (!goal.template) {
        ctx.addIssue({ code: "custom", path: ["template"], message: "validation.goalRequired" });
      }
      return;
    }
    if (!goal.title.trim()) {
      ctx.addIssue({ code: "custom", path: ["title"], message: "validation.goalTitleRequired" });
    }
    if (goal.skills.length === 0) {
      ctx.addIssue({ code: "custom", path: ["skills"], message: "validation.goalSkillsRequired" });
    }
  });

export const profileSchema = z.object({
  experience: z.string().max(MAX_EXPERIENCE_LENGTH, "validation.experienceTooLong"),
  skills: z.array(knownSkillSchema),
  goal: goalSchema,
});

export type ProfileFormValues = z.infer<typeof profileSchema>;
export type GoalFormValues = ProfileFormValues["goal"];
export type KnownSkillFormValues = ProfileFormValues["skills"][number];
