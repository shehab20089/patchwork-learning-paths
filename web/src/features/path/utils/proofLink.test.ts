import { describe, expect, it } from "vitest";

import type { Proof } from "../api/types";
import { checkLink, isWebLink, MAX_LINK_LENGTH, toProofGroups, toShownAddress } from "./proofLink";

describe("checkLink", () => {
  it("takes a web address as it is, without the spaces around it", () => {
    expect(checkLink("  https://example.com/you/tool \n")).toEqual({
      url: "https://example.com/you/tool",
    });
    expect(checkLink("http://example.com")).toEqual({ url: "http://example.com" });
    expect(checkLink("HTTPS://Example.com/CV")).toEqual({ url: "HTTPS://Example.com/CV" });
  });

  it("puts https:// in front of an address that starts with a host", () => {
    expect(checkLink("example.com/you/tool")).toEqual({ url: "https://example.com/you/tool" });
    expect(checkLink("www.example.com")).toEqual({ url: "https://www.example.com" });
    expect(checkLink("example.com:8080/demo")).toEqual({ url: "https://example.com:8080/demo" });
  });

  it("says when nothing was typed", () => {
    expect(checkLink("")).toEqual({ problem: "empty" });
    expect(checkLink("   \t")).toEqual({ problem: "empty" });
  });

  it.each([
    ["words", "my project"],
    ["one word", "portfolio"],
    ["a host and a port without a dot", "localhost:8080"],
    ["a script", "javascript:alert(1)"],
    ["mail", "mailto:you@example.com"],
    ["a file", "file:///home/you/cv.pdf"],
    ["another scheme", "ftp://example.com/file"],
    ["a scheme without slashes", "https:example.com"],
    ["nothing after the scheme", "https://"],
  ])("refuses %s", (_name, typed) => {
    expect(checkLink(typed)).toEqual({ problem: "notWeb" });
  });

  it("allows an address up to the limit of Go, and no longer", () => {
    const start = "https://example.com/";
    const longest = start + "a".repeat(MAX_LINK_LENGTH - start.length);
    expect(checkLink(longest)).toEqual({ url: longest });
    expect(checkLink(`${longest}a`)).toEqual({ problem: "tooLong" });
  });

  it("counts the https:// it adds", () => {
    const start = "example.com/";
    const typed = start + "a".repeat(MAX_LINK_LENGTH - start.length);
    expect(typed).toHaveLength(MAX_LINK_LENGTH);
    expect(checkLink(typed)).toEqual({ problem: "tooLong" });
  });
});

describe("isWebLink", () => {
  it("is true only for http and https", () => {
    expect(isWebLink("https://example.com")).toBe(true);
    expect(isWebLink("HTTP://example.com")).toBe(true);
    expect(isWebLink("javascript:alert(1)")).toBe(false);
    expect(isWebLink("example.com")).toBe(false);
    expect(isWebLink("")).toBe(false);
  });
});

describe("toShownAddress", () => {
  it("leaves out the scheme, www. and a last slash", () => {
    expect(toShownAddress("https://www.example.com/")).toBe("example.com");
    expect(toShownAddress("http://example.com/you/tool/")).toBe("example.com/you/tool");
    expect(toShownAddress("HTTPS://WWW.Example.com/CV")).toBe("Example.com/CV");
  });

  it("keeps the rest of the address", () => {
    expect(toShownAddress("https://docs.example.com/a/b?tab=2#top")).toBe(
      "docs.example.com/a/b?tab=2#top",
    );
    expect(toShownAddress("https://example.com/www.html")).toBe("example.com/www.html");
  });
});

describe("toProofGroups", () => {
  const link = (moduleId: number, check: number): Proof => ({
    moduleId,
    moduleName: `Module ${moduleId}`,
    check,
    text: `Check ${check}`,
    url: `https://example.com/${moduleId}/${check}`,
  });
  const proof = [link(7, 1), link(7, 3), link(2, 2), link(9, 1), link(9, 2)];

  it("groups the links by module and keeps the order of the path", () => {
    const groups = toProofGroups(proof);
    expect(groups.map((group) => group.moduleName)).toEqual(["Module 7", "Module 2", "Module 9"]);
    expect(groups.map((group) => group.items.map((item) => item.check))).toEqual([
      [1, 3],
      [2],
      [1, 2],
    ]);
  });

  it("keeps only the first links when there is a limit, counted over all modules", () => {
    const groups = toProofGroups(proof, 4);
    expect(groups.map((group) => group.items.length)).toEqual([2, 1, 1]);
    expect(toProofGroups(proof, 2).map((group) => group.moduleId)).toEqual([7]);
  });

  it("gives no group for no links", () => {
    expect(toProofGroups([])).toEqual([]);
  });

  it("does not change the list it was given", () => {
    const copy = structuredClone(proof);
    toProofGroups(proof, 3);
    expect(proof).toEqual(copy);
  });
});
