import { useTranslation } from "react-i18next";

import { QuiltBlock } from "@/components/QuiltBlock";

import type { NextStep } from "../api/types";
import { usePathStore } from "../stores/usePathStore";
import { hoursLabel } from "../utils/moduleHours";
import { stateOf } from "../utils/moduleState";

/**
 * What comes next on the path, and why. `steps` is what Go suggests to do
 * now, best first.
 */
export function NextUp({ steps }: { steps: NextStep[] }) {
  const { t } = useTranslation();
  const openModule = usePathStore((s) => s.openModule);

  return (
    <div className="flex flex-col gap-2.5 rounded-[18px] border-2 border-dashed border-gold/45 bg-quilt p-[18px]">
      <h2 className="m-0 font-display text-lg font-semibold">{t("path.next.title")}</h2>

      {steps.length === 0 && (
        <p className="m-0 text-sm leading-snug text-mist">{t("path.next.none")}</p>
      )}

      <ul className="m-0 flex list-none flex-col gap-2 p-0">
        {steps.map(({ module, because }) => (
          <li key={module.skill.id}>
            <button
              type="button"
              onClick={() => openModule(module.skill.id)}
              className="flex w-full items-center gap-3 rounded-xl bg-cream/7 p-2 text-start hover:bg-cream/12"
            >
              <QuiltBlock
                name={module.skill.name}
                size={44}
                rounds={module.checksTotal}
                sewn={module.checksDone}
                mode={stateOf(module)}
                showGlyph={false}
              />
              <span className="flex min-w-0 flex-col">
                <span className="truncate font-bold">{module.skill.name}</span>
                <span className="text-[13px] leading-snug text-mist">
                  {t("path.next.line", {
                    because: t(`path.next.because.${because}`, {
                      done: module.checksDone,
                      total: module.checksTotal,
                    }),
                    hours: hoursLabel(t, module),
                  })}
                </span>
              </span>
            </button>
          </li>
        ))}
      </ul>
    </div>
  );
}
