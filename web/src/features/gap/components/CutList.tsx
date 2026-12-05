import { X } from "lucide-react";
import { useTranslation } from "react-i18next";

import { HoursNote } from "@/components/HoursNote";
import { QuiltBlock } from "@/components/QuiltBlock";
import { Button } from "@/components/ui/button";
import type { Skill } from "@/types/api";

import type { CutList as CutListModel } from "../utils/cutList";

type CutListProps = {
  cutList: CutListModel;
  onRemove: (skillId: number) => void;
};

/** The skills to learn, one column per stage, each on a paper card with the reason Go gives. */
export function CutList({ cutList, onRemove }: CutListProps) {
  const { t } = useTranslation();

  return (
    <>
      <div className="grid items-start gap-[18px] md:grid-cols-3">
        {cutList.columns.map((column) => (
          <section
            key={column.stage.number}
            className="flex flex-col gap-3 rounded-[18px] bg-panel p-3.5"
          >
            <h2 className="m-0 flex items-center gap-2.5 font-display text-lg font-semibold">
              <span className="flex size-7 items-center justify-center rounded-full border-2 border-cream font-sans text-sm font-bold">
                {column.stage.number}
              </span>
              {column.stage.name}
            </h2>
            {column.cards.map((card) => (
              <PaperCard
                key={card.skill.id}
                skill={card.skill}
                note={card.why}
                hours={card.hours}
                onRemove={() => onRemove(card.skill.id)}
              />
            ))}
            {column.cards.length === 0 && (
              <p className="m-0 px-0.5 py-1.5 text-sm text-mist">{t("gap.cut.emptyStage")}</p>
            )}
          </section>
        ))}
      </div>

      {cutList.added.length > 0 && (
        <section className="flex flex-col gap-3 rounded-[18px] bg-panel p-3.5">
          <h2 className="m-0 font-display text-lg font-semibold">{t("gap.cut.addedTitle")}</h2>
          <div className="grid gap-3 md:grid-cols-3">
            {cutList.added.map((skill) => (
              <PaperCard
                key={skill.id}
                skill={skill}
                note={t("gap.cut.addedNote")}
                onRemove={() => onRemove(skill.id)}
              />
            ))}
          </div>
        </section>
      )}
    </>
  );
}

type PaperCardProps = {
  skill: Skill;
  note: string;
  /** Rough hours to learn the skill. Go gives them for the skills of the gap. */
  hours?: number;
  onRemove: () => void;
};

function PaperCard({ skill, note, hours, onRemove }: PaperCardProps) {
  const { t } = useTranslation();

  return (
    <div className="flex min-h-[84px] animate-drop items-center gap-3.5 rounded-[10px] bg-cream py-3 ps-[15px] pe-2.5 text-ink shadow-lg outline-2 -outline-offset-[6px] outline-ink/30 outline-dashed">
      <QuiltBlock name={skill.name} size={52} />
      <span className="flex min-w-0 flex-1 flex-col gap-0.5">
        <span className="text-[17px] leading-tight font-bold">{skill.name}</span>
        <span className="text-sm leading-snug text-slate">{note}</span>
        {hours !== undefined && (
          <HoursNote className="self-start text-[13px] text-ink/70">
            {t("common.hours", { count: hours })}
          </HoursNote>
        )}
      </span>
      <Button
        variant="ink-outline"
        size="icon"
        className="rounded-[10px] border-ink/20"
        onClick={onRemove}
        aria-label={t("gap.cut.remove", { skill: skill.name })}
      >
        <X className="size-3.5" strokeWidth={3} />
      </Button>
    </div>
  );
}
