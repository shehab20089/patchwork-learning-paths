import { useTranslation } from "react-i18next";

import { getErrorMessage } from "@/utils/getErrorMessage";

type ErrorStateProps = {
  error: unknown;
  /** Shown as a "Try again" button when given. */
  onRetry?: () => void;
};

/** What a data view shows in place when its data could not be loaded. */
export function ErrorState({ error, onRetry }: ErrorStateProps) {
  const { t } = useTranslation();
  return (
    <div
      role="alert"
      className="flex flex-col items-start gap-3 rounded-2xl border-2 border-dashed border-salmon/60 bg-salmon/10 p-5"
    >
      <p className="m-0 font-display text-xl font-extrabold">{t("common.loadFailed")}</p>
      <p className="m-0 text-mist">{getErrorMessage(error, t("common.unknownError"))}</p>
      {onRetry && (
        <button
          type="button"
          onClick={onRetry}
          className="h-11 rounded-xl bg-gold px-5 font-bold text-ink hover:bg-gold/85"
        >
          {t("common.tryAgain")}
        </button>
      )}
    </div>
  );
}
