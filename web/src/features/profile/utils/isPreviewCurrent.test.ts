import { describe, expect, it } from "vitest";

import { isPreviewCurrent } from "./isPreviewCurrent";

const settled = {
  draftText: '{"goal":"a"}',
  askedText: '{"goal":"a"}',
  hasGoal: true,
  isFetching: false,
  isPlaceholderData: false,
};

describe("isPreviewCurrent", () => {
  it("is current when Go has answered for the profile in the form", () => {
    expect(isPreviewCurrent(settled)).toBe(true);
  });

  it("is not current while the learner is still editing", () => {
    expect(isPreviewCurrent({ ...settled, draftText: '{"goal":"b"}' })).toBe(false);
  });

  it("is not current while Go works on the answer", () => {
    expect(isPreviewCurrent({ ...settled, isFetching: true })).toBe(false);
  });

  it("is not current while the preview of an older draft is still shown", () => {
    expect(isPreviewCurrent({ ...settled, isPlaceholderData: true })).toBe(false);
  });

  it("is current without a goal: there is nothing to wait for", () => {
    expect(isPreviewCurrent({ ...settled, hasGoal: false, isFetching: true })).toBe(true);
  });
});
