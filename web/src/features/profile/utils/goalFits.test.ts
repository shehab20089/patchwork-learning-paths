import { describe, expect, it } from "vitest";

import type { GoalFit } from "../api/types";
import { fitsByTemplate, toCompareSkillIds } from "./goalFits";

describe("toCompareSkillIds", () => {
  it("gives the ids smallest first, each once", () => {
    expect(
      toCompareSkillIds([{ skillId: 30 }, { skillId: 7 }, { skillId: 30 }, { skillId: 12 }]),
    ).toEqual([7, 12, 30]);
  });

  it("gives the same ids when only the order of the skills changed", () => {
    const first = toCompareSkillIds([{ skillId: 3 }, { skillId: 1 }, { skillId: 2 }]);
    const second = toCompareSkillIds([{ skillId: 2 }, { skillId: 3 }, { skillId: 1 }]);
    expect(first).toEqual(second);
  });

  it("gives no ids for a learner without skills", () => {
    expect(toCompareSkillIds([])).toEqual([]);
  });

  it("does not change the list it was given", () => {
    const skills = [{ skillId: 9 }, { skillId: 4 }];
    toCompareSkillIds(skills);
    expect(skills).toEqual([{ skillId: 9 }, { skillId: 4 }]);
  });
});

describe("fitsByTemplate", () => {
  const fits: GoalFit[] = [
    { template: "go-backend-developer", hours: 176, missing: 10, have: 0, closest: false },
    { template: "devops-engineer", hours: 110, missing: 8, have: 1, closest: true },
  ];

  it("finds the answer of a goal by its id", () => {
    const byId = fitsByTemplate(fits);
    expect(byId["devops-engineer"]).toEqual(fits[1]);
    expect(byId["go-backend-developer"]?.hours).toBe(176);
  });

  it("has nothing for a goal Go did not answer for", () => {
    expect(fitsByTemplate(fits)["python-data-stack"]).toBeUndefined();
  });

  it("is empty while there is no answer yet", () => {
    expect(fitsByTemplate(undefined)).toEqual({});
  });
});
