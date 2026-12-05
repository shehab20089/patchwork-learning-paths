import { useTranslation } from "react-i18next";

import { Button } from "@/components/ui/button";

import { useDemoMode } from "../hooks/useDemoMode";
import { useFailNextCoachCall } from "../hooks/useFailNextCoachCall";

/**
 * A control for demos only: it makes the next AI call fail, to show what
 * the screens do then. It shows only when the server was started with -demo.
 */
export function DemoControls() {
  const { t } = useTranslation();
  const { isDemo } = useDemoMode();
  const { failNextCoachCall, isPending } = useFailNextCoachCall();

  if (!isDemo) return null;

  return (
    <div className="flex items-center gap-2.5">
      <span className="text-[13px] text-mist max-md:hidden">{t("demo.label")}</span>
      <Button
        variant="dashed"
        size="sm"
        className="h-9 border-cream/30 font-semibold text-mist"
        disabled={isPending}
        onClick={failNextCoachCall}
      >
        {t("demo.failNext")}
      </Button>
    </div>
  );
}
