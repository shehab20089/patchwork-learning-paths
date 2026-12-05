import { useTranslation } from "react-i18next";

import { QuiltBlock } from "@/components/QuiltBlock";
import type { KnownSkill } from "@/features/profile";
import { PHONE_QUERY } from "@/constants/media";
import { useMediaQuery } from "@/hooks/useMediaQuery";
import { cn } from "@/lib/utils";
import type { PathModule } from "@/types/api";

import { usePathStore } from "../stores/usePathStore";
import { countBySource, edgeStripes } from "../utils/finishedPath";
import { toStageRows } from "../utils/moduleState";
import { GoldLine } from "./GoldLine";
import { ModuleTag } from "./ModuleTag";

type FinishedPathProps = {
  /** Every module of the path. All of them are done. */
  modules: PathModule[];
  /** The skills of the learner's profile, as it is now. */
  profileSkills: KnownSkill[];
  /** Play the entrance: the picture swings in and a gold line runs round it. */
  entrance: boolean;
  onEntranceEnd: () => void;
};

/** Where the three loops sit on the rod, from the start of the picture. */
const LOOPS = ["14%", "50%", "86%"];

/**
 * The finished path, hung up as one picture: the skills of the learner's
 * profile next to every module they learned, by stage. A module still opens
 * from its square.
 */
