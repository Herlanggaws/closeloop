import assert from "node:assert/strict";
import test from "node:test";
import { exposeForWidget, identifyFromMe, maskText, resetAnalytics, shouldMaskText, track } from "./analytics";

test("replay text is masked on app and invite screens only", () => {
  assert.equal(shouldMaskText("/app"), true);
  assert.equal(shouldMaskText("/app/inbox"), true);
  assert.equal(shouldMaskText("/invite/abc"), true);
  assert.equal(shouldMaskText("/"), false);
  assert.equal(shouldMaskText("/pricing"), false);
  assert.equal(shouldMaskText("/apps"), false);
});

test("maskText keeps length but hides content", () => {
  assert.equal(maskText("dana@example.com"), "****************");
});

test("helpers are no-ops without a PostHog key or window", () => {
  assert.doesNotThrow(() => {
    identifyFromMe({ user: { id: "u1" }, org: { id: "o1", plan: "indie" } });
    track("checkout_started", { plan: "indie" });
    resetAnalytics();
  });
});

test("exposeForWidget gives the widget only the id getters and never overwrites a host global", () => {
  const win: Record<string, unknown> = {};
  exposeForWidget(win, {
    Sentry: { lastEventId: () => "evt1" },
    posthog: { get_session_id: () => "sess1" },
  });
  const w = win as { Sentry: { lastEventId: () => string }; posthog: { get_session_id: () => string } };
  assert.equal(w.Sentry.lastEventId(), "evt1");
  assert.equal(w.posthog.get_session_id(), "sess1");
  assert.deepEqual(Object.keys(w.Sentry), ["lastEventId"]);

  const existing = { lastEventId: () => "host" };
  const other: Record<string, unknown> = { Sentry: existing };
  exposeForWidget(other, { Sentry: { lastEventId: () => "ours" } });
  assert.equal(other.Sentry, existing);
});
