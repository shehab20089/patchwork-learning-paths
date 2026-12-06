import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { hasOwnEscape, OWN_ESCAPE } from "./ownEscape";

/** The tests run without a browser, so this stands in for an element of the page. */
class FakeElement {
  private readonly marked: boolean;

  constructor(marked: boolean) {
    this.marked = marked;
  }

  closest(selector: string) {
    return this.marked && selector === "[data-own-escape]" ? this : null;
  }
}

const asTarget = (element: FakeElement) => element as unknown as EventTarget;

describe("hasOwnEscape", () => {
  beforeEach(() => vi.stubGlobal("Element", FakeElement));
  afterEach(() => vi.unstubAllGlobals());

  it("is true for a key pressed inside a part that closes itself", () => {
    expect(hasOwnEscape(asTarget(new FakeElement(true)))).toBe(true);
  });

  it("is false anywhere else in the window", () => {
    expect(hasOwnEscape(asTarget(new FakeElement(false)))).toBe(false);
  });

  it("is false when the key press has no element", () => {
    expect(hasOwnEscape(null)).toBe(false);
    expect(hasOwnEscape({} as EventTarget)).toBe(false);
  });

  it("marks a part with the attribute it looks for", () => {
    expect(Object.keys(OWN_ESCAPE)).toEqual(["data-own-escape"]);
  });
});
