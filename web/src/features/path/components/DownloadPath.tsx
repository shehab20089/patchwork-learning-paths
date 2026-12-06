import { useId } from "react";
import { Check, Download } from "lucide-react";
import { Trans, useTranslation } from "react-i18next";

import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";

import { useDownloadPath } from "../hooks/useDownloadPath";

type DownloadPathProps = {
  /** A quiet link under the pace, or a button on the finished path. */
  look: "link" | "button";
};

/**
 * "Download my path": the goal, the progress and every check as one text
 * file. What happens is said right under the control, which is also the retry.
 */
export function DownloadPath({ look }: DownloadPathProps) {
  const { t } = useTranslation();
  const { download, phase, fileName } = useDownloadPath();
  const hintId = useId();
  const isButton = look === "button";
  const isMaking = phase === "making";
  const iconSize = isButton ? "size-[17px]" : "size-[15px]";

  return (
    <div className={cn("flex max-w-full min-w-0 flex-col items-start gap-1", isButton && "mt-1.5")}>
      {/* Not disabled while the file is made, so the focus stays where it is. */}
      <Button
        variant={isButton ? "outline" : "link"}
        aria-describedby={hintId}
        aria-disabled={isMaking || undefined}
        aria-busy={isMaking || undefined}
        onClick={download}
        className={
          isButton
            ? "h-11 gap-2 text-[15px] font-bold"
            : "-my-[11px] h-11 gap-1.5 px-0.5 text-sm font-semibold text-mist hover:text-cream"
        }
      >
        {isMaking ? (
          <span
            aria-hidden="true"
            className={cn(
              "shrink-0 rounded-full border-[2.5px] border-dashed border-lilac motion-safe:animate-spin",
              iconSize,
            )}
          />
        ) : (
          <Download aria-hidden="true" className={iconSize} strokeWidth={2.6} />
        )}
        {t(isMaking ? "path.download.making" : "path.download.label")}
      </Button>
      <span id={hintId} hidden>
        {t("path.download.hint")}
      </span>

      {phase === "done" && (
        <p
          aria-hidden="true"
          className="m-0 flex max-w-full items-start gap-1.5 text-sm font-semibold text-mint"
        >
          <Check className="mt-[2.5px] size-[15px] shrink-0" strokeWidth={3.2} />
          <span className="min-w-0 break-words">
            <Trans
              i18nKey="path.download.done"
              values={{ name: fileName }}
              components={{ b: <b className="font-bold text-cream" /> }}
            />
          </span>
        </p>
      )}
      {(phase === "failed" || phase === "gone") && (
        <p role="alert" className="m-0 text-sm font-semibold text-salmon">
          {t(phase === "gone" ? "path.download.gone" : "path.download.error")}
        </p>
      )}

      {/* The green line is for the eye. This one says the same to a screen reader, once. */}
      <p role="status" className="sr-only">
        {isMaking && t("path.download.making")}
        {phase === "done" && t("path.download.doneSr", { name: fileName })}
      </p>
    </div>
  );
}
