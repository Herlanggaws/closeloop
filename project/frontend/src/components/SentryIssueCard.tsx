import Link from "next/link";
import {
  displayStackFrames,
  formatFrameLocation,
  formatMatchChip,
  formatOtherReportsLabel,
  formatSentryStats,
  levelPillStyle,
  type TicketSentryLink,
} from "@/lib/sentry-enrich";
import { shortId } from "@/lib/tickets";

type SentryIssueCardProps = {
  link: TicketSentryLink;
};

export function SentryIssueCard({ link }: SentryIssueCardProps) {
  const chip = formatMatchChip(link.match, link.note);
  const level = levelPillStyle(link.level);
  const frames = displayStackFrames(link.frames, 5);
  const otherCount = link.other_tickets ?? link.other_ticket_ids?.length ?? 0;
  const otherIds = link.other_ticket_ids ?? [];

  return (
    <div className="flex w-full flex-col gap-4 rounded-xl border border-[#17171714] bg-white p-5">
      <div className="flex items-center justify-between gap-3">
        <div className="flex min-w-0 flex-wrap items-center gap-2">
          <span className="flex h-7 w-7 shrink-0 items-center justify-center rounded-md bg-[#362D59] font-ds-ui text-[11px] font-semibold text-white">
            ⌁
          </span>
          {link.short_id ? (
            <span className="font-ds-mono text-xs font-medium text-[#737373]">{link.short_id}</span>
          ) : null}
          {link.level ? (
            <span
              className="rounded px-1.5 py-0.5 font-ds-ui text-[11px] font-medium"
              style={{
                background: level.bg,
                color: level.text,
                boxShadow: `inset 0 0 0 1px ${level.border}`,
              }}
            >
              {link.level}
            </span>
          ) : null}
        </div>
        <span
          className={`inline-flex shrink-0 items-center gap-1.5 rounded-full px-2 py-0.5 font-ds-ui text-[11.5px] font-medium ${
            chip.tone === "matched"
              ? "bg-[#F0FDF4] text-[#16A34A]"
              : "bg-[#FFF7ED] text-[#EA6C0C]"
          }`}
        >
          <span aria-hidden>{chip.tone === "matched" ? "⛓" : "👥"}</span>
          {chip.label}
        </span>
      </div>

      <div className="flex flex-col gap-1.5">
        {link.title ? (
          <h3 className="font-ds-sans text-base font-medium tracking-[-0.2px] text-[#171717]">
            {link.title}
          </h3>
        ) : null}
        {link.culprit ? (
          <p className="font-ds-mono text-xs text-[#737373]">{link.culprit}</p>
        ) : null}
        <p className="font-ds-ui text-xs text-[#A3A3A3]">
          {formatSentryStats(link.events, link.users, link.first_release)}
        </p>
      </div>

      <div className="flex flex-col gap-2">
        <p className="font-ds-ui text-[11px] font-medium text-[#A3A3A3]">
          Stack trace · top 5 in-app frames
        </p>
        {frames.length === 0 ? (
          <p className="font-ds-ui text-xs text-[#A3A3A3]">No in-app frames stored for this issue.</p>
        ) : (
          <div className="overflow-hidden rounded-lg border border-[#17171714] bg-[#FAFAFA]">
            {frames.map((frame, index) => (
              <div
                key={`${frame.file}-${frame.line}-${index}`}
                className={`flex flex-col gap-0.5 px-3 py-2 ${
                  index < frames.length - 1 ? "border-b border-[#17171714]" : ""
                }`}
              >
                <div className="flex flex-wrap items-center gap-1.5">
                  <span className="font-ds-mono text-xs font-medium text-[#171717]">
                    {formatFrameLocation(frame.file, frame.line)}
                  </span>
                  {frame.function ? (
                    <span className="font-ds-ui text-xs text-[#737373]">in {frame.function}</span>
                  ) : null}
                </div>
                {frame.code ? (
                  <p className="font-ds-mono text-[11.5px] text-[#737373]">{frame.code}</p>
                ) : null}
              </div>
            ))}
          </div>
        )}
      </div>

      <div className="flex flex-wrap items-center justify-between gap-3 border-t border-[#17171714] pt-3">
        <div className="min-w-0 flex flex-wrap items-center gap-2 font-ds-ui text-[12.5px] font-medium text-[#266DF0]">
          {otherCount > 0 ? (
            <>
              <span className="text-[#266DF0]">⛓</span>
              <span className="text-[#266DF0]">{formatOtherReportsLabel(otherCount)}</span>
              {otherIds.map((id) => (
                <Link
                  key={id}
                  href={`/app/tickets/${id}`}
                  className="font-ds-mono text-[11px] text-[#266DF0] no-underline hover:underline"
                >
                  #{shortId(id)}
                </Link>
              ))}
            </>
          ) : (
            <span className="text-[#A3A3A3] font-normal">No other reports share this issue yet.</span>
          )}
        </div>
        {link.permalink ? (
          <a
            href={link.permalink}
            target="_blank"
            rel="noreferrer"
            className="inline-flex h-8 shrink-0 items-center gap-1.5 rounded-md border border-[#1717171F] bg-white px-3 font-ds-ui text-[13px] font-medium text-[#171717] no-underline shadow-[0_4px_4px_#1717170A] hover:bg-[#FAFAFA]"
          >
            ↗ Open in Sentry
          </a>
        ) : null}
      </div>
    </div>
  );
}

export function SentryTabEmptyState() {
  return (
    <div className="flex flex-col items-center gap-2.5 rounded-xl border border-[#17171714] bg-white px-8 py-10 text-center">
      <span className="flex h-9 w-9 items-center justify-center rounded-full bg-[#F5F5F5] text-[#737373]">
        ⌁
      </span>
      <p className="font-ds-ui text-sm font-medium text-[#171717]">No Sentry error linked yet</p>
      <p className="max-w-md font-ds-ui text-[12.5px] text-[#737373]">
        Add an auth token in Integrations → Sentry to show stack traces
      </p>
      <Link
        href="/app/settings/integrations"
        className="inline-flex items-center gap-1 font-ds-ui text-[12.5px] font-medium text-[#266DF0] no-underline"
      >
        Open Integrations →
      </Link>
    </div>
  );
}