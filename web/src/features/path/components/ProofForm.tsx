import { useEffect, useId, type KeyboardEvent } from "react";
import { useTranslation } from "react-i18next";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { OWN_ESCAPE } from "@/utils/ownEscape";

import { useProofForm, type ProofChange } from "../hooks/useProofForm";
import { MAX_LINK_LENGTH } from "../utils/proofLink";

type ProofFormProps = {
  /** The id the button that opens the form points at. */
  id: string;
  skillId: number;
  /** The number of the check the link belongs to. */
  check: number;
  /** The saved link. Null while the check has none. */
  link: string | null;
  onDone: (change: ProofChange) => void;
  onCancel: () => void;
};

/** The link of one check: paste an address, change it or take it away. */
export function ProofForm({ id, skillId, check, link, onDone, onCancel }: ProofFormProps) {
  const { t } = useTranslation();
  const { form, field, onSubmit, remove, isSaving, isRemoving, isBusy, errorKey, isInvalid } =
    useProofForm({ skillId, check, link, onDone });
  const inputId = useId();
  const errorId = useId();
  const helpId = useId();
  const hasLink = link !== null;

  // Opening the form puts the cursor in the field.
  useEffect(() => {
    form.setFocus("url");
  }, [form]);

  const closeOnEscape = (event: KeyboardEvent<HTMLFormElement>) => {
    if (event.key === "Escape" && !isBusy) onCancel();
  };

  return (
    // The form sits in the window of a module. Escape closes only the form.
    <form
      {...OWN_ESCAPE}
      id={id}
      noValidate
      aria-busy={isBusy}
      onSubmit={onSubmit}
      onKeyDown={closeOnEscape}
      className="flex flex-col gap-2 ps-12 pe-3.5 pb-3 motion-safe:animate-fade"
    >
      <label htmlFor={inputId} className="text-sm font-semibold text-mist">
        {t("path.proof.label")}
      </label>
      <div className="flex flex-wrap items-center gap-2">
        {/* No longest length: a pasted address is never cut without a word. */}
        <Input
          {...field}
          id={inputId}
          type="text"
          inputMode="url"
          autoComplete="off"
          spellCheck={false}
          placeholder={t("path.proof.placeholder")}
          readOnly={isBusy}
          aria-invalid={isInvalid ? true : undefined}
          aria-describedby={errorKey ? errorId : helpId}
          className="h-11 min-w-0 flex-[1_1_220px] rounded-xl border-2 border-cream/25 bg-well px-3.5 text-base text-cream placeholder:text-mist/60 aria-invalid:border-salmon md:text-base dark:bg-well"
        />
        <Button type="submit" className="min-w-28" disabled={isBusy}>
          {isSaving ? t("common.saving") : t("path.proof.save")}
        </Button>
        <Button variant="outline" disabled={isBusy} onClick={onCancel}>
          {t("path.proof.cancel")}
        </Button>
      </div>

      {errorKey && (
        <p role="alert" id={errorId} className="m-0 text-sm font-semibold text-salmon">
          {t(errorKey, { max: MAX_LINK_LENGTH })}
        </p>
      )}

      {(!errorKey || hasLink) && (
        <div className="flex flex-wrap items-center justify-between gap-x-3">
          {!errorKey && (
            <p id={helpId} className="m-0 text-[13px] leading-[18px] text-mist">
              {t("path.proof.help")}
            </p>
          )}
          {hasLink && (
            <Button
              variant="link"
              className="-my-2.5 -ms-2.5 h-11 px-2 text-mist"
              disabled={isBusy}
              onClick={remove}
            >
              {isRemoving ? t("path.proof.removing") : t("path.proof.remove")}
            </Button>
          )}
        </div>
      )}
    </form>
  );
}
