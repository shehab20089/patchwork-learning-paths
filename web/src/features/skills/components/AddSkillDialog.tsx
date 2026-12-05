import { useState } from "react";
import { X } from "lucide-react";
import { useTranslation } from "react-i18next";

import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogClose,
  DialogContent,
  DialogDescription,
  DialogTitle,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import type { Skill } from "@/types/api";
import { getErrorMessage } from "@/utils/getErrorMessage";

import { useSkillSearch } from "../hooks/useSkillSearch";

type AddSkillDialogProps = {
  open: boolean;
  onClose: () => void;
  onPick: (skill: Skill) => void;
  /** Skills that are picked already and are not offered again. */
  excludeIds?: number[];
  /** Replaces the default title "Add a skill". */
  title?: string;
};

/** A sheet of paper to look a skill up in the skill graph and pick it. */
export function AddSkillDialog({
  open,
  onClose,
  onPick,
  excludeIds = [],
  title,
}: AddSkillDialogProps) {
  const { t } = useTranslation();

  return (
    <Dialog open={open} onOpenChange={(isOpen) => !isOpen && onClose()}>
      <DialogContent className="flex max-w-[560px] flex-col gap-3 rounded-[20px] bg-cream p-[22px] text-ink sm:mt-10">
        <div className="flex items-center justify-between gap-3">
          <DialogTitle className="text-[23px]">{title ?? t("skills.addTitle")}</DialogTitle>
          <DialogClose asChild>
            <Button variant="ink-outline" size="icon" aria-label={t("common.close")}>
              <X className="size-4" strokeWidth={3} />
            </Button>
          </DialogClose>
        </div>
        <DialogDescription className="text-sm text-slate">{t("skills.addHint")}</DialogDescription>
        {/* The search box lives in its own component, so it starts empty every time the dialog opens. */}
        <SkillSearch excludeIds={excludeIds} onPick={onPick} />
      </DialogContent>
    </Dialog>
  );
}

function SkillSearch({
  excludeIds,
  onPick,
}: {
  excludeIds: number[];
  onPick: (skill: Skill) => void;
}) {
  const { t } = useTranslation();
  const [search, setSearch] = useState("");
  const { matches, isLoading, error } = useSkillSearch(search, excludeIds);

  return (
    <>
      <Input
        autoFocus
        value={search}
        onChange={(event) => setSearch(event.target.value)}
        placeholder={t("skills.searchPlaceholder")}
        aria-label={t("skills.searchPlaceholder")}
        className="h-12 rounded-xl border-2 border-ink bg-white px-4 text-base text-ink placeholder:text-slate md:text-base dark:bg-white"
      />
      <span className="text-[13px] font-bold text-slate">
        {search.trim() ? t("skills.matches") : t("skills.suggestions")}
      </span>

      {isLoading && <span className="text-sm text-slate">{t("common.loading")}</span>}
      {error && (
        <span role="alert" className="text-sm font-semibold text-brick">
          {getErrorMessage(error, t("common.unknownError"))}
        </span>
      )}
      {!isLoading && !error && matches.length === 0 && (
        <span className="text-sm text-slate">{t("skills.noMatch")}</span>
      )}

      <ul className="m-0 flex list-none flex-col gap-2 p-0">
        {matches.map((skill) => (
          <li key={skill.id}>
            <button
              type="button"
              onClick={() => onPick(skill)}
              className="flex min-h-[46px] w-full items-center justify-between gap-3 rounded-[11px] border-2 border-ink/15 bg-white px-[15px] py-1.5 text-start text-ink hover:border-ink/60"
            >
              <span className="font-bold">{skill.name}</span>
              {skill.parent && (
                <span className="text-[13px] text-slate">
                  {t("skills.under", { parent: skill.parent.name })}
                </span>
              )}
            </button>
          </li>
        ))}
      </ul>
    </>
  );
}
