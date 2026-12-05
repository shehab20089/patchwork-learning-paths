import { useTranslation } from "react-i18next";
import { useShallow } from "zustand/react/shallow";

import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogClose,
  DialogContent,
  DialogDescription,
  DialogTitle,
} from "@/components/ui/dialog";

import { useStartOver } from "../hooks/useStartOver";
import { useProfileStore } from "../stores/useProfileStore";

/**
 * The way back to the first step of the setup. It asks before it does
 * anything, because what is forgotten does not come back.
 */
export function StartOver() {
  const { t } = useTranslation();
  const { isAsking, askStartOver, closeStartOver } = useProfileStore(
    useShallow((s) => ({
      isAsking: s.isAskingStartOver,
      askStartOver: s.askStartOver,
      closeStartOver: s.closeStartOver,
    })),
  );
  const { startOver, isPending } = useStartOver();

  return (
    <section className="flex flex-wrap items-center justify-between gap-x-6 gap-y-3 rounded-[18px] border-2 border-dashed border-cream/25 px-5 py-4">
      <div className="flex flex-col gap-1">
        <h2 className="m-0 font-display text-[19px] font-extrabold">
          {t("profile.startOver.title")}
        </h2>
        <p className="m-0 text-[15px] leading-snug text-mist">{t("profile.startOver.sub")}</p>
      </div>
      <Button variant="outline" onClick={askStartOver}>
        {t("profile.startOver.open")}
      </Button>

      {/* While Go is working, the dialog stays: closing it would hide what is going on. */}
      <Dialog open={isAsking} onOpenChange={(isOpen) => !isOpen && !isPending && closeStartOver()}>
        <DialogContent className="flex max-w-[480px] flex-col gap-3 rounded-[20px] bg-cream p-[22px] text-ink sm:mt-10">
          <DialogTitle className="text-[23px]">{t("profile.startOver.confirmTitle")}</DialogTitle>
          <DialogDescription className="text-[15px] leading-snug text-slate">
            {t("profile.startOver.confirmText")}
          </DialogDescription>
          <div className="mt-1 flex flex-wrap justify-end gap-2.5">
            <DialogClose asChild>
              <Button variant="ink-outline" disabled={isPending}>
                {t("profile.startOver.keep")}
              </Button>
            </DialogClose>
            <Button variant="danger" disabled={isPending} onClick={startOver}>
              {isPending ? t("profile.startOver.working") : t("profile.startOver.confirm")}
            </Button>
          </div>
        </DialogContent>
      </Dialog>
    </section>
  );
}
