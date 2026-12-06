import { z } from "zod";

import { checkLink, type LinkProblem } from "../utils/proofLink";

/** What is wrong with a typed link, as a translation key. */
export const LINK_PROBLEM_KEYS: Record<LinkProblem, string> = {
  empty: "validation.linkEmpty",
  notWeb: "validation.linkNotWeb",
  tooLong: "validation.linkTooLong",
};

export const proofSchema = z.object({
  /**
   * The address as typed. What comes out is the address to save: without the
   * spaces around it, and with https:// in front when that was left out.
   */
  url: z.string().transform((typed, ctx) => {
    const checked = checkLink(typed);
    if (checked.problem) {
      ctx.addIssue({ code: "custom", message: LINK_PROBLEM_KEYS[checked.problem] });
      return z.NEVER;
    }
    return checked.url;
  }),
});

export type ProofFormValues = z.infer<typeof proofSchema>;
