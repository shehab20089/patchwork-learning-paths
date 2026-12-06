import { useEffect, useId, type KeyboardEvent } from "react";
import { useTranslation } from "react-i18next";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";

import { usePaceForm, type PaceChange } from "../hooks/usePaceForm";
import { MAX_HOURS_PER_WEEK } from "../validations/paceSchema";

type PaceFormProps = {
  /** The id the link that opens the form points at. */
  id: string;
  /** The saved hours a week. Null while the learner has no pace. */
  hoursPerWeek: number | null;
  onDone: (change: PaceChange) => void;
  onCancel: () => void;
};

/** The hours a learner can study each week: type them, change them or take them away. */
export function PaceForm({ id, hoursPerWeek, onDone, onCancel }: PaceFormProps) {
  const { t } = useTranslation();
  const { form, field, onSubmit, remove, isSaving, isRemoving, isBusy, errorKey, isInvalid } =
    usePaceForm({ hoursPerWeek, onDone });
  const inputId = useId();
  const errorId = useId();
  const helpId = useId();
  const hasPace = hoursPerWeek !== null;
  const max = MAX_HOURS_PER_WEEK;

  // Opening the form puts the cursor in the field.
  useEffect(() => {
    form.setFocus("hours");
  }, [form]);

  const closeOnEscape = (event: KeyboardEvent<HTMLFormElement>) => {
    if (event.key === "Escape" && !isBusy) onCancel();
  };

  return (
    <form
      id={id}
      noValidate
      aria-busy={isBusy}
      onSubmit={onSubmit}
      onKeyDown={closeOnEscape}
      className="mt-1 flex w-full max-w-[460px] flex-col gap-2 rounded-xl bg-cream/7 p-3 motion-safe:animate-fade"
    >
      <label htmlFor={inputId} className="text-sm font-semibold text-mist">
        {t("path.pace.label")}
      </label>
      <div className="flex flex-wrap items-center gap-2">
        {/* Text and not a number field: no spinner, no "e", no change on the wheel. */}
        <Input
          {...field}
          id={inputId}
          type="text"
          inputMode="numeric"
          autoComplete="off"
          maxLength={3}
          readOnly={isBusy}
          aria-invalid={isInvalid ? true : undefined}
          aria-describedby={errorKey ? errorId : helpId}
          className="h-11 w-24 rounded-xl border-2 border-cream/25 bg-cream px-3.5 text-base text-ink aria-invalid:border-salmon md:text-base dark:bg-cream"
        />
        <Button type="submit" className="min-w-24" disabled={isBusy}>
          {isSaving ? t("common.saving") : t("path.pace.save")}
        </Button>
        <Button variant="outline" disabled={isBusy} onClick={onCancel}>
          {t("path.pace.cancel")}
        </Button>
      </div>

      {errorKey && (
        <p role="alert" id={errorId} className="m-0 text-sm font-semibold text-salmon">
          {t(errorKey, { max })}
        </p>
      )}

      {(!errorKey || hasPace) && (
        <div className="flex flex-wrap items-center justify-between gap-x-3">
          {!errorKey && (
            <p id={helpId} className="m-0 text-[13px] leading-[18px] text-mist">
              {t("path.pace.help", { max })}
              {!hasPace && ` ${t("path.pace.helpFirst")}`}
            </p>
          )}
          {hasPace && (
            <Button
              variant="link"
              className="-my-2.5 h-11 px-2 text-mist"
              disabled={isBusy}
              onClick={remove}
            >
              {isRemoving ? t("path.pace.removing") : t("path.pace.remove")}
            </Button>
          )}
        </div>
      )}
    </form>
  );
}
