import type { CSSProperties } from "react";

import { cn } from "@/lib/utils";
import { clothColor, swatchFor, type Fabric, type Tone } from "@/utils/fabric";
import { layoutBlock, type LogSide } from "@/utils/quiltBlock";

/**
 * How much of a block is sewn:
 * - full: a finished swatch, used for small pictures of a skill
 * - done: every round sewn, with quilting stitches on top
 * - doing: the first `sewn` rounds are sewn, the rest are chalk outlines
 * - ready / later: only outlines; "ready" asks to be started
 */
export type BlockMode = "full" | "done" | "doing" | "ready" | "later";

type QuiltBlockProps = {
  /** The skill name. It picks the cloth and the short label. */
  name: string;
  /** Width and height in pixels. */
  size: number;
  /** One round per check of the module. */
  rounds?: number;
  /** How many rounds are sewn, for mode "doing". */
  sewn?: number;
  mode?: BlockMode;
  /** Replaces the cloth the name would get. "linen" is for skills the learner already has. */
  fabric?: Fabric;
  /** Show the short label in the centre. Small blocks leave it out. */
  showGlyph?: boolean;
  /** Let a newly sewn round slide in from its side. */
  animate?: boolean;
  className?: string;
};

const CLOTH: Record<LogSide, { tone: Tone; print: string; sewIn: string }> = {
  top: { tone: "l1", print: "cloth-dots", sewIn: "animate-sew-top" },
  right: { tone: "l2", print: "cloth-plain", sewIn: "animate-sew-right" },
  bottom: { tone: "d1", print: "cloth-stripes", sewIn: "animate-sew-bottom" },
  left: { tone: "d2", print: "cloth-plain", sewIn: "animate-sew-left" },
};

const OUTLINE: Record<BlockMode, string> = {
  full: "",
  done: "",
  doing: "border-cream/55 bg-cream/10",
  ready: "border-cream/65 bg-cream/12",
  later: "border-mist/55 bg-cream/8",
};

/** A log cabin quilt block: the picture of one skill. */
export function QuiltBlock({
  name,
  size,
  rounds = 3,
  sewn = 0,
  mode = "full",
  fabric,
  showGlyph = size >= 80,
  animate = false,
  className,
}: QuiltBlockProps) {
  const swatch = swatchFor(name);
  const cloth = fabric ?? swatch.fabric;
  const { centre, logs } = layoutBlock(size, rounds);
  const allSewn = mode === "full" || mode === "done";

  return (
    // A block is a picture: it keeps its shape in right-to-left languages.
    <span
      dir="ltr"
      aria-hidden="true"
      className={cn("relative block shrink-0", className)}
      style={{ width: size, height: size }}
    >
      {logs.map((log) => {
        const print = CLOTH[log.side];
        const isSewn = allSewn || log.round <= sewn;
        const box: CSSProperties = {
          left: log.x,
          top: log.y,
          width: log.width,
          height: log.height,
        };
        return isSewn ? (
          <span
            key={`${log.round}-${log.side}-sewn`}
            className={cn("absolute border border-ink/25", print.print, animate && print.sewIn)}
            style={{ ...box, "--cloth": clothColor(cloth, print.tone) } as CSSProperties}
          />
        ) : (
          <span
            key={`${log.round}-${log.side}-open`}
            className={cn("absolute border-2 border-dashed", OUTLINE[mode])}
            style={box}
          />
        );
      })}

      <span
        className={cn(
          "absolute flex items-center justify-center font-display leading-none font-extrabold",
          mode === "later" ? "bg-mist/70 text-ink/75" : "bg-cream text-ink",
          mode === "ready" && "animate-pulse-gold",
        )}
        style={{
          left: centre.x,
          top: centre.y,
          width: centre.side,
          height: centre.side,
          fontSize: Math.round(centre.side * (swatch.glyph.length >= 3 ? 0.34 : 0.44)),
        }}
      >
        {showGlyph ? swatch.glyph : null}
      </span>

      {mode === "done" && size >= 60 && (
        <>
          <span className="pointer-events-none absolute inset-[11%] border-2 border-dashed border-white/70" />
          <span className="pointer-events-none absolute inset-[27%] rotate-45 border-2 border-dashed border-white/55" />
        </>
      )}
      {mode === "doing" && (
        <span className="pointer-events-none absolute -inset-1.5 rounded-md border-2 border-dashed border-gold" />
      )}
    </span>
  );
}
