export type ReportTarget = {
  key: string;
  api: string;
  userId?: string;
  email?: string;
  appVersion?: string;
};

export type ReportPayload = {
  type: string;
  message: string;
  email: string;
  screenshot?: string;
  screenshotUnavailable?: string;
};

export type SubmitReportDeps = {
  context: Record<string, unknown>;
  fetchImpl?: typeof fetch;
  uploadReplay?: (uploadUrl: string) => Promise<void>;
};

export type SubmittedReport = { ticket_id: string; report_id: string };

export function screenshotBase64(dataUrl: string) {
  const marker = ";base64,";
  const markerIndex = dataUrl.indexOf(marker);
  return markerIndex >= 0 ? dataUrl.slice(markerIndex + marker.length) : dataUrl;
}

export function buildReportContext(
  context: Record<string, unknown>,
  screenshotUnavailable?: string,
): Record<string, unknown> {
  if (!screenshotUnavailable) return context;
  return { ...context, screenshot_unavailable: screenshotUnavailable };
}

async function uploadScreenshot(fetchImpl: typeof fetch, uploadUrl: string, screenshot: string) {
  // DNSCloud WAF blocks raw image bodies and any JSON that contains the
  // literal "image/png" (including data URLs). Send bare base64 only.
  const res = await fetchImpl(uploadUrl, {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ data: screenshotBase64(screenshot) }),
  });
  if (!res.ok) throw new Error(await res.text());
}

async function uploadReplaySafely(
  uploadReplay: SubmitReportDeps["uploadReplay"],
  replayUploadUrl: string | undefined,
) {
  if (!uploadReplay || !replayUploadUrl) return;
  try {
    await uploadReplay(replayUploadUrl);
  } catch (err) {
    console.warn("closeloop: replay upload skipped", err);
  }
}

export async function submitReport(
  target: ReportTarget,
  payload: ReportPayload,
  deps: SubmitReportDeps,
): Promise<SubmittedReport> {
  const fetchImpl = deps.fetchImpl ?? fetch;
  const res = await fetchImpl(`${target.api}/v1/ingest/reports`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      "X-Closeloop-Key": target.key,
    },
    body: JSON.stringify({
      type: payload.type,
      message: payload.message,
      platform: "web",
      email: payload.email || target.email,
      user_id: target.userId,
      app_version: target.appVersion,
      context: buildReportContext(deps.context, payload.screenshotUnavailable),
    }),
  });
  if (!res.ok) throw new Error(await res.text());
  const data = await res.json();

  if (payload.screenshot && data.upload_url) {
    await uploadScreenshot(fetchImpl, data.upload_url, payload.screenshot);
  }
  await uploadReplaySafely(deps.uploadReplay, data.replay_upload_url);

  await fetchImpl(`${target.api}/v1/ingest/reports/${data.report_id}/complete`, {
    method: "POST",
    headers: { "X-Closeloop-Key": target.key },
  });
  return data as SubmittedReport;
}
