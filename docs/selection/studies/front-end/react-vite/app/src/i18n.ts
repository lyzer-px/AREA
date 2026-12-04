// Checkpoint F5. The choice is kept in localStorage; the page is translated
// in the browser, after the script has loaded.
import i18n from "i18next";
import { initReactI18next } from "react-i18next";
import en from "./locales/en.json";
import fr from "./locales/fr.json";

export const languages = [
  { code: "en", name: "English" },
  { code: "fr", name: "Français" },
];

const saved = localStorage.getItem("lang");

void i18n.use(initReactI18next).init({
  resources: { en: { translation: en }, fr: { translation: fr } },
  lng: saved === "fr" ? "fr" : "en",
  fallbackLng: "en",
  interpolation: { escapeValue: false }, // React already escapes
});

i18n.on("languageChanged", (lng) => {
  localStorage.setItem("lang", lng);
  document.documentElement.lang = lng;
});
document.documentElement.lang = i18n.language;

export default i18n;
