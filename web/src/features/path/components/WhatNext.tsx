import type { ReactNode } from "react";
import { Flag, Plus } from "lucide-react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";

import { ROUTER_CONSTANTS } from "@/constants/routerConstants";

import { usePathStore } from "../stores/usePathStore";

const WAY =
  "flex min-h-[68px] w-full items-center gap-3 rounded-[14px] border-2 border-cream/25 bg-cream/6 p-3 text-start hover:bg-cream/12";

/**
 * What a learner can do after the path is finished. Both ways lead to
 * something that already exists: the skill list, and the goal in Profile.
 */
export function WhatNext() {
  const { t } = useTranslation();
  const openAddSkill = usePathStore((s) => s.openAddSkill);

  return (
    <div className="flex animate-fade flex-col gap-3 rounded-[18px] border-2 border-dashed border-gold/45 bg-quilt p-[18px]">
      <h2 className="m-0 font-display text-lg font-semibold">{t("path.done.next.title")}</h2>

      <button type="button" onClick={openAddSkill} className={WAY}>
        <WayText
          icon={<Plus className="size-[22px]" strokeWidth={2.8} />}
          title={t("path.done.next.addSkill")}
          hint={t("path.done.next.addSkillHint")}
        />
      </button>
      <Link to={ROUTER_CONSTANTS.PROFILE.HOME} className={WAY}>
        <WayText
          icon={<Flag className="size-5" strokeWidth={2.6} />}
          title={t("path.done.next.newGoal")}
          hint={t("path.done.next.newGoalHint")}
        />
      </Link>

      <p className="m-0 text-sm leading-snug text-mist">{t("path.done.next.lookBack")}</p>
    </div>
  );
}

function WayText({ icon, title, hint }: { icon: ReactNode; title: string; hint: string }) {
  return (
    <>
      <span
        aria-hidden="true"
        className="flex size-10 shrink-0 items-center justify-center rounded-full bg-gold text-ink"
      >
        {icon}
      </span>
      <span className="flex flex-col">
        <b className="text-base">{title}</b>
        <span className="text-[13px] leading-snug text-mist">{hint}</span>
      </span>
    </>
  );
}
