import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  authAltHref,
  loginPathWithNext,
  postAuthDestination,
  safePostAuthPath,
} from "./auth-redirect.ts";

describe("safePostAuthPath", () => {
  it("defaults to inbox when next is missing", () => {
    assert.equal(safePostAuthPath(null), "/app/inbox");
    assert.equal(safePostAuthPath(undefined), "/app/inbox");
    assert.equal(safePostAuthPath(""), "/app/inbox");
  });

  it("allows relative in-app paths including query (code preserved)", () => {
    assert.equal(safePostAuthPath("/app/inbox"), "/app/inbox");
    assert.equal(safePostAuthPath("/invite/abc"), "/invite/abc");
    assert.equal(safePostAuthPath("/app/onboarding"), "/app/onboarding");
    assert.equal(
      safePostAuthPath("/app/settings/billing?code=SAVE20"),
      "/app/settings/billing?code=SAVE20",
    );
  });

  it("rejects open redirects", () => {
    assert.equal(safePostAuthPath("//evil.example"), "/app/inbox");
    assert.equal(safePostAuthPath("https://evil.example"), "/app/inbox");
    assert.equal(safePostAuthPath("/\\evil.example"), "/app/inbox");
    assert.equal(safePostAuthPath("evil.example"), "/app/inbox");
    assert.equal(safePostAuthPath("//evil.example/?code=SAVE20"), "/app/inbox");
  });
});

describe("loginPathWithNext", () => {
  it("encodes path and query so code survives login", () => {
    assert.equal(
      loginPathWithNext("/app/settings/billing?code=SAVE20"),
      "/login?next=%2Fapp%2Fsettings%2Fbilling%3Fcode%3DSAVE20",
    );
  });

  it("rejects open redirects", () => {
    assert.equal(loginPathWithNext("//evil.example"), "/login");
    assert.equal(loginPathWithNext("https://evil.example"), "/login");
  });
});

describe("postAuthDestination", () => {
  it("returns next with code after login or signup", () => {
    const next = "/app/settings/billing?code=SAVE20";
    assert.equal(postAuthDestination(next, "login"), next);
    assert.equal(postAuthDestination(next, "signup"), next);
  });

  it("rejects open redirects and uses mode defaults", () => {
    assert.equal(postAuthDestination("//evil", "login"), "/app/inbox");
    assert.equal(postAuthDestination("//evil", "signup"), "/app/onboarding");
    assert.equal(postAuthDestination(null, "signup"), "/app/onboarding");
    assert.equal(postAuthDestination(null, "login"), "/app/inbox");
  });
});

describe("authAltHref", () => {
  it("keeps next when switching login/signup", () => {
    assert.equal(
      authAltHref("/signup", "/app/settings/billing?code=SAVE20"),
      "/signup?next=%2Fapp%2Fsettings%2Fbilling%3Fcode%3DSAVE20",
    );
    assert.equal(authAltHref("/login", "//evil"), "/login");
  });
});
