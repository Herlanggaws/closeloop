import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { filterHeroReports, HERO_REPORTS } from "./HeroInteractiveDemo";

describe("filterHeroReports", () => {
  it("returns all reports when filters are All", () => {
    const out = filterHeroReports(HERO_REPORTS, "All", "All", "All", new Set());
    assert.equal(out.length, HERO_REPORTS.length);
  });

  it("filters by type and platform", () => {
    const out = filterHeroReports(HERO_REPORTS, "Bug", "All", "Android", new Set());
    assert.equal(out.length, 2);
    assert.ok(out.every((r) => r.type === "Bug" && r.platform === "Android"));
  });

  it("treats reports in fixedIds as live Fixed status", () => {
    const openBefore = filterHeroReports(HERO_REPORTS, "All", "Open", "All", new Set());
    assert.ok(openBefore.some((r) => r.id === 142));

    const openAfter = filterHeroReports(HERO_REPORTS, "All", "Open", "All", new Set([142]));
    assert.ok(!openAfter.some((r) => r.id === 142));

    const fixedAfter = filterHeroReports(HERO_REPORTS, "All", "Fixed", "All", new Set([142]));
    assert.ok(fixedAfter.some((r) => r.id === 142));
  });
});

