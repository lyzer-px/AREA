"use client";

import { useT } from "../lib/lang";

// NotConnected marks a part of a screen whose route the API does not describe yet (3.6). The screen keeps its
// layout and its texts; the part does not pretend to hold data.
export default function NotConnected() {
  const { t } = useT();
  return (
    <div className="banner banner-warn" role="note">
      <p>{t("common.notConnected")}</p>
    </div>
  );
}
