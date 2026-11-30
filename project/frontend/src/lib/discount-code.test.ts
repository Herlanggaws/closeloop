import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { parseDiscountCodeParam, showEarlyAccessCheckoutBadge } from "./discount-code.ts";

describe("parseDiscountCodeParam", () => {
  it("accepts alphanumeric codes up to 32 characters", () => {
    assert.equal(parseDiscountCodeParam("SAVE20"), "SAVE20");
    assert.equal(parseDiscountCodeParam("abc123"), "abc123");
    assert.equal(parseDiscountCodeParam("A".repeat(32)), "A".repeat(32));
  });

  it("trims surrounding whitespace", () => {
    assert.equal(parseDiscountCodeParam("  CODE1  "), "CODE1");
  });

  it("rejects empty, overlong, or non-alphanumeric values", () => {
    assert.equal(parseDiscountCodeParam(null), null);
    assert.equal(parseDiscountCodeParam(undefined), null);
    assert.equal(parseDiscountCodeParam(""), null);
    assert.equal(parseDiscountCodeParam("   "), null);
    assert.equal(parseDiscountCodeParam("A".repeat(33)), null);
    assert.equal(parseDiscountCodeParam("EARLY-50"), null);
    assert.equal(parseDiscountCodeParam("code_1"), null);
    assert.equal(parseDiscountCodeParam("has space"), null);
  });
});

describe("showEarlyAccessCheckoutBadge", () => {
  it("shows only when a code is present and monthly is selected", () => {
    assert.equal(showEarlyAccessCheckoutBadge("SAVE20", "month"), true);
    assert.equal(showEarlyAccessCheckoutBadge("SAVE20", "year"), false);
    assert.equal(showEarlyAccessCheckoutBadge(null, "month"), false);
    assert.equal(showEarlyAccessCheckoutBadge("", "month"), false);
  });
});
