import i18n from "i18next";
import { initReactI18next } from "react-i18next";

import en from "./en.json";

// Every sentence on screen comes from a file in this folder. To add a
// language, add its file here; the screens use side-neutral spacing, so a
// right-to-left language needs no layout change.
void i18n.use(initReactI18next).init({
  resources: { en: { translation: en } },
  lng: "en",
  fallbackLng: "en",
  interpolation: { escapeValue: false }, // React already escapes
});

export default i18n;
