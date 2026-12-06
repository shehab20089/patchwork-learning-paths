import { describe, expect, it } from "vitest";

import type { FoundSkill } from "../api/types";
import { isStale, newFinds, textProblem, toSkillRows } from "./foundSkills";

const typescript: FoundSkill = {
  skill: { id: 5, name: "TypeScript" },
  level: "strong",
  years: 5,
  quote: "Five years of TypeScript",
};
const docker: FoundSkill = {
  skill: { id: 10, name: "Docker" },
  level: "basic",
  years: 0,
  quote: "used Docker",
};
/** A find of the rules: Go cannot tell a level or years, and has no quote. */
const python: FoundSkill = {
  skill: { id: 3, name: "Python" },
  level: null,
  years: null,
  quote: "",
};

describe("textProblem", () => {
  it("lets a text of 20 to 2000 characters through", () => {
    expect(textProblem("Five years of React.")).toBeNull();
    expect(textProblem("x".repeat(2000))).toBeNull();
  });

  it("says when there is too little to read", () => {
    expect(textProblem("")).toBe("short");
    expect(textProblem("Front-end dev.")).toBe("short");
  });

  it("does not count the spaces around the text", () => {
    expect(textProblem(`   Front-end dev.${" ".repeat(40)}`)).toBe("short");
    expect(textProblem(`  ${"x".repeat(2000)}  `)).toBeNull();
  });

  it("says when the text is too long", () => {
    expect(textProblem("x".repeat(2001))).toBe("long");
  });

  it("counts an emoji as one character, as Go does", () => {
    expect(textProblem("👍".repeat(19))).toBe("short");
    expect(textProblem("👍".repeat(20))).toBeNull();
  });
});

describe("isStale", () => {
  it("is false while the box holds the text the coach read", () => {
    expect(isStale("Five years of React.", "Five years of React.")).toBe(false);
    expect(isStale("Five years of React.", "  Five years of React.\n")).toBe(false);
  });

  it("is true once the text changed", () => {
    expect(isStale("Five years of React.", "Five years of React and Go.")).toBe(true);
  });
});

describe("newFinds", () => {
  it("keeps the finds that are not in the list, in their order", () => {
    expect(newFinds([typescript, docker, python], [10])).toEqual([typescript, python]);
  });

  it("keeps everything for an empty list and nothing when all are in it", () => {
    expect(newFinds([typescript, docker], [])).toEqual([typescript, docker]);
    expect(newFinds([typescript, docker], [5, 10, 99])).toEqual([]);
  });
});

describe("toSkillRows", () => {
  it("takes the level and the years the coach guessed, also 0 years", () => {
    expect(toSkillRows([typescript, docker])).toEqual([
      { skillId: 5, name: "TypeScript", level: "strong", years: 5 },
      { skillId: 10, name: "Docker", level: "basic", years: 0 },
    ]);
  });

  it("starts a find of the rules as a skill added by hand", () => {
    expect(toSkillRows([python])).toEqual([
      { skillId: 3, name: "Python", level: "working", years: 1 },
    ]);
  });
});
