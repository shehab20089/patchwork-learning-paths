import { cn } from "@/lib/utils";

/** A turning ring of dashed thread. */
export function ThreadSpinner({ className }: { className?: string }) {
  return (
    <span
      aria-hidden="true"
      className={cn(
        "block size-[22px] shrink-0 animate-thread rounded-full border-[3px] border-dashed border-lilac",
        className,
      )}
    />
  );
}
