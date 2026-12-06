import { z } from "zod";

// The same limit as the Go service. Go checks it again: this copy only lets
// the form speak up before a request is sent. Messages are translation keys.

export const MAX_HOURS_PER_WEEK = 80;

/** What is wrong with the typed hours, or null when they can be sent. */
function problemWith(typed: string): string | null {
  if (typed === "") return "validation.paceEmpty";
  // "2.5", "six" and "-3" are all not a whole number.
  if (!/^\d+$/.test(typed)) return "validation.paceWhole";
  const hours = Number(typed);
  return hours >= 1 && hours <= MAX_HOURS_PER_WEEK ? null : "validation.paceRange";
}

export const paceSchema = z.object({
  /** The hours a week as typed. Text, so the form can say what is wrong with it. */
  hours: z
    .string()
    .trim()
    .superRefine((typed, ctx) => {
      const message = problemWith(typed);
      if (message) ctx.addIssue({ code: "custom", message });
    }),
});

export type PaceFormValues = z.infer<typeof paceSchema>;
