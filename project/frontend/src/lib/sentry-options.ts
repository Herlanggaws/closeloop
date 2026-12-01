import type { BrowserOptions } from "@sentry/nextjs";

/**
 * Shared Sentry options for browser, Node and edge. Sentry is off unless
 * NEXT_PUBLIC_SENTRY_DSN is set at build time.
 *
 * Privacy: collect no cookies, headers, bodies, query params or auto user info
 * (IP etc.). Only the user id from lib/analytics identifyFromMe is attached.
 */
export const SENTRY_DSN = (process.env.NEXT_PUBLIC_SENTRY_DSN || "").trim();

export function tracesSampleRate(raw = process.env.NEXT_PUBLIC_SENTRY_TRACES_SAMPLE_RATE): number {
  const n = Number(raw);
  if (raw === undefined || raw === "" || !Number.isFinite(n) || n < 0 || n > 1) return 0.1;
  return n;
}

export function sentryOptions(): BrowserOptions & { dataCollection: NonNullable<BrowserOptions["dataCollection"]> } {
  return {
    dsn: SENTRY_DSN,
    environment: process.env.NEXT_PUBLIC_SENTRY_ENVIRONMENT || process.env.NODE_ENV,
    tracesSampleRate: tracesSampleRate(),
    dataCollection: {
      userInfo: false,
      cookies: false,
      httpHeaders: false,
      httpBodies: [],
      urlQueryParams: false,
      stackFrameVariables: false,
    },
  };
}
