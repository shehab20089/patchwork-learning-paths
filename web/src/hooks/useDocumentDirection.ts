import { useEffect } from "react";
import { useTranslation } from "react-i18next";

/** Keeps <html lang dir> in step with the language of the screens. */
export function useDocumentDirection() {
  const { i18n } = useTranslation();
  const language = i18n.language;

  useEffect(() => {
    document.documentElement.lang = language;
    document.documentElement.dir = i18n.dir(language);
  }, [i18n, language]);
}
