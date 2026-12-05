// The geometry of a "log cabin" quilt block: a square in the middle and
// rounds of strips ("logs") sewn around it. One round is one check of a
// module, so a block grows as the learner ticks checks.

export type LogSide = "top" | "right" | "bottom" | "left";

export type Log = {
  /** The round this log belongs to, counted from 1 at the centre. */
  round: number;
  side: LogSide;
  x: number;
  y: number;
  width: number;
  height: number;
};

export type BlockLayout = {
  size: number;
  rounds: number;
  centre: { x: number; y: number; side: number };
  logs: Log[];
};

/** The share of the block the centre square takes. */
const CENTRE_SHARE = 0.3;

/**
 * Lays out a block of `size` pixels with the given number of rounds.
 * Odd rounds add a log on top and on the right, even rounds add one below
 * and on the left, so the block grows evenly and ends as a full square.
 */
export function layoutBlock(size: number, rounds: number): BlockLayout {
  const count = Math.max(1, Math.floor(rounds));
  const centreSide = Math.round(size * CENTRE_SHARE);
  const thickness = (size - centreSide) / count;

  let x = Math.floor(count / 2) * thickness;
  let y = Math.ceil(count / 2) * thickness;
  let side = centreSide;
  const centre = { x, y, side };

  const logs: Log[] = [];
  for (let round = 1; round <= count; round++) {
    if (round % 2 === 1) {
      logs.push({ round, side: "top", x, y: y - thickness, width: side, height: thickness });
      logs.push({
        round,
        side: "right",
        x: x + side,
        y: y - thickness,
        width: thickness,
        height: side + thickness,
      });
      y -= thickness;
    } else {
      logs.push({ round, side: "bottom", x, y: y + side, width: side, height: thickness });
      logs.push({
        round,
        side: "left",
        x: x - thickness,
        y,
        width: thickness,
        height: side + thickness,
      });
      x -= thickness;
    }
    side += thickness;
  }

  return { size, rounds: count, centre, logs };
}
