import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { buildReportContext, screenshotBase64, submitReport } from "./report";

type RecordedCall = { url: string; method: string; body?: string };

function jsonResponse(body: unknown) {
  return new Response(JSON.stringify(body), { status: 200 });
}

function createFakeApi() {
  const calls: RecordedCall[] = [];
  const fetchImpl = (async (input: string | URL | Request, init?: RequestInit) => {
    const url = String(input);
    calls.push({ url, method: init?.method ?? "GET", body: init?.body as string | undefined });
    if (url.endsWith("/v1/ingest/reports")) {
      return jsonResponse({
        ticket_id: "t1",
        report_id: "r1",
        upload_url: "https://api.test/uploads/a1?token=x",
      });
    }
    return jsonResponse({ ok: true });
  }) as typeof fetch;
  return { calls, fetchImpl };
}

const target = { key: "pk_test", api: "https://api.test" };
const baseContext = { url: "https://site.test/", viewport: { w: 390, h: 844 } };

describe("buildReportContext", () => {
  it("leaves the context untouched when a screenshot exists", () => {
    assert.deepEqual(buildReportContext(baseContext), baseContext);
  });

  it("adds screenshot_unavailable with the reason", () => {
    assert.deepEqual(buildReportContext(baseContext, "timeout"), {
      ...baseContext,
      screenshot_unavailable: "timeout",
    });
  });
});

describe("screenshotBase64", () => {
  it("strips the data URL prefix", () => {
    assert.equal(screenshotBase64("data:image/jpeg;base64,QUJD"), "QUJD");
  });
});

describe("submitReport without a screenshot", () => {
  it("skips the upload PUT and flags screenshot_unavailable in the report context", async () => {
    const { calls, fetchImpl } = createFakeApi();

    const result = await submitReport(
      target,
      { type: "bug", message: "page is stuck", email: "", screenshotUnavailable: "timeout" },
      { context: baseContext, fetchImpl },
    );

    assert.equal(result.ticket_id, "t1");
    assert.equal(calls.filter((call) => call.method === "PUT").length, 0);
    const created = JSON.parse(calls[0].body ?? "{}");
    assert.equal(created.context.screenshot_unavailable, "timeout");
    assert.equal(created.context.url, baseContext.url);
    assert.ok(calls.some((call) => call.url.endsWith("/v1/ingest/reports/r1/complete")));
  });
});

describe("submitReport with a screenshot", () => {
  it("uploads bare base64 and does not set screenshot_unavailable", async () => {
    const { calls, fetchImpl } = createFakeApi();

    await submitReport(
      target,
      { type: "bug", message: "broken", email: "", screenshot: "data:image/jpeg;base64,QUJD" },
      { context: baseContext, fetchImpl },
    );

    const upload = calls.find((call) => call.method === "PUT");
    assert.equal(upload?.url, "https://api.test/uploads/a1?token=x");
    assert.deepEqual(JSON.parse(upload?.body ?? "{}"), { data: "QUJD" });
    const created = JSON.parse(calls[0].body ?? "{}");
    assert.equal("screenshot_unavailable" in created.context, false);
  });
});
