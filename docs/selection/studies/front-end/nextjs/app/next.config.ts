import type { NextConfig } from "next";
import createNextIntlPlugin from "next-intl/plugin";

// next-intl reads the locale and messages from i18n/request.ts.
const withNextIntl = createNextIntlPlugin();

const nextConfig: NextConfig = {
  // A self-contained server in .next/standalone, for a small image (WC8).
  output: "standalone",
};

export default withNextIntl(nextConfig);
