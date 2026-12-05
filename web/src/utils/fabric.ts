// Which cloth and which short label a skill gets on screen. This is only
// about looks: the skills themselves come from the Go API.

export const FABRICS = ["teal", "violet", "amber", "coral", "blue", "green", "pink"] as const;

/** Linen is the plain cloth of skills the learner already has. */
export type Fabric = (typeof FABRICS)[number] | "linen";

/** Two light and two dark cloths per fabric. */
export type Tone = "l1" | "l2" | "d1" | "d2";

export type Swatch = { fabric: Fabric; glyph: string };

/** Skills that have a look of their own. Keys are lower-case names. */
const KNOWN_SWATCHES: Record<string, Swatch> = {
  golang: { fabric: "teal", glyph: "Go" },
  sql: { fabric: "violet", glyph: "SQL" },
  postgresql: { fabric: "violet", glyph: "PG" },
  docker: { fabric: "coral", glyph: "Dk" },
  devops: { fabric: "coral", glyph: "Ops" },
  "github actions": { fabric: "coral", glyph: "CI" },
  kubernetes: { fabric: "coral", glyph: "K8s" },
  terraform: { fabric: "coral", glyph: "TF" },
  aws: { fabric: "blue", glyph: "AWS" },
  "aws s3": { fabric: "blue", glyph: "S3" },
  "aws lambda": { fabric: "blue", glyph: "λ" },
  "rest api": { fabric: "amber", glyph: "API" },
  jwt: { fabric: "amber", glyph: "JWT" },
  redis: { fabric: "green", glyph: "Rd" },
  microservices: { fabric: "green", glyph: "MS" },
};

/** The cloth and the short label for a skill name. The same name always gets the same look. */
export function swatchFor(name: string): Swatch {
  const known = KNOWN_SWATCHES[name.trim().toLowerCase()];
  if (known) return known;
  return { fabric: FABRICS[hash(name) % FABRICS.length], glyph: glyphFor(name) };
}

/** A label of at most three characters, such as "ML" for "Machine Learning". */
export function glyphFor(name: string): string {
  const trimmed = name.trim();
  if (trimmed.length <= 3) return trimmed;

  const words = trimmed.split(/[^\p{L}\p{N}#+]+/u).filter(Boolean);
  if (words.length >= 2) {
    return words
      .slice(0, 2)
      .map((word) => word[0].toUpperCase())
      .join("");
  }
  const word = words[0] ?? trimmed;
  return word[0].toUpperCase() + word.slice(1, 2).toLowerCase();
}

/** The CSS colour of one cloth. The values live in index.css. */
export function clothColor(fabric: Fabric, tone: Tone): string {
  return `var(--color-fabric-${fabric}-${tone})`;
}

function hash(text: string): number {
  let sum = 0;
  for (const char of text.toLowerCase()) {
    sum = (sum * 31 + (char.codePointAt(0) ?? 0)) % 100_003;
  }
  return sum;
}
