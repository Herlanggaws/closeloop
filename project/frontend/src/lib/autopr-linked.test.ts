import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { autoprLinkedRow } from "./autopr-linked.ts";
import { AUTO_PR_VISIBLE } from "./plans.ts";

describe("autoprLinkedRow (ticket Linked sidebar)", () => {
  it("hidden: no Run button, no credit copy, no run details", () => {
    for (const latest of [null, { status: "succeeded", pr_url: "https://github.com/o/r/pull/1" }]) {
      const row = autoprLinkedRow(false, latest, false);
      assert.equal(row.actionLabel, undefined);
      assert.equal(row.showRunDetails, false);
      assert.equal(row.subtitle, "Coming soon");
      assert.doesNotMatch(`${row.title} ${row.subtitle}`, /credit|run\b/i);
    }
  });

  it("follows AUTO_PR_VISIBLE: no Run while Auto PR is hidden", () => {
    const row = autoprLinkedRow(AUTO_PR_VISIBLE, null, false);
    if (!AUTO_PR_VISIBLE) assert.equal(row.actionLabel, undefined);
  });

  it("visible: Run button with credit note", () => {
    const row = autoprLinkedRow(true, null, false);
    assert.equal(row.actionLabel, "Run");
    assert.equal(row.title, "No pull request yet");
    assert.match(row.subtitle, /1 credit per run/);
    assert.equal(row.showRunDetails, true);
  });

  it("visible: busy and pr_url states", () => {
    assert.equal(autoprLinkedRow(true, null, true).actionLabel, "…");
    assert.equal(
      autoprLinkedRow(true, { status: "succeeded", pr_url: "https://github.com/o/r/pull/1" }, false).title,
      "Pull request ready",
    );
    assert.equal(autoprLinkedRow(true, { status: "running" }, false).title, "Auto PR · running");
  });
});
