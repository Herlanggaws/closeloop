export type SentryRegion = "us" | "eu" | "custom";

export const SENTRY_US = "https://sentry.io";
export const SENTRY_EU = "https://de.sentry.io";

export function sentryBaseURL(region: SentryRegion, customURL: string): string {
  if (region === "eu") return SENTRY_EU;
  if (region === "custom") {
    const trimmed = customURL.trim().replace(/\/$/, "");
    return trimmed || SENTRY_US;
  }
  return SENTRY_US;
}

export function inferSentryRegion(baseURL: string): { region: SentryRegion; customURL: string } {
  const normalized = (baseURL || SENTRY_US).trim().replace(/\/$/, "");
  if (normalized === SENTRY_EU) return { region: "eu", customURL: "" };
  if (normalized === SENTRY_US || normalized === "") return { region: "us", customURL: "" };
  return { region: "custom", customURL: normalized };
}
