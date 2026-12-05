import type { ReactNode } from "react";
import { Clock } from "lucide-react";

import { cn } from "@/lib/utils";

/** A time estimate with a small clock. The caller gives the words. */
export function HoursNote({ children, className }: { children: ReactNode; className?: string }) {
  return (
    <span
      className={cn(
        "inline-flex items-center gap-1.5 text-sm font-semibold whitespace-nowrap text-mist",
        className,
      )}
    >
      <Clock aria-hidden="true" className="size-[1em] shrink-0" strokeWidth={2.6} />
      {children}
    </span>
  );
}
