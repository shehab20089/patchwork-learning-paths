import { cn } from "@/lib/utils";

/** The hours a full bar stands for. The notches mark every eighth of it: 5 hours. */
const FULL_BAR_HOURS = 40;

const TONE = {
  cream: "bg-cream",
  gold: "bg-gold",
  quiet: "bg-mist/60",
  ink: "bg-ink",
} as const;

export type SizeBarTone = keyof typeof TONE;

type SizeBarProps = {
  /** Rough hours of the whole module. Nothing is drawn for 0. */
  hours: number;
  /** Hours still to go. What is behind is drawn in mint. Left out: all of them. */
  hoursLeft?: number;
  /** The colour of the part that is still to go. */
  tone?: SizeBarTone;
  /** The bar lies on a cream card, so its empty part is dark. */
  onCream?: boolean;
  className?: string;
};

/**
 * How big a module is, as a short bar on one fixed scale: a full bar is 40
 * hours, with a notch every 5. The words beside it say the same, so a screen
 * reader skips the bar.
 */
export function SizeBar({
  hours,
  hoursLeft = hours,
  tone = "cream",
  onCream = false,
  className,
}: SizeBarProps) {
  if (!(hours > 0)) return null;

  const length = Math.min(hours / FULL_BAR_HOURS, 1) * 100;
  const left = Math.min(Math.max(hoursLeft, 0), hours);
  const behind = ((hours - left) / hours) * length;

  return (
    <span
      aria-hidden="true"
      className={cn(
        "size-notches flex h-1.5 w-[104px] shrink-0 overflow-hidden rounded-[3px]",
        onCream ? "bg-ink/14" : "bg-cream/16",
        className,
      )}
    >
      {/* Two parts in a row, so the bar also reads from the right in right-to-left languages. */}
      <span
        className="h-full bg-mint transition-[width] duration-500"
        style={{ width: `${behind}%` }}
      />
      <span
        className={cn("h-full transition-[width] duration-500", TONE[tone])}
        style={{ width: `${length - behind}%` }}
      />
    </span>
  );
}
