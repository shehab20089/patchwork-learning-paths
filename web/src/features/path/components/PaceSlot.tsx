import { useEffect, useId, useRef, useState } from "react";
import { Calendar } from "lucide-react";
import { Trans, useTranslation } from "react-i18next";

import { Button } from "@/components/ui/button";

import type { PaceChange } from "../hooks/usePaceForm";
import { usePath } from "../hooks/usePath";
import { isLongRoad, toFinishWords, toPaceSpan } from "../utils/paceWords";
import { PaceForm } from "./PaceForm";

/**
 * The weekly pace, under the hours of the path: one quiet link until the
 * learner says how many hours a week they study, then about how many weeks
 * are left and around when. It never opens by itself.
 */
export function PaceSlot() {
  const { t, i18n } = useTranslation();
  // Read here and not passed down: when a save closes the form, the new pace
  // is on screen in the same step, so the link that gets the focus is the final one.
  const { pace, hoursLeft } = usePath();
  const [isOpen, setOpen] = useState(false);
  /** What the last form did, said once to a screen reader. */
  const [lastChange, setLastChange] = useState<PaceChange | null>(null);
  const formId = useId();
  const linkRef = useRef<HTMLButtonElement>(null);
  const focusLinkOnClose = useRef(false);

  // The form is gone, so the focus goes back to the link that opened it.
  useEffect(() => {
    if (isOpen || !focusLinkOnClose.current) return;
    focusLinkOnClose.current = false;
    linkRef.current?.focus();
  }, [isOpen]);

  // Go keeps a pace when nothing is left to learn. There is nothing to say then.
  if (hoursLeft <= 0 || (pace && pace.weeks <= 0)) return null;

  const close = (change: PaceChange | null) => {
    focusLinkOnClose.current = true;
    setLastChange(change);
    setOpen(false);
  };
  const toggle = () => {
    if (isOpen) return close(null);
    setLastChange(null);
    setOpen(true);
  };
  const linkProps = {
    ref: linkRef,
    variant: "link",
    "aria-expanded": isOpen,
    "aria-controls": formId,
    onClick: toggle,
  } as const;

  return (
    <div className="flex w-full min-w-0 flex-col items-start gap-1.5">
      {pace ? (
        <div className="grid w-full grid-cols-[auto_minmax(0,1fr)] items-start gap-x-2">
          <Calendar
            aria-hidden="true"
            className="mt-[3.5px] size-[15px] text-gold"
            strokeWidth={2.6}
          />
          <div className="flex min-w-0 flex-col gap-px">
            <p className="m-0 text-[15px] leading-[22px] text-cream">
              <Trans
                i18nKey="path.pace.sentence"
                count={pace.hoursPerWeek}
                values={{
                  span: t(`path.pace.span.${toPaceSpan(pace.weeks).unit}`, {
                    count: toPaceSpan(pace.weeks).count,
                  }),
                  date: toFinishWords(pace, i18n.language),
                }}
                components={{ b: <b className="font-semibold whitespace-nowrap text-gold" /> }}
              />
            </p>
            <p className="m-0 text-[13px] leading-[18px] text-mist">
              {t(isLongRoad(pace.weeks) ? "path.pace.noteLong" : "path.pace.noteShort")}
              <Button
                {...linkProps}
                aria-label={t("path.pace.changeLabel")}
                className="-my-[11px] ms-2.5 inline-flex h-11 px-0.5 align-baseline text-sm font-semibold text-mist"
              >
                {t("path.pace.change")}
              </Button>
            </p>
          </div>
        </div>
      ) : (
        <Button
          {...linkProps}
          className="-my-[11px] h-11 gap-1.5 px-0.5 text-sm font-semibold text-mist hover:text-cream"
        >
          <Calendar aria-hidden="true" className="size-[15px]" strokeWidth={2.6} />
          {t("path.pace.set")}
        </Button>
      )}

      {isOpen && (
        <PaceForm
          id={formId}
          hoursPerWeek={pace?.hoursPerWeek ?? null}
          onDone={close}
          onCancel={() => close(null)}
        />
      )}

      {/* The sentence itself moves with every tick, so it is not read out. A save is, once. */}
      <p role="status" className="sr-only">
        {lastChange && t(`path.pace.${lastChange}`)}
      </p>
    </div>
  );
}
