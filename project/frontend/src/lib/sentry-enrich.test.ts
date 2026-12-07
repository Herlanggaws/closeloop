import assert from "node:assert/strict";
import { describe, test } from "node:test";
import {
  formatFrameLocation,
  formatMatchChip,
  formatOtherReportsLabel,
  formatProbableMatchNote,
  formatSentryStats,
  levelPillStyle,
  maxSentryUsers,
  primarySentryLink,
  sentryInboxBadgeLabel,
  sentrySidebarUsersSubtitle,
} from "./sentry-enrich";

describe("sentry enrich formatters", () => {
  test("formatMatchChip event id", () => {
    assert.deepEqual(formatMatchChip("event_id", undefined), {
      label: "Matched by event ID",
      tone: "matched",
    });
  });

  test("formatProbableMatchNote", () => {
    assert.equal(
      formatProbableMatchNote("probable match: same user, 2 min before the report"),
      "Probable match: same user, 2 min before report",
    );
  });

  test("formatMatchChip user time", () => {
    const chip = formatMatchChip("user_time", "probable match: same user, 3 min before the report");
    assert.equal(chip.tone, "probable");
    assert.equal(chip.label, "Probable match: same user, 3 min before report");
  });

  test("formatSentryStats", () => {
    assert.equal(formatSentryStats(412, 230, "web@1.4.0"), "412 events · 230 users · first seen in web@1.4.0");
  });

  test("formatFrameLocation", () => {
    assert.equal(formatFrameLocation("src/checkout/CartTotal.tsx", 42), "src/checkout/CartTotal.tsx:42");
  });

  test("formatOtherReportsLabel", () => {
    assert.equal(formatOtherReportsLabel(2), "2 other reports link to this error");
    assert.equal(formatOtherReportsLabel(1), "1 other report links to this error");
  });

  test("sidebar and inbox labels", () => {
    assert.equal(sentrySidebarUsersSubtitle(230), "Sentry · 230 users affected");
    assert.equal(sentryInboxBadgeLabel(230), "Sentry · 230");
  });

  test("levelPillStyle and aggregators", () => {
    assert.equal(levelPillStyle("error").text, "#DA314A");
    assert.equal(maxSentryUsers([{ users: 12 }, { users: 44 }]), 44);
    assert.equal(primarySentryLink([{ match: "user_time" }, { match: "event_id" }])?.match, "event_id");
  });
});