import { useTranslation } from "react-i18next";

import { ThreadSpinner } from "@/components/ThreadSpinner";

/** Shown while a page, or the first data of a page, is loading. */
export function PageLoader() {
  const { t } = useTranslation();
  return (
    <div role="status" className="flex min-h-[50vh] items-center justify-center gap-3 text-mist">
      <ThreadSpinner />
      <span className="font-semibold">{t("common.loading")}</span>
    </div>
  );
}
