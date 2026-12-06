import { describe, expect, it } from "vitest";

import { MAX_LINK_LENGTH } from "../utils/proofLink";
import { proofSchema } from "./proofSchema";

/** The one message the form would show, or null when the link can be sent. */
function messageFor(url: string): string | null {
  const result = proofSchema.safeParse({ url });
  return result.success ? null : (result.error.issues[0]?.message ?? null);
}

describe("proofSchema", () => {
  it("gives the address to save", () => {
    expect(proofSchema.parse({ url: " https://example.com/tool " })).toEqual({
      url: "https://example.com/tool",
    });
    expect(proofSchema.parse({ url: "example.com/tool" })).toEqual({
      url: "https://example.com/tool",
    });
  });

  it("names one problem, as a translation key", () => {
    expect(messageFor("")).toBe("validation.linkEmpty");
    expect(messageFor("   ")).toBe("validation.linkEmpty");
    expect(messageFor("my project")).toBe("validation.linkNotWeb");
    expect(messageFor("javascript:alert(1)")).toBe("validation.linkNotWeb");
    expect(messageFor(`https://example.com/${"a".repeat(MAX_LINK_LENGTH)}`)).toBe(
      "validation.linkTooLong",
    );
    expect(proofSchema.safeParse({ url: "" }).error?.issues).toHaveLength(1);
  });

  it("has no problem with a link that can be sent", () => {
    expect(messageFor("https://example.com")).toBeNull();
  });
});
