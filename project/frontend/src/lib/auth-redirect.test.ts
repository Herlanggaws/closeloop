import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  authAltHref,
  loginPathWithNext,
  onboardingPathWithNext,
  postAuthDestination,
  postOnboardingDestination,
  safePostAuthPath,
} from "./auth-redirect.ts";
import { parseDiscountCodeParam } from "./discount-code.ts";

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

describe("onboardingPathWithNext / postOnboardingDestination", () => {
  it("keeps the requested page as next when sending a project-less user to onboarding", () => {
    assert.equal(
      onboardingPathWithNext("/app/settings/billing?code=EARLY50"),
      "/app/onboarding?next=%2Fapp%2Fsettings%2Fbilling%3Fcode%3DEARLY50",
    );
  });

  it("does not nest onboarding inside next", () => {
    assert.equal(onboardingPathWithNext("/app/onboarding"), "/app/onboarding");
    assert.equal(onboardingPathWithNext("/app/onboarding/install"), "/app/onboarding");
    assert.equal(onboardingPathWithNext("/app/onboarding?next=%2Fapp%2Finbox"), "/app/onboarding");
  });

  it("drops unsafe next values", () => {
    assert.equal(onboardingPathWithNext("//evil.example"), "/app/onboarding");
    assert.equal(onboardingPathWithNext("https://evil.example"), "/app/onboarding");
    assert.equal(onboardingPathWithNext(null), "/app/onboarding");
  });

  it("returns to next after the first project, else widget install", () => {
    assert.equal(
      postOnboardingDestination("/app/settings/billing?code=EARLY50"),
      "/app/settings/billing?code=EARLY50",
    );
    assert.equal(postOnboardingDestination(null), "/app/onboarding/install");
    assert.equal(postOnboardingDestination(""), "/app/onboarding/install");
    assert.equal(postOnboardingDestination("/app/onboarding"), "/app/onboarding/install");
    assert.equal(postOnboardingDestination("//evil.example"), "/app/onboarding/install");
    assert.equal(postOnboardingDestination("https://evil.example"), "/app/onboarding/install");
  });

  it("new signup -> billing?code=EARLY50 keeps the code through onboarding", () => {
    // Waitlist link: /app/settings/billing?code=EARLY50, logged out.
    const login = loginPathWithNext("/app/settings/billing?code=EARLY50");
    const nextFromLogin = new URL(login, "https://saidloop.com").searchParams.get("next");
    // Signs up (switches to /signup keeping next), then lands on next.
    const signup = authAltHref("/signup", nextFromLogin);
    const nextFromSignup = new URL(signup, "https://saidloop.com").searchParams.get("next");
    const afterAuth = postAuthDestination(nextFromSignup, "signup");
    assert.equal(afterAuth, "/app/settings/billing?code=EARLY50");
    // No project yet: AppAuthGate sends to onboarding with next.
    const onboarding = onboardingPathWithNext(afterAuth);
    const nextFromOnboarding = new URL(onboarding, "https://saidloop.com").searchParams.get("next");
    // After creating the project, CreateProject returns to next.
    const back = postOnboardingDestination(nextFromOnboarding);
    assert.equal(back, "/app/settings/billing?code=EARLY50");
    assert.equal(
      parseDiscountCodeParam(new URL(back, "https://saidloop.com").searchParams.get("code")),
      "EARLY50",
    );
  });
});
