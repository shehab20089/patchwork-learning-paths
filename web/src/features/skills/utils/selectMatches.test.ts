import { describe, expect, it } from "vitest";

import { selectMatches } from "./selectMatches";

const skills = [
  { id: 1, name: "SQL" },
  { id: 2, name: "PostgreSQL", parent: { id: 1, name: "SQL" } },
  { id: 3, name: "MySQL", parent: { id: 1, name: "SQL" } },
];

describe("selectMatches", () => {
  it("leaves out skills that are picked already", () => {
    expect(selectMatches(skills, [2]).map((skill) => skill.id)).toEqual([1, 3]);
  });

  it("keeps only the first few", () => {
    expect(selectMatches(skills, [], 2)).toHaveLength(2);
  });
});
