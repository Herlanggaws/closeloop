import type { NextConfig } from "next";
import { withSentryConfig } from "@sentry/nextjs/config";

const nextConfig: NextConfig = {
  output: "standalone",
  async rewrites() {
    return [
      {
        source: "/api-proxy/:path*",
        destination: `${process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080"}/:path*`,
      },
    ];
  },
};

const sentryAuthToken = process.env.SENTRY_AUTH_TOKEN;

// Upload only when the build has a token. With a token, the SDK emits hidden
// client maps (no sourceMappingURL; the old hideSourceMaps option is gone) and
// deletes them after upload so /_next/static does not serve them. Server maps
// stay in .next/server, which Next does not expose.
export default withSentryConfig(nextConfig, {
  org: process.env.SENTRY_ORG || "xerv-project",
  project: process.env.SENTRY_PROJECT || "saidloop-web",
  authToken: sentryAuthToken,
  sourcemaps: {
    disable: !sentryAuthToken,
    deleteSourcemapsAfterUpload: Boolean(sentryAuthToken),
  },
  telemetry: false,
  silent: !process.env.CI,
});
