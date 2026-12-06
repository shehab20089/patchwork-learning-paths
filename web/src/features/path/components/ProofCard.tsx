import { useId, useState } from "react";
import { useTranslation } from "react-i18next";

import { Button } from "@/components/ui/button";

import type { Proof } from "../api/types";
import { PROOF_FOLD_AT, toProofGroups } from "../utils/proofLink";
import { ProofLink } from "./ProofLink";

type ProofCardProps = {
  /** The checks the learner put a link on, in the order of the path. */
  proof: Proof[];
};

/**
 * "Your proof" on the finished path: every link the learner added to a
 * check, by module. Without links there is no card at all.
 */
export function ProofCard({ proof }: ProofCardProps) {
  const { t } = useTranslation();
  const [showsAll, setShowsAll] = useState(false);
  const titleId = useId();
  const listId = useId();

  if (proof.length === 0) return null;

  const canFold = proof.length > PROOF_FOLD_AT;
  const groups = toProofGroups(proof, canFold && !showsAll ? PROOF_FOLD_AT : undefined);

  return (
    <section
      aria-labelledby={titleId}
      className="flex animate-fade flex-col gap-3.5 rounded-[18px] border-2 border-dashed border-cream/20 bg-quilt p-[18px] max-sm:px-3.5 max-sm:py-4"
    >
      <div className="flex flex-col gap-0.5">
        <h2 id={titleId} className="m-0 font-display text-lg font-semibold">
          {t("path.proof.title")}
        </h2>
        <p className="m-0 text-sm text-mist">{t("path.proof.sub", { count: proof.length })}</p>
      </div>

      <div id={listId} className="flex flex-col gap-4">
        {groups.map((group) => (
          <div key={group.moduleId} className="flex flex-col gap-1.5">
            <h3 className="m-0 text-[15px] font-bold">{group.moduleName}</h3>
            <ul className="m-0 flex list-none flex-col gap-2.5 border-s-[3px] border-dashed border-cream/20 p-0 ps-3.5">
              {group.items.map((item) => (
                <li key={item.check} className="flex max-w-full min-w-0 flex-col items-start">
                  <span className="text-sm leading-[19px] text-mist">{item.text}</span>
                  <ProofLink url={item.url} className="max-w-full" />
                </li>
              ))}
            </ul>
          </div>
        ))}
      </div>

      {canFold && (
        <Button
          variant="outline"
          className="self-start"
          aria-expanded={showsAll}
          aria-controls={listId}
          onClick={() => setShowsAll((shown) => !shown)}
        >
          {showsAll ? t("path.proof.showFewer") : t("path.proof.showAll", { count: proof.length })}
        </Button>
      )}
    </section>
  );
}
