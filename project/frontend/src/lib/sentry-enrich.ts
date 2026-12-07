import type { IntegrationConfig } from "@/lib/tickets";

export type TicketSentryFrame = {
  file?: string;
  function?: string;
  line?: number;
  code?: string;
};

export type TicketSentryLink = {
  short_id?: string;
  title?: string;
  culprit?: string;
  level?: string;
  match?: string;
  events?: number;
  users?: number;
  first_release?: string;
  permalink?: string;
  frames?: TicketSentryFrame[];
  note?: string;
  other_tickets?: number;
  other_ticket_ids?: string[];
};

export type MatchChipTone = "matched" | "probable";

export function hasSentryAuthToken(integrations: IntegrationConfig[] | undefined): boolean {
  const raw = integrations?.find((i) => i.provider === "sentry")?.config;
  let token = "";
  if (typeof raw === "string") {
    try {
      const parsed = JSON.parse(raw) as Record<string, unknown>;
      if (typeof parsed.token === "string") token = parsed.token.trim();
    } catch {
      return false;
    }
  } else if (raw && typeof raw === "object" && typeof (raw as Record<string, unknown>).token === "string") {
    token = String((raw as Record<string, unknown>).token).trim();
  }
  return token.length > 0;
}

export function maxSentryUsers(links: TicketSentryLink[] | undefined): number {
  if (!links?.length) return 0;
  let max = 0;
  for (const link of links) {
    if (typeof link.users === "number" && link.users > max) max = link.users;
  }
  return max;
}

export function primarySentryLink(links: TicketSentryLink[] | undefined): TicketSentryLink | undefined {
  if (!links?.length) return undefined;
  return links.find((l) => l.match === "event_id") ?? links[0];
}

export function formatMatchChip(
  match: string | undefined,
  note: string | undefined,
): { label: string; tone: MatchChipTone } {
  if (match === "event_id") {
    return { label: "Matched by event ID", tone: "matched" };
  }
  if (note?.trim()) {
    return { label: formatProbableMatchNote(note), tone: "probable" };
  }
  return { label: "Probable match", tone: "probable" };
}

export function formatProbableMatchNote(note: string): string {
  const trimmed = note.trim();
  const match = /^probable match:\s*(.*)$/i.exec(trimmed);
  if (match) {
    const detail = match[1].replace(/\bthe report\b/gi, "report");
    return `Probable match: ${detail}`;
  }
  return trimmed.charAt(0).toUpperCase() + trimmed.slice(1);
}

export function formatSentryStats(
  events: number | undefined,
  users: number | undefined,
  firstRelease: string | undefined,
): string {
  const parts: string[] = [];
  if (typeof events === "number") parts.push(`${events.toLocaleString()} events`);
  if (typeof users === "number") parts.push(`${users.toLocaleString()} users`);
  if (firstRelease?.trim()) {
    parts.push(`first seen in ${firstRelease.trim()}`);
  }
  return parts.join(" · ");
}

export function formatFrameLocation(file: string | undefined, line: number | undefined): string {
  const path = (file || "unknown").replace(/^\/+/, "");
  if (typeof line === "number" && line > 0) {
    return `${path}:${line}`;
  }
  return path;
}

export function formatOtherReportsLabel(count: number): string {
  const n = Math.max(0, Math.floor(count));
  if (n === 1) return "1 other report links to this error";
  return `${n} other reports link to this error`;
}

export function sentrySidebarUsersSubtitle(users: number | undefined): string {
  if (typeof users === "number" && users > 0) {
    return `Sentry · ${users.toLocaleString()} users affected`;
  }
  return "Sentry · open related error";
}

export function sentryInboxBadgeLabel(users: number): string {
  return `Sentry · ${users.toLocaleString()}`;
}

export function levelPillStyle(level: string | undefined): { bg: string; text: string; border: string } {
  const key = (level || "error").toLowerCase();
  switch (key) {
    case "fatal":
    case "error":
      return { bg: "#FEF2F2", text: "#DA314A", border: "#DA314A33" };
    case "warning":
      return { bg: "#FFF7ED", text: "#EA6C0C", border: "#EA6C0C33" };
    case "info":
      return { bg: "#EFF6FF", text: "#266DF0", border: "#266DF033" };
    default:
      return { bg: "#F5F5F5", text: "#737373", border: "#1717171F" };
  }
}

export function displayStackFrames(frames: TicketSentryFrame[] | undefined, limit = 5): TicketSentryFrame[] {
  if (!frames?.length) return [];
  return frames.slice(0, limit);
}