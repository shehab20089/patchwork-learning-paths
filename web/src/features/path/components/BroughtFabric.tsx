import { useTranslation } from "react-i18next";

import { QuiltBlock } from "@/components/QuiltBlock";
import type { KnownSkill } from "@/features/profile";

/** The skills the learner already has. The coach explains new modules with them. */
export function BroughtFabric({ skills }: { skills: KnownSkill[] }) {
  const { t } = useTranslation();

  return (
    <div className="flex flex-col gap-3 rounded-[18px] border-2 border-dashed border-cream/20 bg-quilt p-[18px]">
      <div className="flex flex-col gap-1">
        <h2 className="m-0 font-display text-lg font-semibold">{t("path.brought.title")}</h2>
        <p className="m-0 text-sm leading-snug text-mist">
          {skills.length > 0 ? t("path.brought.hint") : t("path.brought.empty")}
        </p>
      </div>
      <ul className="m-0 grid list-none grid-cols-3 gap-x-2 gap-y-3 p-0">
        {skills.map(({ skill }) => (
          <li key={skill.id} className="flex flex-col items-center gap-1.5">
            <QuiltBlock name={skill.name} size={52} fabric="linen" />
            <span className="text-center text-[13px] leading-tight font-semibold">
              {skill.name}
            </span>
          </li>
        ))}
      </ul>
    </div>
  );
}