export function FinishedPath({
  modules,
  profileSkills,
  entrance,
  onEntranceEnd,
}: FinishedPathProps) {
  const { t, i18n } = useTranslation();
  const openModule = usePathStore((s) => s.openModule);
  const isPhone = useMediaQuery(PHONE_QUERY);
  // Three squares fit side by side on a phone at this size.
  const squareSize = isPhone ? 88 : 104;

  const counts = countBySource(modules);
  const summary = new Intl.ListFormat(i18n.language, { style: "short", type: "unit" }).format(
    [
      counts.goal > 0 && t("path.done.forGoal", { count: counts.goal }),
      counts.coach > 0 && t("path.done.coachPicks", { count: counts.coach }),
      counts.added > 0 && t("path.done.addedByYou", { count: counts.added }),
    ].filter((part) => part !== false),
  );

  return (
    <section
      aria-label={t("path.done.pictureLabel")}
      className={cn(
        "relative min-w-0 flex-[1_1_640px] origin-top pt-[22px] lg:max-w-[872px]",
        entrance && "animate-hang",
      )}
    >
      {/* The rod the picture hangs from, with a knob at each end and three loops. */}
      <span
        aria-hidden="true"
        className="absolute -inset-x-2 top-1 h-2.5 rounded-full bg-linear-to-b from-fabric-amber-l1 to-fabric-amber-d2 shadow-[0_4px_10px] shadow-black/40"
      />
      <span
        aria-hidden="true"
        className="absolute -start-[15px] top-px size-4 rounded-full bg-fabric-amber-d1 max-sm:-start-[11px]"
      />
      <span
        aria-hidden="true"
        className="absolute -end-[15px] top-px size-4 rounded-full bg-fabric-amber-d1 max-sm:-end-[11px]"
      />
      {LOOPS.map((place) => (
        <span
          key={place}
          aria-hidden="true"
          className="absolute top-0 -ms-[15px] h-7 w-[30px] rounded-t-md bg-frame inset-ring-2 inset-ring-cream/25"
          style={{ insetInlineStart: place }}
        />
      ))}

      {/* The striped edge has one stripe for each module. */}
      <div
        className="relative rounded-[20px] p-3 shadow-[0_20px_44px] shadow-black/45 max-sm:rounded-2xl max-sm:p-2"
        style={{ background: edgeStripes(modules.map((module) => module.skill.name)) }}
      >
        <div className="relative flex gap-4 rounded-[10px] bg-quilt px-[18px] py-5 max-sm:flex-col max-sm:gap-3.5 max-sm:px-2.5 max-sm:py-4">
          <GoldLine inset={7} runAfter={entrance ? 0.95 : undefined} onDone={onEntranceEnd} />

          {profileSkills.length > 0 && (
            <div className="flex shrink-0 flex-col gap-3.5 border-dashed border-cream/25 px-1 max-sm:border-b-[3px] max-sm:pb-4 sm:w-[196px] sm:border-e-[3px] sm:pe-3">
              <h2 className="m-0 font-display text-lg font-semibold">
                {t("path.done.profileSkills")}
              </h2>
              <ul className="m-0 grid list-none grid-cols-2 gap-x-2 gap-y-3 p-0 sm:grid-cols-1 sm:gap-y-3.5">
                {profileSkills.map(({ skill, level, years }) => (
                  <li key={skill.id} className="flex min-w-0 items-center gap-2.5">
                    <QuiltBlock name={skill.name} size={46} fabric="linen" />
                    <span className="flex min-w-0 flex-col">
                      <b className="truncate text-[15px] leading-[19px]">{skill.name}</b>
                      <span className="text-[13px] leading-[18px] text-mist">
                        {years > 0
                          ? t("path.done.skillLine", {
                              level: t(`profile.levels.${level}`),
                              years: t("profile.years", { count: years }),
                            })
                          : t(`profile.levels.${level}`)}
                      </span>
                    </span>
                  </li>
                ))}
              </ul>
            </div>
          )}

          <div className="flex min-w-0 flex-1 flex-col gap-3">
            <div className="flex flex-wrap items-baseline gap-x-3 gap-y-0.5 max-sm:px-1">
              <h2 className="m-0 font-display text-lg font-semibold">{t("path.done.learned")}</h2>
              <span className="text-sm text-mist">{summary}</span>
            </div>

            {toStageRows(modules).map((row) => (
              <div
                key={row.stage.number}
                className="flex gap-2.5 border-t-[3px] border-dashed border-cream/20 pt-3 max-sm:flex-col"
              >
                <div className="flex shrink-0 gap-1.5 max-sm:items-center max-sm:gap-2.5 max-sm:px-1 sm:h-[110px] sm:w-24 sm:flex-col sm:justify-center">
                  <span className="flex size-[30px] shrink-0 items-center justify-center rounded-full border-2 border-cream text-[15px] font-bold">
                    {row.stage.number}
                  </span>
                  <span className="font-display text-base leading-tight font-semibold">
                    {row.stage.name}
                  </span>
                </div>

                {/* The list is cut off at its end, a little past its start to leave room for the focus line. */}
                <ul className="m-0 -ms-2 flex min-w-0 flex-1 list-none flex-wrap content-start gap-y-3 overflow-x-clip p-0 ps-2">
                  {row.tiles.map(({ module }) => (
                    <li
                      key={module.skill.id}
                      className="relative flex flex-col items-center bg-quilt"
                      // The squares touch: each is as wide as its picture and its seam.
                      style={{ width: squareSize + 6 }}
                    >
                      <button
                        type="button"
                        onClick={() => openModule(module.skill.id)}
                        aria-label={t("path.openModule", {
                          skill: module.skill.name,
                          status: t("path.status.done"),
                        })}
                        className="relative mb-3 block rounded-xs bg-cream/45 p-[3px] transition-transform hover:-translate-y-[3px]"
                      >
                        <QuiltBlock
                          name={module.skill.name}
                          size={squareSize}
                          rounds={module.checksTotal}
                          mode="done"
                        />
                        {module.source === "coach" && <ModuleTag tag="coach" />}
                        {module.source === "added" && <ModuleTag tag="added" />}
                      </button>
                      <span className="px-[3px] text-center text-sm leading-[18px] font-bold">
                        {module.skill.name}
                      </span>
                      <span className="text-[13px] leading-[18px] text-mist">
                        {t("path.done.checks", { count: module.checksTotal })}
                      </span>
                      {/* Plain backing runs on from each square. The next square covers
                          it, so it shows only after the last square of a line. */}
                      <span
                        aria-hidden="true"
                        className="backing-stripes absolute start-full top-0 w-screen"
                        style={{ height: squareSize + 6 }}
                      />
                    </li>
                  ))}
                </ul>
              </div>
            ))}
          </div>
        </div>
      </div>
    </section>
  );
}
