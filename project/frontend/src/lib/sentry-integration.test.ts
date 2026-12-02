import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { inferSentryRegion, sentryBaseURL } from "./sentry-integration.ts";

describe("sentry integration region", () => {
  it("maps US and EU defaults", () => {
    assert.equal(sentryBaseURL("us", ""), "https://sentry.io");
    assert.equal(sentryBaseURL("eu", ""), "https://de.sentry.io");
  });

  it("uses custom URL when region is custom", () => {
    assert.equal(sentryBaseURL("custom", "https://sentry.example.com/"), "https://sentry.example.com");
  });

  it("infers region from stored base_url", () => {
    assert.deepEqual(inferSentryRegion(""), { region: "us", customURL: "" });
    assert.deepEqual(inferSentryRegion("https://de.sentry.io"), { region: "eu", customURL: "" });
    assert.deepEqual(inferSentryRegion("https://sentry.example.com"), {
      region: "custom",
      customURL: "https://sentry.example.com",
    });
  });
});