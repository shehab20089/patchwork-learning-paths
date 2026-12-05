import { useTranslation } from "react-i18next";

import { HoursNote } from "@/components/HoursNote";
import { QuiltBlock } from "@/components/QuiltBlock";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import { getErrorMessage } from "@/utils/getErrorMessage";

import type { ProfileBody } from "../api/types";
import { useProfilePreview } from "../hooks/useProfilePreview";
import type { ChangeKind, ChangeTile } from "../utils/changeSummary";

type ChangePreviewProps = {
  /** The profile as it stands in the form. */
  draft: ProfileBody;
  isDirty: boolean;
  isSaving: boolean;
  onKeep: () => void;
};

const TAG: Record<ChangeKind, string> = {
  new: "bg-sky text-ink",
  out: "bg-salmon text-ink",
  stays: "",
};

/**
 * Shows what the edited profile would do to the path before anything is
 * saved: which modules are new, which leave and which stay.
 */
export function ChangePreview({ draft, isDirty, isSaving, onKeep }: ChangePreviewProps) {
  const { t } = useTranslation();
  const preview = useProfilePreview(draft);

  return (
    <section
      aria-live="polite"
      className="flex flex-col gap-3 rounded-[22px] border-[10px] border-frame bg-quilt px-4 pt-3.5 pb-4"
    >
      <div className="flex flex-col gap-1">
        <h2 className="m-0 font-display text-[21px] font-extrabold">
          {preview.hasChanges ? t("profile.preview.title") : t("profile.preview.titleSame")}
        </h2>
        <p className="m-0 text-[15px] leading-snug text-mist">
          {preview.hasChanges ? t("profile.preview.sub") : t("profile.preview.subSame")}
        </p>
      </div>

      {!preview.hasGoal && (
        <p className="m-0 font-semibold text-gold">{t("profile.preview.needsGoal")}</p>
      )}
      {preview.error && (
        <p role="alert" className="m-0 font-semibold text-salmon">
          {getErrorMessage(preview.error, t("common.unknownError"))}
        </p>
      )}
      {preview.isLoading && <p className="m-0 text-mist">{t("common.loading")}</p>}

      {preview.hasChanges && (
        <div className="flex flex-wrap gap-2 text-sm font-bold">
          <span className="rounded-lg bg-sky px-[11px] py-1.5 text-ink">
            {t("profile.preview.added", { count: preview.added })}
          </span>
          <span className="rounded-lg bg-salmon px-[11px] py-1.5 text-ink">
            {t("profile.preview.removed", { count: preview.removed })}
          </span>
          <span className="rounded-lg bg-mint px-[11px] py-1.5 text-forest">
            {t("profile.preview.finishedStay", { count: preview.finishedStay })}
          </span>
          {preview.hoursLeft > 0 && (
            <HoursNote className="rounded-lg border-2 border-gold/50 px-2.5 py-1 font-bold text-gold">
              {t("profile.preview.hoursAfter", { count: preview.hoursLeft })}
            </HoursNote>
          )}
        </div>
      )}

      {preview.rows.map((row) => (
        <div
          key={row.stage.number}
          className="flex flex-col gap-3.5 border-t-2 border-dashed border-cream/15 pt-2"
        >
          <span className="text-[13px] font-bold text-mist">
            {t("common.stage", { number: row.stage.number, name: row.stage.name })}
          </span>
          <ul className="m-0 flex list-none flex-wrap gap-x-2 gap-y-4 p-0">
            {row.tiles.map((tile) => (
              <PreviewTile key={tile.module.skill.id} tile={tile} />
            ))}
          </ul>
        </div>
      ))}

      {preview.savedChecks > 0 && (
        <p className="m-0 text-sm leading-snug text-mist">
          {t("profile.preview.savedChecks", { count: preview.savedChecks })}
        </p>
      )}

      {isDirty && (
        <div className="flex flex-wrap gap-2.5">
          {/* Not while the preview above is still the one of an older draft. */}
          <Button
            type="submit"
            size="lg"
            className="flex-[1_1_260px]"
            disabled={isSaving || !preview.isCurrent}
            aria-busy={!preview.isCurrent}
          >
            {isSaving
              ? t("common.saving")
              : preview.hasChanges
                ? t("profile.preview.apply")
                : t("profile.preview.save")}
          </Button>
          <Button variant="outline" size="lg" onClick={onKeep} disabled={isSaving}>
            {t("profile.preview.keep")}
          </Button>
        </div>
      )}
    </section>
  );
}

function PreviewTile({ tile }: { tile: ChangeTile }) {
  const { t } = useTranslation();
  const { module, kind } = tile;
  const isOut = kind === "out";

  return (
    <li className="flex w-[84px] flex-col items-center gap-1.5">
      <span
        className={cn(
          "relative block size-16 rounded-[3px]",
          kind === "new" && "outline-2 outline-offset-[5px] outline-sky outline-dashed",
        )}
      >
        <QuiltBlock
          name={module.skill.name}
          size={64}
          rounds={module.checksTotal}
          sewn={module.checksDone}
          mode={module.status === "done" ? "done" : module.checksDone > 0 ? "doing" : "full"}
          className={cn(isOut && "opacity-40")}
        />
        {isOut && (
          <svg
            viewBox="0 0 64 64"
            aria-hidden="true"
            className="absolute inset-0 size-16 text-coral"
          >
            <path
              d="M8 8L56 56M56 8L8 56"
              stroke="currentColor"
              strokeWidth="5"
              strokeLinecap="round"
              strokeDasharray="9 8"
            />
          </svg>
        )}
        {kind !== "stays" && (
          <span className="absolute -inset-x-2.5 -top-3 flex justify-center">
            <span
              className={cn(
                "rounded-[5px] px-[7px] py-1 text-[13px] leading-none font-bold whitespace-nowrap",
                TAG[kind],
              )}
            >
              {t(`profile.preview.tag.${kind}`)}
            </span>
          </span>
        )}
      </span>
      <span
        className={cn(
          "text-center text-[13px] leading-tight font-semibold",
          isOut && "text-mist line-through",
        )}
      >
        {module.skill.name}
      </span>
    </li>
  );
}
