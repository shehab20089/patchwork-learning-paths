import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { saveFile } from "./saveFile";

describe("saveFile", () => {
  // The tests run without a browser, so the page is a stand-in with one link.
  const link = { href: "", download: "", hidden: false, click: vi.fn(), remove: vi.fn() };
  const page = { createElement: vi.fn(() => link), body: { append: vi.fn() } };
  const createObjectURL = vi.fn(() => "blob:file");
  const revokeObjectURL = vi.fn();

  beforeEach(() => {
    vi.useFakeTimers();
    vi.stubGlobal("document", page);
    vi.stubGlobal("URL", { createObjectURL, revokeObjectURL });
  });

  afterEach(() => {
    vi.useRealTimers();
    vi.unstubAllGlobals();
    vi.clearAllMocks();
  });

  it("clicks a hidden link that saves the file under its name, and takes it away again", () => {
    const file = new Blob(["# My path"], { type: "text/markdown" });

    saveFile(file, "my-path-2026-12-06.md");

    expect(createObjectURL).toHaveBeenCalledWith(file);
    expect(page.createElement).toHaveBeenCalledWith("a");
    expect(link).toMatchObject({
      href: "blob:file",
      download: "my-path-2026-12-06.md",
      hidden: true,
    });
    expect(page.body.append).toHaveBeenCalledWith(link);
    expect(link.click).toHaveBeenCalledTimes(1);
    expect(link.remove).toHaveBeenCalledTimes(1);
  });

  it("lets the file go a moment later, so the browser has time to start", () => {
    saveFile(new Blob(["x"]), "my-path.md");

    expect(revokeObjectURL).not.toHaveBeenCalled();
    vi.runAllTimers();
    expect(revokeObjectURL).toHaveBeenCalledWith("blob:file");
  });
});
