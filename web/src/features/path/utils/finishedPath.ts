import type { PathModule } from "@/types/api";
import { clothColor, swatchFor } from "@/utils/fabric";

// How a finished path is drawn. This is only about looks and counting:
// whether a path is finished is decided in Go.

/** How many modules are there for the goal, picked by the coach, and added by the learner. */
export type SourceCounts = { goal: number; coach: number; added: number };

export function countBySource(modules: PathModule[]): SourceCounts {
  const counts: SourceCounts = { goal: 0, coach: 0, added: 0 };
  for (const module of modules) {
    if (module.source === "coach") counts.coach++;
    else if (module.source === "added") counts.added++;
    // Every other module is there because the goal needs it.
    else counts.goal++;
  }
  return counts;
}

const STRIPE = 24; // pixels

/**
 * The striped edge around the finished path: one stripe per module, in the
 * colour of that module. The result is a CSS background.
 */
export function edgeStripes(skillNames: string[]): string {
  if (skillNames.length === 0) return "none";

  const colours = skillNames.map((name) => clothColor(swatchFor(name).fabric, "d1"));
  // One module alone would give a plain edge.
  if (colours.length === 1) colours.push(clothColor(swatchFor(skillNames[0]).fabric, "l1"));

  const stops = colours.map(
    (colour, index) => `${colour} ${index * STRIPE}px ${(index + 1) * STRIPE}px`,
  );
  return `repeating-linear-gradient(135deg, ${stops.join(", ")})`;
}

const GAP = 4; // pixels between two squares
const BIGGEST_SQUARE = 96;

/** Where a square starts before it flies to its place, and when. */
export type MomentSquare = {
  module: PathModule;
  /** The module that was finished last. It lands after all the others. */
  isLast: boolean;
  /** Seconds until the square starts to move. */
  delay: number;
  /** Where it comes from, in pixels and degrees from its place. */
  from: { x: number; y: number; turn: number; scale: number };
};

/** A scrap of cloth that falls through the picture once. */
export type Scrap = {
  /** Percent from the left edge. */
  left: number;
  size: number;
  colour: string;
  /** Seconds. */
  delay: number;
  duration: number;
  fall: { x: number; y: number; from: number; to: number };
};

export type MomentPlan = {
  columns: number;
  /** Width and height of one square, in pixels. */
  size: number;
  squares: MomentSquare[];
  /** Empty places that fill the last row. */
  blanks: number;
  /** Seconds until the gold line starts to run round the picture. */
  lineAt: number;
  /** Seconds until the big tick drops on. */
  tickAt: number;
  scraps: Scrap[];
};

/** The ways a scrap can fall. */
const FALLS = [
  { x: -44, y: 520, from: 0, to: 320 },
  { x: 38, y: 580, from: 45, to: -230 },
  { x: 8, y: 450, from: 20, to: 210 },
];
const SCRAPS = 14;

/**
 * Plans the moment a path is finished: every module becomes one square of a
 * picture that is about as wide as it is high, and no wider than `maxWidth`
 * pixels. The squares fly in one after the other, the last finished module
 * comes last.
 */
export function planMoment(modules: PathModule[], lastId: number, maxWidth: number): MomentPlan {
  const count = modules.length;
  const columns = Math.max(1, Math.ceil(Math.sqrt(count)));
  const rows = Math.ceil(count / columns);
  const size = Math.min(BIGGEST_SQUARE, Math.floor((maxWidth - (columns - 1) * GAP) / columns));

  const lastDelay = round(0.4 + Math.max(0, count - 2) * 0.07);
  let earlier = 0;
  const squares = modules.map((module, index): MomentSquare => {
    const isLast = module.skill.id === lastId;
    // -1, 0 or 1: left, middle or right of the picture, and above, middle or below.
    const side = Math.sign((index % columns) - (columns - 1) / 2);
    const level = Math.sign(Math.floor(index / columns) - (rows - 1) / 2);
    return {
      module,
      isLast,
      delay: isLast ? lastDelay : round(0.15 + earlier++ * 0.07),
      from: {
        x: side * 56,
        y: level * 48,
        turn: side !== 0 ? (level > 0 ? -side : side) * 10 : level === 0 ? 0 : level * -7,
        scale: side === 0 && level === 0 ? 0.5 : 0.82,
      },
    };
  });

  const scraps = Array.from({ length: count > 0 ? SCRAPS : 0 }, (_, index): Scrap => {
    const { fabric } = swatchFor(modules[(index * 3) % count].skill.name);
    return {
      left: ((index * 71 + 9) % 92) + 3,
      size: 8 + (index % 3) * 4,
      colour: clothColor(fabric, index % 2 === 0 ? "d1" : "l1"),
      delay: round(lastDelay + 0.35 + (index % 7) * 0.09),
      duration: round(1.7 + (index % 4) * 0.2),
      fall: FALLS[index % FALLS.length],
    };
  });

  const lineAt = round(lastDelay + 0.6);
  return {
    columns,
    size,
    squares,
    blanks: (columns - (count % columns)) % columns,
    lineAt,
    tickAt: round(lineAt + 0.85),
    scraps,
  };
}

/** Two decimals are enough for a time in seconds. */
function round(seconds: number): number {
  return Math.round(seconds * 100) / 100;
}
