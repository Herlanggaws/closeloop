// Ticket detail → Linked sidebar: the Auto PR row.
// While Auto PR is hidden (AUTO_PR_VISIBLE=false, D-24) the row says "Coming soon"
// and offers no Run button, so nobody can start a paid run from the ticket page.

export type LatestAutoprRun = {
  status: string;
  pr_url?: string;
  error?: string;
} | null;

export type AutoprLinkedRow = {
  title: string;
  subtitle: string;
  actionLabel?: string;
  showRunDetails: boolean;
};

export function autoprLinkedRow(
  visible: boolean,
  latest: LatestAutoprRun,
  busy: boolean,
): AutoprLinkedRow {
  if (!visible) {
    return { title: "Auto PR", subtitle: "Coming soon", showRunDetails: false };
  }
  return {
    title: latest?.pr_url
      ? "Pull request ready"
      : latest
        ? `Auto PR · ${latest.status}`
        : "No pull request yet",
    subtitle: "Auto PR · 1 credit per run",
    actionLabel: busy ? "…" : "Run",
    showRunDetails: true,
  };
}
