import { Plus } from "lucide-react";
import { useTranslation } from "react-i18next";

import type { PathModule } from "@/types/api";

import { useStartModule } from "../hooks/useStartModule";
import { usePathStore } from "../stores/usePathStore";
import { stateOf, toStageRows } from "../utils/moduleState";
import type { TileTag } from "./ModuleTag";
import { QuiltTile } from "./QuiltTile";

type QuiltProps = {
  modules: PathModule[];
  /** Modules that came in with the last change of the profile. */
  newModuleIds: number[];
};

/**
 * The learning path, drawn as a quilt: one row per stage, one block per
 * module. Each block shows its place in the order, its status and its checks.
 */
export function Quilt({ modules, newModuleIds }: QuiltProps) {
  const { t } = useTranslation();
  const filter = usePathStore((s) => s.filter);
  const unlockedIds = usePathStore((s) => s.unlockedIds);
  const openModule = usePathStore((s) => s.openModule);
  const openAddSkill = usePathStore((s) => s.openAddSkill);
  const { startModule, isPending } = useStartModule();
  const rows = toStageRows(modules);

  const tagOf = (module: PathModule): TileTag | null => {
    if (newModuleIds.includes(module.skill.id)) return "new";
    if (module.ready && unlockedIds.includes(module.skill.id)) return "nowReady";
    if (module.source === "coach") return "coach";
    if (module.source === "added") return "added";
    return null;
  };

  return (
    <section
      aria-label={t("path.quiltLabel")}
      className="quilt-frame min-w-0 flex-[1_1_640px] rounded-[22px] border-[10px] border-frame bg-quilt lg:max-w-[872px]"
    >
      {rows.map((row, index) => (
        <div
          key={row.stage.number}
          className="flex gap-4 border-dashed border-cream/15 p-4 not-first:border-t-2 max-sm:flex-col"
        >
          <div className="flex w-[104px] shrink-0 flex-col justify-center gap-1.5 border-dashed border-cream/20 pe-2 sm:border-e-2">
            <span className="flex size-[30px] items-center justify-center rounded-full border-2 border-cream text-[15px] font-bold">
              {row.stage.number}
            </span>
            <span className="font-display text-base leading-tight font-semibold">
              {row.stage.name}
            </span>
            <span className="text-[13px] leading-snug text-mist">
              {t(`path.stageNotes.${row.stage.number}`, { defaultValue: "" })}
            </span>
          </div>

          <ul className="m-0 flex min-w-0 flex-1 list-none flex-wrap gap-x-3 gap-y-5 p-0 pt-3">
            {row.tiles.map(({ module, order }) => (
              <QuiltTile
                key={module.skill.id}
                module={module}
                order={order}
                tag={tagOf(module)}
                dimmed={filter !== null && stateOf(module) !== filter}
                isStarting={isPending}
                onOpen={() => openModule(module.skill.id)}
                onStart={() =>
                  startModule(module.skill.id, { onSuccess: () => openModule(module.skill.id) })
                }
              />
            ))}
            {index === rows.length - 1 && (
              <li className="flex w-[128px] flex-col items-center gap-1.5">
                <button
                  type="button"
                  onClick={openAddSkill}
                  className="flex size-[104px] flex-col items-center justify-center gap-2 rounded-lg border-2 border-dashed border-cream/45 hover:bg-cream/10"
                >
                  <Plus className="size-[30px] text-gold" strokeWidth={2.4} />
                  <span className="text-[15px] font-bold">{t("path.addSkill")}</span>
                </button>
                <span className="text-[13px] text-mist">{t("path.addSkillHint")}</span>
              </li>
            )}
          </ul>
        </div>
      ))}
    </section>
  );
}
