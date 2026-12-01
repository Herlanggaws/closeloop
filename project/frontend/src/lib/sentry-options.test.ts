import assert from "node:assert/strict";
import test from "node:test";
import { sentryOptions, tracesSampleRate } from "./sentry-options";

test("traces sample rate defaults to 0.1 and rejects bad values", () => {
  assert.equal(tracesSampleRate(undefined), 0.1);
  assert.equal(tracesSampleRate(""), 0.1);
  assert.equal(tracesSampleRate("abc"), 0.1);
  assert.equal(tracesSampleRate("2"), 0.1);
  assert.equal(tracesSampleRate("0"), 0);
  assert.equal(tracesSampleRate("0.25"), 0.25);
});

test("sentry collects no cookies, headers, bodies, query params or auto user info", () => {
  const dc = sentryOptions().dataCollection;
  assert.equal(dc.userInfo, false);
  assert.equal(dc.cookies, false);
  assert.equal(dc.httpHeaders, false);
  assert.deepEqual(dc.httpBodies, []);
  assert.equal(dc.urlQueryParams, false);
});
