// Runs in the browser before the app hydrates (Next.js 15.3+).
import * as Sentry from "@sentry/nextjs";
import { exposeForWidget, initAnalytics } from "@/lib/analytics";
import { SENTRY_DSN, sentryOptions } from "@/lib/sentry-options";

if (SENTRY_DSN) {
  Sentry.init(sentryOptions());
  exposeForWidget(window, { Sentry: { lastEventId: () => Sentry.lastEventId() } });
}

initAnalytics();

export const onRouterTransitionStart = SENTRY_DSN ? Sentry.captureRouterTransitionStart : undefined;
