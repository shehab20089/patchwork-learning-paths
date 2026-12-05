import type { CSSProperties } from "react";
import { Check } from "lucide-react";

import { cn } from "@/lib/utils";

// The small things pinned on a quilt block to show its status.

/** A green tick: the module is done. */
export function DoneBadge({ className, style }: { className?: string; style?: CSSProperties }) {
  return (
    <span
      aria-hidden="true"
      className={cn(
        "absolute -end-[9px] -top-[9px] flex size-8 items-center justify-center rounded-full bg-mint text-forest ring-[3px] ring-quilt",
        className,
      )}
      style={style}
    >
      <Check className="size-[62%]" strokeWidth={3.4} />
    </span>
  );
}

/** A needle with gold thread that bobs: the module is in progress. */
export function Needle({ className }: { className?: string }) {
  return (
    <svg
      aria-hidden="true"
      viewBox="0 0 46 46"
      className={cn(
        "pointer-events-none absolute -end-[18px] -top-[18px] size-[50px] animate-bob",
        className,
      )}
      fill="none"
      strokeLinecap="round"
    >
      <path d="M33 13C46 19 41 34 26 31" className="stroke-gold" strokeWidth="2.6" />
      <path d="M8 40L38 8" className="stroke-cream" strokeWidth="4" />
      <path d="M31.5 15L35 11.2" className="stroke-quilt" strokeWidth="1.6" />
    </svg>
  );
}

/** A red pin: the module is ready to start. */
export function Pin({ className }: { className?: string }) {
  return (
    <svg
      aria-hidden="true"
      viewBox="0 0 28 34"
      className={cn("pointer-events-none h-9 w-[30px]", className)}
      fill="none"
    >
      <path d="M13 13L21 31" className="stroke-mist" strokeWidth="2.6" strokeLinecap="round" />
      <circle cx="11" cy="10" r="9" className="fill-coral" />
      <circle cx="8" cy="7" r="2.8" className="fill-fabric-coral-l2" />
    </svg>
  );
}
