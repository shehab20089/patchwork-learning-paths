import { describe, expect, it } from "vitest";

import { profileSchema, type ProfileFormValues } from "./profileSchema";

const valid: ProfileFormValues = {
  experience: "Five years of front-end work.",
  skills: [{ skillId: 12, name: "React.js", level: "strong", years: 5 }],
  goal: { mode: "template", kind: "role", template: "go-backend-developer", title: "", skills: [] },
};

function messagesOf(values: ProfileFormValues): string[] {
  const result = profileSchema.safeParse(values);
  return result.success ? [] : result.error.issues.map((issue) => issue.message);
}

describe("profileSchema", () => {
  it("accepts a profile with a ready-made goal", () => {
    expect(messagesOf(valid)).toEqual([]);
  });

  it("asks for a goal", () => {
    const values = { ...valid, goal: { ...valid.goal, template: "" } };
    expect(messagesOf(values)).toEqual(["validation.goalRequired"]);
  });

  it("asks for a title and skills when the goal is in the learner's own words", () => {
    const values: ProfileFormValues = {
      ...valid,
      goal: { mode: "own", kind: "project", template: "", title: "  ", skills: [] },
    };
    expect(messagesOf(values)).toEqual([
      "validation.goalTitleRequired",
      "validation.goalSkillsRequired",
    ]);
  });

  it("accepts a goal in the learner's own words", () => {
    const values: ProfileFormValues = {
      ...valid,
      goal: {
        mode: "own",
        kind: "project",
        template: "",
        title: "A booking service",
        skills: [{ skillId: 76, name: "Golang" }],
      },
    };
    expect(messagesOf(values)).toEqual([]);
  });

  it("keeps the years of a skill between 0 and 60", () => {
    const values = { ...valid, skills: [{ ...valid.skills[0], years: 61 }] };
    expect(messagesOf(values)).toEqual(["validation.yearsRange"]);
  });
});
