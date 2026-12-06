import { describe, expect, it } from "vitest";

import type { Resource, Resources } from "../api/types";
import { linksToLeaveOut, MAX_LINKS_TO_LEAVE_OUT, otherLinksOutcome } from "./otherLinks";

const tour: Resource = {
  kind: "tutorial",
  title: "A Tour of Go",
  url: "https://go.dev/tour/",
  site: "go.dev",
  why: "It runs in the browser.",
};

describe("linksToLeaveOut", () => {
  it("lists what the learner got before and what is on screen now", () => {
    expect(linksToLeaveOut(["https://a.example/"], ["https://b.example/"])).toEqual([
      "https://a.example/",
      "https://b.example/",
    ]);
  });

  it("lists each address once", () => {
    expect(
      linksToLeaveOut(["https://a.example/", "https://b.example/"], ["https://b.example/"]),
    ).toEqual(["https://a.example/", "https://b.example/"]);
  });

  it("is empty when nothing was shown yet", () => {
    expect(linksToLeaveOut([], [])).toEqual([]);
  });

  it("drops the oldest addresses when there are more than Go takes", () => {
    const before = Array.from(
      { length: MAX_LINKS_TO_LEAVE_OUT },
      (_, i) => `https://old.example/${i}`,
    );
    const onScreen = ["https://new.example/1", "https://new.example/2"];

    const out = linksToLeaveOut(before, onScreen);

    expect(out).toHaveLength(MAX_LINKS_TO_LEAVE_OUT);
    expect(out.slice(-2)).toEqual(onScreen);
    expect(out[0]).toBe("https://old.example/2");
  });
});

describe("otherLinksOutcome", () => {
  const answer = (over: Partial<Resources>): Resources => ({
    source: "ai",
    problem: null,
    resources: [tour],
    ...over,
  });

  it("is found when the AI coach picked pages", () => {
    expect(otherLinksOutcome(answer({}))).toBe("found");
  });

  it("is nothingNew when the AI coach answers without a page", () => {
    expect(otherLinksOutcome(answer({ resources: [] }))).toBe("nothingNew");
  });

  it("is notFromAi when Go answered with ready-made searches", () => {
    const problem = { code: "timeout", message: "Too slow.", canRetry: true } as const;
    expect(otherLinksOutcome(answer({ source: "rules", problem }))).toBe("notFromAi");
  });
});
