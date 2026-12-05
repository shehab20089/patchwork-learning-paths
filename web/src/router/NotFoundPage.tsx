import { useTranslation } from "react-i18next";
import { Link } from "react-router";

import { ROUTER_CONSTANTS } from "@/constants/routerConstants";

export function NotFoundPage() {
  const { t } = useTranslation();

  return (
    <main className="mx-auto flex min-h-screen max-w-xl flex-col items-start justify-center gap-4 p-6">
      <h1 className="m-0 font-display text-3xl font-extrabold">{t("errors.notFound")}</h1>
      <p className="m-0 text-mist">{t("errors.notFoundHint")}</p>
      <Link
        to={ROUTER_CONSTANTS.PATH.HOME}
        className="flex h-12 items-center rounded-xl bg-gold px-6 font-bold text-ink hover:bg-gold/85"
      >
        {t("errors.backToPath")}
      </Link>
    </main>
  );
}
