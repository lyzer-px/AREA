"use client";

import { useEffect, useState } from "react";
import { useT } from "../lib/lang";
import { useTheme } from "../lib/theme";
import { MoonIcon, SunIcon } from "./icons";

// ThemeSwitch is a sun and moon toggle beside the language switch. On means dark. Until the person uses it,
// the page follows the device, and the toggle shows what the device gives.
export default function ThemeSwitch() {
  const { theme, setTheme } = useTheme();
  const { t } = useT();
  const [deviceDark, setDeviceDark] = useState(false);
  useEffect(() => {
    const query = window.matchMedia?.("(prefers-color-scheme: dark)");
    if (!query) return;
    const update = () => setDeviceDark(query.matches);
    update();
    query.addEventListener("change", update);
    return () => query.removeEventListener("change", update);
  }, []);
  const dark = theme === "dark" || (theme === "system" && deviceDark);
  return (
    <button
      type="button"
      role="switch"
      aria-checked={dark}
      aria-label={t("common.darkTheme")}
      className="theme-toggle"
      onClick={() => setTheme(dark ? "light" : "dark")}
    >
      <SunIcon />
      <MoonIcon />
    </button>
  );
}
