import type { CSSProperties } from "react";

import { cn } from "@/lib/utils";

type GoldLineProps = {
  /** How far inside the edge of its parent the line sits, in pixels. */
  inset: number;
  /** Seconds until the line starts to run. Without it the line is simply there. */
  runAfter?: number;
  /** Called once the line has run all the way round. */
  onDone?: () => void;
};

const SECONDS_PER_SIDE = 0.25;

/** The four sides in the order the line runs: top, right, bottom, left. */
const SIDES = [
  {
    name: "top",
    border: "border-t-[3px]",
    box: (inset: number) => ({ left: inset, right: inset, top: inset }),
    hiddenFrom: "inset(0 100% 0 0)",
  },
  {
    name: "right",
    border: "border-l-[3px]",
    box: (inset: number) => ({ top: inset, bottom: inset, right: inset }),
    hiddenFrom: "inset(0 0 100% 0)",
  },
  {
    name: "bottom",
    border: "border-t-[3px]",
    box: (inset: number) => ({ left: inset, right: inset, bottom: inset }),
    hiddenFrom: "inset(0 0 0 100%)",
  },
  {
    name: "left",
    border: "border-l-[3px]",
    box: (inset: number) => ({ top: inset, bottom: inset, left: inset }),
    hiddenFrom: "inset(100% 0 0 0)",
  },
] as const;

/**
 * A dashed gold line round the inside of its parent. It can run round once,
 * side after side, to show that something is finished. The parent needs
 * "position: relative".
 */
export function GoldLine({ inset, runAfter, onDone }: GoldLineProps) {
  return SIDES.map((side, index) => {
    const run: CSSProperties | undefined =
      runAfter === undefined
        ? undefined
        : ({
            animationDelay: `${runAfter + index * SECONDS_PER_SIDE}s`,
            "--run-from": side.hiddenFrom,
          } as CSSProperties);

    return (
      <span
        key={side.name}
        aria-hidden="true"
        className={cn(
          "pointer-events-none absolute border-dashed border-gold",
          side.border,
          run && "animate-run",
        )}
        style={{ ...side.box(inset), ...run }}
        onAnimationEnd={index === SIDES.length - 1 ? onDone : undefined}
      />
    );
  });
}
