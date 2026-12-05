import { useTranslation } from "react-i18next";
import { Link, useRouteError } from "react-router";

import { ROUTER_CONSTANTS } from "@/constants/routerConstants";
import { getErrorMessage } from "@/utils/getErrorMessage";

/** Shown when a page breaks while it is drawn. */
export function ErrorPage() {
  const { t } = useTranslation();
  const error = useRouteError();

  return (
    <main className="mx-auto flex min-h-screen max-w-xl flex-col items-start justify-center gap-4 p-6">
      <h1 className="m-0 font-display text-3xl font-extrabold">{t("errors.pageBroke")}</h1>
      <p role="alert" className="m-0 text-mist">
        {getErrorMessage(error, t("common.unknownError"))}
      </p>
      <Link
        to={ROUTER_CONSTANTS.PATH.HOME}
        reloadDocument
        className="flex h-12 items-center rounded-xl bg-gold px-6 font-bold text-ink hover:bg-gold/85"
      >
        {t("errors.backToPath")}
      </Link>
    </main>
  );
}
