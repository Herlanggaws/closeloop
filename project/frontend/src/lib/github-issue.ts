import type { TicketEvent } from "./tickets.ts";

export function githubIssueFromEvents(
  events: TicketEvent[] | undefined,
): { url: string; number: number | null } {
  const ev = [...(events || [])].reverse().find((e) => e.kind === "github_issue_created");
  if (!ev) return { url: "", number: null };
  try {
    const payload =
      typeof ev.payload === "string"
        ? (JSON.parse(ev.payload) as { html_url?: string; number?: number })
        : (ev.payload as { html_url?: string; number?: number } | null);
    const url = payload?.html_url || "";
    const number = typeof payload?.number === "number" ? payload.number : null;
    return { url, number };
  } catch {
    return { url: "", number: null };
  }
}