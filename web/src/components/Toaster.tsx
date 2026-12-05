import { X } from "lucide-react";
import { useTranslation } from "react-i18next";

import { cn } from "@/lib/utils";
import { useNoticeStore } from "@/stores/useNoticeStore";

/** Draws the notices of the app in a corner of the screen. */
export function Toaster() {
  const { t } = useTranslation();
  const notices = useNoticeStore((s) => s.notices);
  const dismiss = useNoticeStore((s) => s.dismiss);

  return (
    <div className="pointer-events-none fixed end-4 bottom-4 z-[70] flex w-[min(24rem,calc(100vw-2rem))] flex-col gap-2">
      {notices.map((notice) => (
        <div
          key={notice.id}
          role={notice.kind === "error" ? "alert" : "status"}
          className={cn(
            "pointer-events-auto flex animate-fade items-start gap-3 rounded-xl border-2 border-dashed bg-cream px-4 py-3 text-[15px] font-semibold shadow-xl",
            notice.kind === "error" ? "border-rust text-brick" : "border-forest/50 text-forest",
          )}
        >
          <span className="min-w-0 flex-1 text-start leading-snug">{notice.text}</span>
          <button
            type="button"
            onClick={() => dismiss(notice.id)}
            aria-label={t("common.close")}
            className="flex size-7 shrink-0 items-center justify-center rounded-md text-ink hover:bg-ink/10"
          >
            <X className="size-4" strokeWidth={3} />
          </button>
        </div>
      ))}
    </div>
  );
}
