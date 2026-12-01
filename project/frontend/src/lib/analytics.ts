/**
 * Product analytics (PostHog) helpers, plus the Sentry user id. Everything here is a no-op unless
 * NEXT_PUBLIC_POSTHOG_KEY is set at build time.
 *
 * Privacy: we only send the Saidloop user id, org id and plan. Never emails or names.
 */
import * as Sentry from "@sentry/nextjs";
import type { PostHog } from "posthog-js";

export const POSTHOG_KEY = (process.env.NEXT_PUBLIC_POSTHOG_KEY || "").trim();
export const POSTHOG_HOST = (process.env.NEXT_PUBLIC_POSTHOG_HOST || "https://us.i.posthog.com").trim();

/** App screens show other people's data (reports, reporter emails): mask all text there in replays. */
export function shouldMaskText(pathname: string): boolean {
  return pathname === "/app" || pathname.startsWith("/app/") || pathname.startsWith("/invite");
}

export function maskText(text: string): string {
  return "*".repeat(text.length);
}

function enabled(): boolean {
  return POSTHOG_KEY !== "" && typeof window !== "undefined";
}

// posthog-js is loaded lazily so it stays out of the first-load bundle.
// Calls made before it loads are queued and replayed in order.
let client: PostHog | null = null;
let loading = false;
const queue: Array<(ph: PostHog) => void> = [];

function withClient(fn: (ph: PostHog) => void) {
  if (client) fn(client);
  else queue.push(fn);
}

export function initAnalytics() {
  if (!enabled() || loading) return;
  loading = true;
  void import("posthog-js").then(({ default: posthog }) => {
    startPostHog(posthog);
    exposeForWidget(window, { posthog: { get_session_id: () => posthog.get_session_id() } });
    client = posthog;
    queue.splice(0).forEach((fn) => fn(posthog));
  });
}

function startPostHog(posthog: PostHog) {
  posthog.init(POSTHOG_KEY, {
    api_host: POSTHOG_HOST,
    defaults: "2025-11-30",
    capture_pageview: "history_change",
    person_profiles: "identified_only",
    // Autocapture never records element text or input values.
    mask_all_text: true,
    mask_all_element_attributes: true,
    session_recording: {
      maskAllInputs: true,
      maskTextFn: (text) => (shouldMaskText(window.location.pathname) ? maskText(text) : text),
    },
  });
}

type MeLike = {
  user?: { id?: string };
  org?: { id?: string; plan?: string };
};

let identifiedAs = "";

/** Ties events to the signed-in user by id only. Safe to call on every /api/me. */
export function identifyFromMe(me: MeLike) {
  const id = me.user?.id;
  if (!id || typeof window === "undefined") return;
  Sentry.setUser({ id });
  if (!enabled()) return;
  const orgId = me.org?.id;
  const plan = me.org?.plan;
  const key = `${id}|${orgId ?? ""}|${plan ?? ""}`;
  if (identifiedAs === key) return;
  identifiedAs = key;
  withClient((ph) => ph.identify(id, { org_id: orgId, plan }));
}

export function track(event: string, props?: Record<string, string | number | boolean | undefined>) {
  if (!enabled()) return;
  withClient((ph) => ph.capture(event, props));
}

export function resetAnalytics() {
  identifiedAs = "";
  Sentry.setUser(null);
  if (!enabled()) return;
  withClient((ph) => ph.reset());
}

type WidgetGlobals = {
  Sentry?: { lastEventId: () => string | undefined };
  posthog?: { get_session_id: () => string };
};

/**
 * The Saidloop widget (dogfood on saidloop.com) reads `window.Sentry.lastEventId()` and
 * `window.posthog.get_session_id()` to link a report to our Sentry error and PostHog replay.
 * The npm SDKs set no globals, so expose just those two calls (never the whole SDK).
 */
export function exposeForWidget(target: object, globals: WidgetGlobals) {
  const w = target as WidgetGlobals;
  if (globals.Sentry && !w.Sentry) w.Sentry = globals.Sentry;
  if (globals.posthog && !w.posthog) w.posthog = globals.posthog;
}
