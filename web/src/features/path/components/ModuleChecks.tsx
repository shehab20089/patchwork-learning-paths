import { useState } from "react";
import { useTranslation } from "react-i18next";

import { cn } from "@/lib/utils";

import type { ModuleDetail } from "../api/types";
import { useSetCheck } from "../hooks/useSetCheck";
import { CheckProof } from "./CheckProof";

type ModuleChecksProps = {
  module: ModuleDetail;
  /** The checks cannot be ticked right now, for example while the module is being marked done. */
  disabled: boolean;
};

/** The "done when" list of a module: each check with its tick and, if the learner added one, a link. */
export function ModuleChecks({ module, disabled }: ModuleChecksProps) {
  const { t } = useTranslation();
  const skillId = module.skill.id;
  const { setCheck, isPending: isTicking } = useSetCheck(skillId);
  /** The number of the check whose link form is open. One form at a time. */
  const [openProof, setOpenProof] = useState<number | null>(null);

  const changeOpenProof = (check: number, open: boolean) => {
    // Closing a form that is not the open one changes nothing.
    setOpenProof((current) => (open ? check : current === check ? null : current));
  };

  return (
    <div className="flex flex-col gap-[7px]">
      <h3 className="m-0 text-[15px] font-bold text-gold">{t("module.doneWhen")}</h3>
      {module.checks.map((check) => (
        <div
          key={check.number}
          className={cn(
            "rounded-[11px] border-2",
            check.ticked ? "border-mint/60 bg-mint/15" : "border-cream/20 bg-cream/7",
          )}
        >
          <label className="flex min-h-11 cursor-pointer items-center gap-[13px] px-3.5 py-1.5">
            <input
              type="checkbox"
              checked={check.ticked}
              disabled={isTicking || disabled}
              onChange={(event) => setCheck(check.number, event.target.checked)}
              className="size-[21px] shrink-0 accent-mint"
            />
            <span className="text-base">{check.text}</span>
          </label>
          <CheckProof
            skillId={skillId}
            check={check}
            isOpen={openProof === check.number}
            onOpenChange={(open) => changeOpenProof(check.number, open)}
          />
        </div>
      ))}
    </div>
  );
}
