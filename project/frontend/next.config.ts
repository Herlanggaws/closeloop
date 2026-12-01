import type { NextConfig } from "next";
import { withSentryConfig } from "@sentry/nextjs/config";

const nextConfig: NextConfig = {
  async rewrites() {
    return [
      {
        source: "/api-proxy/:path*",
        destination: `${process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080"}/:path*`,
      },
    ];
  },
};

// Source maps upload only when SENTRY_AUTH_TOKEN is set at build time; otherwise the
// SDK still reports errors, just with minified stack traces.
export default withSentryConfig(nextConfig, {
  org: process.env.SENTRY_ORG || "xerv-project",
  project: process.env.SENTRY_PROJECT || "saidloop-web",
  authToken: process.env.SENTRY_AUTH_TOKEN,
  sourcemaps: { disable: !process.env.SENTRY_AUTH_TOKEN },
  telemetry: false,
  silent: !process.env.CI,
});
