import { describe, expect, it } from "vitest";

import type { Profile } from "../api/types";
import { EMPTY_GOAL, toFormValues, toProfileBody } from "./mappers";

const golang = { id: 76, name: "Golang" };
const react = { id: 12, name: "React.js" };

describe("toFormValues", () => {
  it("gives an empty form to a learner without a profile", () => {
    expect(toFormValues(undefined)).toEqual({ experience: "", skills: [], goal: EMPTY_GOAL });
  });

  it("keeps a ready-made goal by its id", () => {
    const profile: Profile = {
      experience: "Front-end developer",
      skills: [{ skill: react, level: "strong", years: 5 }],
      goal: {
        kind: "role",
        title: "Go backend developer",
        template: "go-backend-developer",
        skills: [golang],
      },
    };
    expect(toFormValues(profile)).toEqual({
      experience: "Front-end developer",
      skills: [{ skillId: 12, name: "React.js", level: "strong", years: 5 }],
      goal: {
        mode: "template",
        kind: "role",
        template: "go-backend-developer",
        title: "",
        skills: [],
      },
    });
  });

  it("keeps a goal in the learner's own words with its skills", () => {
    const profile: Profile = {
      experience: "",
      skills: [],
      goal: { kind: "project", title: "A booking service", skills: [golang] },
    };
    expect(toFormValues(profile).goal).toEqual({
      mode: "own",
      kind: "project",
      template: "",
      title: "A booking service",
      skills: [{ skillId: 76, name: "Golang" }],
    });
  });
});

describe("toProfileBody", () => {
  const base = toFormValues(undefined);

  it("sends a ready-made goal as its id only", () => {
    const body = toProfileBody({
      ...base,
      experience: "  Front-end developer ",
      skills: [{ skillId: 12, name: "React.js", level: "strong", years: 5 }],
      goal: { ...EMPTY_GOAL, template: "go-backend-developer" },
    });
    expect(body).toEqual({
      experience: "Front-end developer",
      skills: [{ skillId: 12, level: "strong", years: 5 }],
      goal: { template: "go-backend-developer" },
    });
  });

  it("sends a goal in the learner's own words with skill ids", () => {
    const body = toProfileBody({
      ...base,
      goal: {
        mode: "own",
        kind: "stack",
        template: "",
        title: " Go and Postgres ",
        skills: [{ skillId: 76, name: "Golang" }],
      },
    });
    expect(body.goal).toEqual({ kind: "stack", title: "Go and Postgres", skillIds: [76] });
  });

  it("sends no goal while the goal is not complete", () => {
    expect(toProfileBody(base).goal).toBeNull();
    const ownWithoutSkills = { ...EMPTY_GOAL, mode: "own" as const, title: "A booking service" };
    expect(toProfileBody({ ...base, goal: ownWithoutSkills }).goal).toBeNull();
  });
});
