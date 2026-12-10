import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  cacheComponents: true,
  partialPrefetching: true,
  reactCompiler: true,
  // `/` is the home of a signed-in user; a visitor is sent on to /sign-in by the workflows page.
  async redirects() {
    return [{ source: "/", destination: "/workflows", permanent: false }];
  },
};

export default nextConfig;
