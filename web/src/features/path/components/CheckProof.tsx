import { useEffect, useId, useRef, useState } from "react";
import { Link as LinkIcon } from "lucide-react";
import { useTranslation } from "react-i18next";

import { Button } from "@/components/ui/button";

import type { Check } from "../api/types";
import type { ProofChange } from "../hooks/useProofForm";
import { ProofForm } from "./ProofForm";
import { ProofLink } from "./ProofLink";

type CheckProofProps = {
  skillId: number;
  check: Check;
  /** The form for the link of this check is open. */
  isOpen: boolean;
  onOpenChange: (open: boolean) => void;
};

/**
 * The link of one check, under its words: a quiet "Add a link" until the
 * learner adds one, then the address and "Change". The link is the learner's
 * own note. It is never asked for, and ticking does not depend on it.
 */
export function CheckProof({ skillId, check, isOpen, onOpenChange }: CheckProofProps) {
  const { t } = useTranslation();
  /** What the last form did, said once to a screen reader. */
  const [lastChange, setLastChange] = useState<ProofChange | null>(null);
  const formId = useId();
  const buttonRef = useRef<HTMLButtonElement>(null);
  const focusButtonOnClose = useRef(false);
  const hasLink = check.link !== null;

  // The form is gone, so the focus goes back to the button that opened it.
  // "Add a link" and "Change" are one button, so it is still there after a save.
  useEffect(() => {
    if (isOpen || !focusButtonOnClose.current) return;
    focusButtonOnClose.current = false;
    buttonRef.current?.focus();
  }, [isOpen]);

  const close = (change: ProofChange | null) => {
    focusButtonOnClose.current = true;
    setLastChange(change);
    onOpenChange(false);
  };
  const toggle = () => {
    if (isOpen) return close(null);
    setLastChange(null);
    onOpenChange(true);
  };

  return (
    <>
      <div className="flex min-w-0 items-center gap-x-3 ps-12 pe-3.5 pb-2">
        {check.link !== null && <ProofLink url={check.link} />}
        <Button
          ref={buttonRef}
          variant="link"
          aria-label={t(hasLink ? "path.proof.changeFor" : "path.proof.addFor", {
            check: check.text,
          })}
          aria-expanded={isOpen}
          aria-controls={formId}
          onClick={toggle}
          className="-my-[11px] h-11 shrink-0 gap-1.5 px-0.5 text-sm font-semibold text-mist hover:text-cream"
        >
          {!hasLink && <LinkIcon aria-hidden="true" className="size-[15px]" strokeWidth={2.6} />}
          {t(hasLink ? "path.proof.change" : "path.proof.add")}
        </Button>
      </div>

      {isOpen && (
        <ProofForm
          id={formId}
          skillId={skillId}
          check={check.number}
          link={check.link}
          onDone={close}
          onCancel={() => close(null)}
        />
      )}

      <p role="status" className="sr-only">
        {lastChange && t(`path.proof.${lastChange}`)}
      </p>
    </>
  );
}
