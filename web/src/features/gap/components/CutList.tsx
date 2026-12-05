import { useState } from "react";
import { X } from "lucide-react";
import { useTranslation } from "react-i18next";

import { QuiltBlock } from "@/components/QuiltBlock";
import { SizeBar } from "@/components/SizeBar";
import { Button } from "@/components/ui/button";
import type { Skill } from "@/types/api";

import type { CutList as CutListModel } from "../utils/cutList";

type CutListProps = {
  cutList: CutListModel;
  onRemove: (skillId: number) => void;
  /** Puts a removed skill of the gap back on the list. */
  onRestore: (skillId: number) => void;
};

/**
 * The skills to learn, one column per stage, each on a paper card with the
 * reason and the hours Go gives. A removed skill leaves a slot in its place
 * that says what it saves and brings it back.
 */
export function CutList({ cutList, onRemove, onRestore }: CutListProps) {
  const { t } = useTranslation();
  // The skill whose card and slot just swapped. Its new button takes the
  // focus, so the keyboard stays where the learner was.
  const [swappedId, setSwappedId] = useState<number | null>(null);

  const remove = (skillId: number) => {
    setSwappedId(skillId);
    onRemove(skillId);
  };
  const restore = (skillId: number) => {
    setSwappedId(skillId);
    onRestore(skillId);
  };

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
            {column.cards.map((card) =>
              card.isRemoved ? (
                <LeftOutSlot
                  key={card.skill.id}
                  skill={card.skill}
                  hours={card.hours}
                  takesFocus={swappedId === card.skill.id}
                  onRestore={() => restore(card.skill.id)}
                />
              ) : (
                <PaperCard
                  key={card.skill.id}
                  skill={card.skill}
                  note={card.why}
                  hours={card.hours}
                  takesFocus={swappedId === card.skill.id}
                  onRemove={() => remove(card.skill.id)}
                />
              ),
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
  /** Rough hours to learn the skill. A skill the learner added has none until the path is built. */
  hours?: number;
  /** Put the keyboard focus on the remove button when the card appears. */
  takesFocus?: boolean;
  onRemove: () => void;
};

function PaperCard({ skill, note, hours, takesFocus = false, onRemove }: PaperCardProps) {
  const { t } = useTranslation();

  return (
    <div className="flex min-h-[84px] animate-drop items-center gap-3.5 rounded-[10px] bg-cream py-3 ps-[15px] pe-2.5 text-ink shadow-lg outline-2 -outline-offset-[6px] outline-ink/30 outline-dashed">
      <QuiltBlock name={skill.name} size={52} />
      <span className="flex min-w-0 flex-1 flex-col gap-0.5">
        <span className="text-[17px] leading-tight font-bold">{skill.name}</span>
        <span className="text-sm leading-snug text-slate">{note}</span>
        <span className="mt-1 flex flex-wrap items-center gap-x-2 gap-y-1 text-[13px] text-ink/80">
          {hours === undefined ? (
            <>
              <span
                aria-hidden="true"
                className="h-1.5 w-[104px] rounded-[3px] border-[1.5px] border-dashed border-ink/45"
              />
              {t("gap.cut.notEstimated")}
            </>
          ) : (
            <>
              <SizeBar hours={hours} tone="ink" onCream />
              {t("common.hours", { count: hours })}
            </>
          )}
        </span>
      </span>
      <Button
        variant="ink-outline"
        size="icon"
        className="rounded-[10px] border-ink/20"
        autoFocus={takesFocus}
        onClick={onRemove}
        aria-label={t("gap.cut.remove", { skill: skill.name })}
      >
        <X className="size-3.5" strokeWidth={3} />
      </Button>
    </div>
  );
}

type LeftOutSlotProps = {
  skill: Skill;
  /** Rough hours the list is shorter by without this skill. */
  hours: number;
  /** Put the keyboard focus on "Bring back" when the slot appears. */
  takesFocus: boolean;
  onRestore: () => void;
};

/** The place of a skill the learner left out: what that saves, and a way back. */
function LeftOutSlot({ skill, hours, takesFocus, onRestore }: LeftOutSlotProps) {
  const { t } = useTranslation();

  return (
    <div className="flex min-h-[60px] items-center gap-3 rounded-[10px] border-2 border-dashed border-cream/35 py-2 ps-[15px] pe-2">
      <span className="flex min-w-0 flex-1 flex-col">
        <span className="text-sm font-bold">{t("gap.cut.leftOut", { skill: skill.name })}</span>
        <span className="text-[13px] font-semibold text-mint">
          {t("gap.cut.saves", { count: hours })}
        </span>
      </span>
      <Button
        variant="link"
        className="px-2 text-sm text-gold"
        autoFocus={takesFocus}
        onClick={onRestore}
        aria-label={t("gap.cut.bringBackSkill", { skill: skill.name })}
      >
        {t("gap.cut.bringBack")}
      </Button>
    </div>
  );
}
