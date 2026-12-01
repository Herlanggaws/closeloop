import assert from "node:assert/strict";
import test from "node:test";
import { identifyFromMe, maskText, resetAnalytics, shouldMaskText, track } from "./analytics";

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
