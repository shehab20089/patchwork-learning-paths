import { describe, expect, it } from "vitest";

import { clothColor, FABRICS, glyphFor, swatchFor } from "./fabric";

describe("swatchFor", () => {
  it("gives well-known skills their own look", () => {
    expect(swatchFor("Golang")).toEqual({ fabric: "teal", glyph: "Go" });
    expect(swatchFor("  rest api ")).toEqual({ fabric: "amber", glyph: "API" });
  });

  it("gives any other skill the same look every time", () => {
    const first = swatchFor("Machine Learning");
    expect(swatchFor("Machine Learning")).toEqual(first);
    expect(FABRICS).toContain(first.fabric);
    expect(first.glyph).toBe("ML");
  });
});

describe("glyphFor", () => {
  it("keeps short names as they are", () => {
    expect(glyphFor("Git")).toBe("Git");
    expect(glyphFor("C#")).toBe("C#");
  });

  it("takes two letters of a single word", () => {
    expect(glyphFor("Python")).toBe("Py");
    expect(glyphFor("jQuery")).toBe("Jq");
  });

  it("takes the first letters of the first two words", () => {
    expect(glyphFor("Spring Boot")).toBe("SB");
    expect(glyphFor("Microsoft Power Platform")).toBe("MP");
    expect(glyphFor("Node.js")).toBe("NJ");
    expect(glyphFor(".NET Core")).toBe("NC");
  });
});

describe("clothColor", () => {
  it("points at the colour defined in the stylesheet", () => {
    expect(clothColor("teal", "d1")).toBe("var(--color-fabric-teal-d1)");
  });
});
