import { describe, expect, it } from "vitest";

import { FALLBACK_DOWNLOAD_NAME, toDownloadName } from "./downloadName";

describe("toDownloadName", () => {
  it("reads the name Go sends, with or without quotes", () => {
    expect(toDownloadName("attachment; filename=my-path-go-backend-developer-2026-12-06.md")).toBe(
      "my-path-go-backend-developer-2026-12-06.md",
    );
    expect(toDownloadName('attachment; filename="my-path-2026-12-06.md"')).toBe(
      "my-path-2026-12-06.md",
    );
    expect(toDownloadName("attachment; FILENAME=notes.md; size=12")).toBe("notes.md");
  });

  it.each([
    ["no header", undefined],
    ["a header without a name", "attachment"],
    ["an empty name", 'attachment; filename=""'],
    ["a name with a folder in it", 'attachment; filename="../../start.md"'],
    ["a name with a space", 'attachment; filename="my path.md"'],
    ["a hidden file", "attachment; filename=.profile"],
    ["something that is not text", 42],
  ])("falls back for %s", (_name, header) => {
    expect(toDownloadName(header)).toBe(FALLBACK_DOWNLOAD_NAME);
  });
});
