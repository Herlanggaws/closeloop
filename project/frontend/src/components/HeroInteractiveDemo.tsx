"use client";

import { useEffect, useState } from "react";

export type DemoType = "Bug" | "Idea" | "Question";
export type DemoStatus = "Open" | "In progress" | "Fixed";
export type DemoPlatform = "Web" | "iOS" | "Android";

export type DemoReport = {
  id: number;
  type: DemoType;
  title: string;
  reporter: string;
  platform: DemoPlatform;
  meta: string;
  reportersCount?: number;
  initialStatus: DemoStatus;
  time: string;
  prompt: string;
  listSummary: string;
  contextLines: [string, string, string];
  editFile: string;
  editSummary: string;
  fixNote: string;
  notifySummary: string;
  toastBody: string;
};

export const HERO_REPORTS: DemoReport[] = [
  {
    id: 142,
    type: "Bug",
    title: "Transaction filter doesn't refresh after changing dates",
    reporter: "Rina",
    platform: "Web",
    meta: "Rina · Web · Safari 18 · v2.4.1",
    reportersCount: 3,
    initialStatus: "Open",
    time: "2m",
    prompt: "fix the newest bug from users",
    listSummary: "3 open bugs · newest #142 from Rina, 2 min ago",
    contextLines: [
      "Filter doesn't refresh after changing dates",
      "Safari 18 · /transactions?range=7d · v2.4.1 · screenshot attached",
      "Sentry: TypeError in useFilteredTransactions",
    ],
    editFile: "Edit src/transactions/useFilter.ts",
    editSummary: "+4 −1 re-run query when dateRange changes",
    fixNote: "Filters now refresh when you change dates.",
    notifySummary: "→ 3 reporters notified by email and in-app banner",
    toastBody: "Hi Rina, filters now refresh when you change dates. Thanks for reporting it!",
  },
  {
    id: 139,
    type: "Bug",
    title: "Save button does nothing when offline",
    reporter: "Dimas",
    platform: "Android",
    meta: "Dimas · Android 14 · Pixel 7 · build 241",
    initialStatus: "In progress",
    time: "18m",
    prompt: "fix #139 save button when offline",
    listSummary: "3 open bugs · selected #139 from Dimas, 18 min ago",
    contextLines: [
      "Save button does nothing when offline",
      "Android 14 · Pixel 7 · build 241 · network offline",
      "Sentry: NetworkError swallowed in SaveDraftAction",
    ],
    editFile: "Edit app/src/editor/SaveDraftAction.kt",
    editSummary: "+12 −2 queue draft locally & show offline toast",
    fixNote: "Edits now queue offline and sync when you're back.",
    notifySummary: "→ Dimas notified by email and in-app banner",
    toastBody: "Hi Dimas, edits now save locally while offline and sync automatically!",
  },
  {
    id: 135,
    type: "Idea",
    title: "Export budgets to Google Sheets",
    reporter: "Ayu",
    platform: "iOS",
    meta: "Ayu · iOS 18 · v2.4.0",
    reportersCount: 12,
    initialStatus: "Open",
    time: "1h",
    prompt: "ship top-voted idea #135 sheets export",
    listSummary: "12 reporters want #135 · requested by Ayu, 1h ago",
    contextLines: [
      "Export budgets to Google Sheets",
      "iOS 18 · v2.4.0 · 12 upvotes on Public Board",
      "Screen: /budgets/monthly · CSV export already exists",
    ],
    editFile: "Edit src/budgets/exportSheets.ts",
    editSummary: "+28 −0 add one-click Google Sheets export action",
    fixNote: "You can now export any budget straight to Google Sheets.",
    notifySummary: "→ 12 voters notified by email and in-app banner",
    toastBody: "Hi Ayu, Google Sheets export is live in Budgets. Thanks for the idea!",
  },
  {
    id: 131,
    type: "Question",
    title: "How do I split a shared expense?",
    reporter: "guest",
    platform: "Web",
    meta: "guest · Web · Chrome 131",
    initialStatus: "Open",
    time: "3h",
    prompt: "answer #131 and add inline split hint",
    listSummary: "Open question #131 from guest, 3h ago",
    contextLines: [
      "How do I split a shared expense?",
      "Web · Chrome 131 · /expenses/new · 0 errors",
      "User hovered Save 4× without noticing Split tab",
    ],
    editFile: "Edit src/expenses/ExpenseModal.tsx",
    editSummary: "+9 −1 surface Split toggle next to amount field",
    fixNote: "Added a Split toggle right beside the amount input.",
    notifySummary: "→ Reporter notified by in-app banner on next visit",
    toastBody: "Hi there, you can now tap 'Split' right next to the expense amount!",
  },
  {
    id: 128,
    type: "Bug",
    title: "Chart labels overlap on small screens",
    reporter: "Bayu",
    platform: "iOS",
    meta: "Bayu · iOS 18 · iPhone SE",
    initialStatus: "Fixed",
    time: "5h",
    prompt: "inspect fixed bug #128 chart labels",
    listSummary: "Bug #128 from Bayu · marked Fixed 5h ago",
    contextLines: [
      "Chart labels overlap on small screens",
      "iOS 18 · iPhone SE (375px) · screenshot attached",
      "Layout: X-axis ticks collided below 400px width",
    ],
    editFile: "Edit src/charts/AxisTicks.tsx",
    editSummary: "+6 −2 auto-thin tick labels under 420px",
    fixNote: "Chart labels now space cleanly on compact screens.",
    notifySummary: "→ Bayu notified by email and in-app banner",
    toastBody: "Hi Bayu, chart labels now fit cleanly on iPhone SE. Thanks for reporting!",
  },
  {
    id: 124,
    type: "Bug",
    title: "Category icons missing after update",
    reporter: "Sari",
    platform: "Android",
    meta: "Sari · Android 13 · v2.3.9",
    initialStatus: "Fixed",
    time: "1d",
    prompt: "inspect fixed bug #124 category icons",
    listSummary: "Bug #124 from Sari · marked Fixed 1d ago",
    contextLines: [
      "Category icons missing after update",
      "Android 13 · v2.3.9 · cache migration race",
      "Sentry: AssetNotFoundException icon_groceries.svg",
    ],
    editFile: "Edit app/src/assets/IconCache.kt",
    editSummary: "+8 −3 invalidate stale icon manifest on upgrade",
    fixNote: "Category icons reload cleanly after app updates.",
    notifySummary: "→ Sari notified by email and in-app banner",
    toastBody: "Hi Sari, category icons are back after updating. Thanks for flagging it!",
  },
];

const TYPE_OPTIONS: ("All" | DemoType)[] = ["All", "Bug", "Idea", "Question"];
const STATUS_OPTIONS: ("All" | DemoStatus)[] = ["All", "Open", "In progress", "Fixed"];
const PLATFORM_OPTIONS: ("All" | DemoPlatform)[] = ["All", "Web", "iOS", "Android"];

export function filterHeroReports(
  reports: DemoReport[],
  typeFilter: "All" | DemoType,
  statusFilter: "All" | DemoStatus,
  platformFilter: "All" | DemoPlatform,
  fixedIds: ReadonlySet<number>,
): DemoReport[] {
  return reports.filter((r) => {
    const liveStatus: DemoStatus = fixedIds.has(r.id) ? "Fixed" : r.initialStatus;
    if (typeFilter !== "All" && r.type !== typeFilter) return false;
    if (statusFilter !== "All" && liveStatus !== statusFilter) return false;
    if (platformFilter !== "All" && r.platform !== platformFilter) return false;
    return true;
  });
}

const TYPE_BADGE_STYLES: Record<DemoType, { bg: string; text: string }> = {
  Bug: { bg: "bg-[#FEF2F2]", text: "text-[#DA314A]" },
  Idea: { bg: "bg-[#FAF5FF]", text: "text-[#9333EA]" },
  Question: { bg: "bg-[#F5F5F5]", text: "text-[#737373]" },
};

const STATUS_DOT_COLOR: Record<DemoStatus, string> = {
  Open: "bg-[#266DF0]",
  "In progress": "bg-[#EA6C0C]",
  Fixed: "bg-[#16A34A]",
};

function nextOption<T>(options: readonly T[], current: T): T {
  return options[(options.indexOf(current) + 1) % options.length];
}

export function HeroInteractiveDemo() {
  const [selectedId, setSelectedId] = useState<number>(HERO_REPORTS[0].id);
  const [typeFilter, setTypeFilter] = useState<"All" | DemoType>("All");
  const [statusFilter, setStatusFilter] = useState<"All" | DemoStatus>("All");
  const [platformFilter, setPlatformFilter] = useState<"All" | DemoPlatform>("All");
  const [fixedIds, setFixedIds] = useState<Set<number>>(() => new Set());
  const [hovered, setHovered] = useState(false);
  const [runKey, setRunKey] = useState(0);

  // Terminal animation phase:
  // typedChars: 0..prompt.length, visibleSteps: 0..4 (step 4 = mark_fixed complete -> toast appears)
  const [typedChars, setTypedChars] = useState<number>(HERO_REPORTS[0].prompt.length);
  const [visibleSteps, setVisibleSteps] = useState<number>(4);
  const [reducedMotion, setReducedMotion] = useState(false);

  const selected = HERO_REPORTS.find((r) => r.id === selectedId) ?? HERO_REPORTS[0];

  useEffect(() => {
    const mq = window.matchMedia("(prefers-reduced-motion: reduce)");
    const sync = () => setReducedMotion(mq.matches);
    sync();
    mq.addEventListener("change", sync);
    return () => mq.removeEventListener("change", sync);
  }, []);

  // Kick off typing + streaming animation on mount and whenever selected report or runKey changes
  useEffect(() => {
    if (reducedMotion) {
      setTypedChars(selected.prompt.length);
      setVisibleSteps(4);
      setFixedIds((prev) => new Set(prev).add(selected.id));
      return;
    }

    setTypedChars(0);
    setVisibleSteps(0);
  }, [selected.id, selected.prompt.length, runKey, reducedMotion]);

  // Step 1: type out the prompt character by character
  useEffect(() => {
    if (reducedMotion) return;
    if (typedChars >= selected.prompt.length) return;

    const timer = window.setTimeout(() => {
      setTypedChars((c) => Math.min(selected.prompt.length, c + 1));
    }, 52);
    return () => window.clearTimeout(timer);
  }, [typedChars, selected.prompt.length, reducedMotion]);

  // Step 2: reveal MCP tool calls sequentially once prompt finishes typing
  useEffect(() => {
    if (reducedMotion) return;
    if (typedChars < selected.prompt.length) return;
    if (visibleSteps >= 4) return;

    const delays = [550, 1050, 1150, 1100];
    const timer = window.setTimeout(() => {
      const next = visibleSteps + 1;
      setVisibleSteps(next);
      if (next === 4) {
        setFixedIds((prev) => new Set(prev).add(selected.id));
      }
    }, delays[visibleSteps] ?? 1000);
    return () => window.clearTimeout(timer);
  }, [typedChars, selected.prompt.length, visibleSteps, reducedMotion, selected.id]);

  // Step 3: loop automatically to the next report after the toast displays
  useEffect(() => {
    if (reducedMotion || hovered) return;
    if (visibleSteps < 4) return;

    const timer = window.setTimeout(() => {
      const idx = HERO_REPORTS.findIndex((r) => r.id === selected.id);
      const nextReport = HERO_REPORTS[(idx + 1) % HERO_REPORTS.length];
      setFixedIds((prev) => {
        const next = new Set(prev);
        next.delete(nextReport.id);
        return next;
      });
      setSelectedId(nextReport.id);
      setRunKey((k) => k + 1);
    }, 5200);
    return () => window.clearTimeout(timer);
  }, [visibleSteps, hovered, reducedMotion, selected.id]);

  const filteredReports = filterHeroReports(
    HERO_REPORTS,
    typeFilter,
    statusFilter,
    platformFilter,
    fixedIds,
  );

  const isTyping = !reducedMotion && typedChars < selected.prompt.length;
  const isRunning = !reducedMotion && visibleSteps < 4;
  const isComplete = visibleSteps >= 4;

  function selectReport(id: number) {
    setFixedIds((prev) => {
      const next = new Set(prev);
      next.delete(id);
      return next;
    });
    setSelectedId(id);
    setRunKey((k) => k + 1);
  }

  function resetFilters() {
    setTypeFilter("All");
    setStatusFilter("All");
    setPlatformFilter("All");
  }

  const hasActiveFilter = typeFilter !== "All" || statusFilter !== "All" || platformFilter !== "All";

  return (
    <div
      className="w-full"
      onMouseEnter={() => setHovered(true)}
      onMouseLeave={() => setHovered(false)}
      onFocus={() => setHovered(true)}
      onBlur={() => setHovered(false)}
    >
      {/* Native mobile layout (< 640px): full-size readable text & thumb-friendly tap targets */}
      <div className="flex flex-col gap-3 w-full sm:hidden pb-4">
        {/* Mobile Inbox card */}
        <div className="w-full rounded-[14px] bg-[#FFFFFF] [outline:1px_solid_#17171714] [box-shadow:0px_12px_32px_#1717170F] overflow-hidden">
          <div className="flex items-center justify-between gap-2 px-3.5 py-2.5 bg-[#FAFAFA] border-b border-[#17171714]">
            <div className="flex items-center gap-1.5 overflow-x-auto no-scrollbar">
              <button
                type="button"
                onClick={() => setTypeFilter((v) => nextOption(TYPE_OPTIONS, v))}
                className={`h-[30px] px-2.5 rounded-[7px] text-[12px] font-ds-ui font-medium whitespace-nowrap shrink-0 cursor-pointer transition-colors ${
                  typeFilter !== "All"
                    ? "bg-[#171717] text-[#FFFFFF]"
                    : "bg-[#FFFFFF] text-[#171717] [outline:1px_solid_#1717171F]"
                }`}
              >
                {typeFilter === "All" ? "All types" : typeFilter}
              </button>
              <button
                type="button"
                onClick={() => setStatusFilter((v) => nextOption(STATUS_OPTIONS, v))}
                className={`h-[30px] px-2.5 rounded-[7px] text-[12px] font-ds-ui font-medium whitespace-nowrap shrink-0 cursor-pointer transition-colors ${
                  statusFilter !== "All"
                    ? "bg-[#171717] text-[#FFFFFF]"
                    : "bg-[#FFFFFF] text-[#171717] [outline:1px_solid_#1717171F]"
                }`}
              >
                {statusFilter === "All" ? "All statuses" : statusFilter}
              </button>
              <button
                type="button"
                onClick={() => setPlatformFilter((v) => nextOption(PLATFORM_OPTIONS, v))}
                className={`h-[30px] px-2.5 rounded-[7px] text-[12px] font-ds-ui font-medium whitespace-nowrap shrink-0 cursor-pointer transition-colors ${
                  platformFilter !== "All"
                    ? "bg-[#171717] text-[#FFFFFF]"
                    : "bg-[#FFFFFF] text-[#171717] [outline:1px_solid_#1717171F]"
                }`}
              >
                {platformFilter === "All" ? "All platforms" : platformFilter}
              </button>
              {hasActiveFilter && (
                <button
                  type="button"
                  onClick={resetFilters}
                  className="text-[11px] font-ds-ui text-[#737373] px-1.5 shrink-0 cursor-pointer"
                >
                  Reset
                </button>
              )}
            </div>
          </div>

          <div className="divide-y divide-[#17171714]">
            {filteredReports.length === 0 ? (
              <div className="py-8 px-4 text-center flex flex-col items-center gap-2">
                <p className="text-[13px] font-ds-ui text-[#171717]">No reports match these filters</p>
                <button
                  type="button"
                  onClick={resetFilters}
                  className="text-[12px] font-ds-ui font-medium text-[#266DF0] cursor-pointer"
                >
                  Reset filters
                </button>
              </div>
            ) : (
              filteredReports.slice(0, 4).map((report) => {
                const isSelected = report.id === selected.id;
                const liveStatus: DemoStatus = fixedIds.has(report.id)
                  ? "Fixed"
                  : report.initialStatus;
                const badge = TYPE_BADGE_STYLES[report.type];
                return (
                  <button
                    key={`m-${report.id}`}
                    type="button"
                    onClick={() => selectReport(report.id)}
                    className={`relative w-full px-3.5 py-3 flex flex-col gap-1.5 text-left cursor-pointer transition-colors ${
                      isSelected ? "bg-[#F5F5F5]" : "bg-[#FFFFFF] active:bg-[#FAFAFA]"
                    }`}
                  >
                    <span
                      aria-hidden="true"
                      className={`absolute left-0 top-0 bottom-0 w-[3px] transition-opacity ${
                        isSelected ? "bg-[#171717] opacity-100" : "opacity-0"
                      }`}
                    />
                    <div className="w-full flex items-center justify-between gap-2">
                      <span
                        className={`px-1.5 py-0.5 rounded-[4px] text-[10.5px] font-ds-ui font-medium ${badge.bg} ${badge.text}`}
                      >
                        {report.type}
                      </span>
                      <div className="flex items-center gap-2">
                        <span className="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-full bg-[#FFFFFF] [outline:1px_solid_#1717171A] text-[10.5px] font-ds-ui font-medium text-[#171717]">
                          <span className={`w-[5px] h-[5px] rounded-full ${STATUS_DOT_COLOR[liveStatus]}`} />
                          {liveStatus}
                        </span>
                        <span className="text-[10.5px] font-ds-mono text-[#A3A3A3]">{report.time}</span>
                      </div>
                    </div>
                    <div className="text-[13.5px]/[18px] font-ds-ui font-medium text-[#171717] tracking-[-0.15px]">
                      {report.title}
                    </div>
                    <div className="text-[11.5px] font-ds-ui text-[#737373]">{report.meta}</div>
                  </button>
                );
              })
            )}
          </div>
        </div>

        {/* Mobile Claude Code Terminal */}
        <div className="w-full rounded-[14px] bg-[#0A0A0A] [outline:1px_solid_#FFFFFF1A] [box-shadow:0px_16px_36px_#1717172E] overflow-hidden">
          <div className="flex items-center justify-between px-3.5 py-2.5 border-b border-[#FFFFFF1A]">
            <span className="text-[11.5px] font-ds-mono text-[#FFFFFFB3]">
              Claude Code · your-saas
            </span>
            <span className="inline-flex items-center gap-1.5 text-[10.5px] font-ds-mono text-[#22C55E]">
              <span className="w-[5px] h-[5px] rounded-full bg-[#22C55E] animate-status-pulse" />
              MCP live
            </span>
          </div>
          <div className="p-3.5 flex flex-col gap-3 font-ds-mono text-[12px]/[18px] min-h-[210px]">
            <div className="text-[#FFFFFF] font-medium break-words">
              &gt; {selected.prompt.slice(0, typedChars)}
              {(isTyping || isRunning) && (
                <span
                  aria-hidden="true"
                  className="inline-block w-[6px] h-[12px] ml-[2px] align-[-2px] bg-[#FFFFFF] animate-cursor-blink"
                />
              )}
            </div>
            {visibleSteps >= 1 && (
              <div key={`m-${selected.id}-${runKey}-1`} className="flex flex-col gap-0.5 animate-terminal-step">
                <div className="text-[#FFFFFF] font-medium">● saidloop.list_open_feedback()</div>
                <div className="text-[#FFFFFF8C] pl-3 break-words">{selected.listSummary}</div>
              </div>
            )}
            {visibleSteps >= 2 && (
              <div key={`m-${selected.id}-${runKey}-2`} className="flex flex-col gap-0.5 animate-terminal-step">
                <div className="text-[#FFFFFF] font-medium">● saidloop.get_feedback_context({selected.id})</div>
                <div className="text-[#FFFFFF8C] pl-3 break-words">{selected.contextLines[1]}</div>
              </div>
            )}
            {visibleSteps >= 3 && (
              <div key={`m-${selected.id}-${runKey}-3`} className="flex flex-col gap-0.5 animate-terminal-step">
                <div className="text-[#FFFFFF] font-medium">● {selected.editFile}</div>
                <div className="text-[#FFFFFF8C] pl-3 break-words">{selected.editSummary}</div>
              </div>
            )}
            {visibleSteps >= 4 && (
              <div key={`m-${selected.id}-${runKey}-4`} className="flex flex-col gap-0.5 animate-terminal-step">
                <div className="text-[#22C55E] font-medium">● saidloop.mark_fixed({selected.id})</div>
                <div className="text-[#FFFFFF8C] pl-3 break-words">{selected.notifySummary}</div>
              </div>
            )}
          </div>
        </div>

        {/* Mobile Reporter Notified Toast */}
        {isComplete && (
          <div
            key={`m-toast-${selected.id}-${runKey}`}
            className="w-full rounded-[12px] bg-[#FFFFFF] [outline:1px_solid_#17171714] [box-shadow:0px_10px_28px_#17171714] p-3.5 flex flex-col gap-2 animate-toast-pop"
          >
            <div className="flex items-center gap-2.5">
              <div className="w-[26px] h-[26px] shrink-0 rounded-full bg-[#F0FDF4] flex items-center justify-center text-[#16A34A] text-[12px] font-bold">
                ✓
              </div>
              <div className="min-w-0 flex-1">
                <div className="text-[13px] font-ds-ui font-semibold text-[#171717]">
                  Your report was fixed
                </div>
                <div className="text-[11px] font-ds-ui text-[#A3A3A3]">Your SaaS · just now</div>
              </div>
            </div>
            <div className="text-[12.5px]/[18px] font-ds-ui text-[#737373]">{selected.toastBody}</div>
          </div>
        )}
      </div>

      {/* Desktop / tablet scaled S-01 canvas (>= 640px) */}
      <div className="hidden sm:block @container relative w-full max-w-[1280px] aspect-[1280/600] overflow-hidden">
        <div className="absolute left-0 top-0 origin-top-left [--fit-width:100cqw] w-[1280px] h-[600px] [scale:min(1,tan(atan2(var(--fit-width),1280px)))]">
          <div className="relative h-full w-full">
      {/* App Window (Interactive Inbox) */}
      <div
        data-pencil-name="App Window"
        className="box-border w-[780px] h-[540px] [box-shadow:0px_24px_60px_#17171714] absolute left-0 top-0 sm:top-[48px] flex flex-col gap-0 justify-start items-start bg-[#FFFFFF] [outline:1px_solid_#17171714] [outline-offset:-0.5px] rounded-[16px_16px_0px_0px] overflow-hidden [z-index:0]"
      >
        <div
          data-pencil-name="Window Bar"
          className="box-border w-[780px] h-[43.5px] shrink-0 flex flex-row gap-[16px] p-[0px_16px] justify-between items-center bg-[#FAFAFA] [border-width:0px_0px_1px_0px] [border-style:solid] [border-color:#17171714] [margin:0px_0px_-0.5px_0px]"
        >
          <div className="flex flex-row gap-[16px] items-center">
            <div
              data-pencil-name="Dots"
              className="box-border w-fit shrink-0 h-fit flex flex-row gap-[6px] justify-start items-start"
            >
              <div className="box-border w-[10px] shrink-0 h-[10px] bg-[#E5E5E5] rounded-[50%]" />
              <div className="box-border w-[10px] shrink-0 h-[10px] bg-[#E5E5E5] rounded-[50%]" />
              <div className="box-border w-[10px] shrink-0 h-[10px] bg-[#E5E5E5] rounded-[50%]" />
            </div>
            <div
              data-pencil-name="Filters"
              className="box-border w-fit shrink-0 h-fit flex flex-row gap-[6px] justify-start items-center"
            >
              <button
                type="button"
                data-pencil-name="Type"
                onClick={() => setTypeFilter((v) => nextOption(TYPE_OPTIONS, v))}
                title="Click to filter by report type"
                className={`box-border w-fit shrink-0 h-[28px] flex flex-row gap-[6px] p-[0px_8px] justify-start items-center rounded-[6px] cursor-pointer transition-colors ${
                  typeFilter !== "All"
                    ? "bg-[#171717] text-[#FFFFFF] [outline:1px_solid_#171717]"
                    : "bg-[#FFFFFF] text-[#171717] [outline:1px_solid_#1717171F] hover:bg-[#F5F5F5]"
                } [outline-offset:-0.5px]`}
              >
                <span className="text-[12px]/[normal] font-ds-ui font-medium whitespace-nowrap">
                  {typeFilter === "All" ? "All types" : typeFilter}
                </span>
              </button>
              <button
                type="button"
                data-pencil-name="Status"
                onClick={() => setStatusFilter((v) => nextOption(STATUS_OPTIONS, v))}
                title="Click to filter by status"
                className={`box-border w-fit shrink-0 h-[28px] flex flex-row gap-[6px] p-[0px_8px] justify-start items-center rounded-[6px] cursor-pointer transition-colors ${
                  statusFilter !== "All"
                    ? "bg-[#171717] text-[#FFFFFF] [outline:1px_solid_#171717]"
                    : "bg-[#FFFFFF] text-[#171717] [outline:1px_solid_#1717171F] hover:bg-[#F5F5F5]"
                } [outline-offset:-0.5px]`}
              >
                <span className="text-[12px]/[normal] font-ds-ui font-medium whitespace-nowrap">
                  {statusFilter === "All" ? "All statuses" : statusFilter}
                </span>
              </button>
              <button
                type="button"
                data-pencil-name="Platform"
                onClick={() => setPlatformFilter((v) => nextOption(PLATFORM_OPTIONS, v))}
                title="Click to filter by platform"
                className={`box-border w-fit shrink-0 h-[28px] flex flex-row gap-[6px] p-[0px_8px] justify-start items-center rounded-[6px] cursor-pointer transition-colors ${
                  platformFilter !== "All"
                    ? "bg-[#171717] text-[#FFFFFF] [outline:1px_solid_#171717]"
                    : "bg-[#FFFFFF] text-[#171717] [outline:1px_solid_#1717171F] hover:bg-[#F5F5F5]"
                } [outline-offset:-0.5px]`}
              >
                <span className="text-[12px]/[normal] font-ds-ui font-medium whitespace-nowrap">
                  {platformFilter === "All" ? "All platforms" : platformFilter}
                </span>
              </button>
              {hasActiveFilter && (
                <button
                  type="button"
                  onClick={resetFilters}
                  className="text-[11px] font-ds-ui text-[#737373] hover:text-[#171717] px-1.5 py-1 cursor-pointer transition-colors"
                >
                  Reset
                </button>
              )}
            </div>
          </div>
          <div className="flex items-center gap-1.5 text-[11px] font-ds-mono text-[#737373] pr-1">
            <span className="inline-block w-[6px] h-[6px] rounded-full bg-[#22C55E] animate-status-pulse" />
            <span>Click any report to run AI fix</span>
          </div>
        </div>

        <div
          data-pencil-name="Inbox"
          role="listbox"
          aria-label="Interactive demo inbox reports"
          className="box-border w-full [flex:1_1_0] flex flex-col gap-0 justify-start items-start overflow-y-auto"
        >
          {filteredReports.length === 0 ? (
            <div className="w-full flex-1 flex flex-col items-center justify-center gap-2 text-center px-6 py-12">
              <p className="text-[14px] font-ds-ui font-medium text-[#171717]">
                No reports match these filters
              </p>
              <button
                type="button"
                onClick={resetFilters}
                className="text-[12px] font-ds-ui font-medium text-[#266DF0] hover:underline cursor-pointer"
              >
                Reset filters
              </button>
            </div>
          ) : (
            filteredReports.map((report) => {
              const isSelected = report.id === selected.id;
              const liveStatus: DemoStatus = fixedIds.has(report.id)
                ? "Fixed"
                : report.initialStatus;
              const badge = TYPE_BADGE_STYLES[report.type];
              return (
                <button
                  key={report.id}
                  type="button"
                  role="option"
                  aria-selected={isSelected}
                  data-pencil-name={report.title}
                  onClick={() => selectReport(report.id)}
                  className={`group relative box-border w-[780px] h-[62.5px] shrink-0 flex flex-row gap-[14px] p-[14px_20px] justify-start items-center text-left cursor-pointer transition-colors duration-150 [border-width:0px_0px_1px_0px] [border-style:solid] [border-color:#17171714] [margin:0px_0px_-0.5px_0px] focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-[-2px] focus-visible:outline-[#171717] ${
                    isSelected ? "bg-[#F5F5F5]" : "bg-transparent hover:bg-[#FAFAFA]"
                  }`}
                >
                  {/* Active / hover left indicator */}
                  <span
                    aria-hidden="true"
                    className={`absolute left-0 top-0 bottom-0 w-[3px] transition-opacity duration-150 ${
                      isSelected
                        ? "bg-[#171717] opacity-100"
                        : "bg-[#A3A3A3] opacity-0 group-hover:opacity-60"
                    }`}
                  />
                  <div
                    data-pencil-name="Type"
                    className={`box-border w-fit shrink-0 h-fit flex flex-row gap-0 p-[2px_6px] justify-start items-start ${badge.bg} [outline:1px_solid_#00000014] [outline-offset:-0.5px] rounded-[4px]`}
                  >
                    <div
                      className={`text-[11px]/[normal] box-border ${badge.text} font-ds-ui font-medium text-left whitespace-nowrap`}
                    >
                      {report.type}
                    </div>
                  </div>
                  <div
                    data-pencil-name="Text"
                    className="box-border [flex:1_1_0] min-w-0 h-fit flex flex-col gap-[3px] justify-start items-start"
                  >
                    <div className="flex items-center gap-2 max-w-full">
                      <span
                        data-pencil-name="Title"
                        className="text-[14px]/[normal] box-border text-[#171717] font-ds-ui font-medium tracking-[-0.2px] text-left whitespace-nowrap truncate transition-transform duration-150 group-hover:translate-x-[2px]"
                      >
                        {report.title}
                      </span>
                      <span
                        className={`text-[10px] font-ds-mono px-1.5 py-0.5 rounded bg-[#171717] text-[#FFFFFF] whitespace-nowrap transition-opacity duration-150 ${
                          isSelected
                            ? "opacity-100"
                            : "opacity-0 group-hover:opacity-100"
                        }`}
                      >
                        {isSelected ? "Active in terminal" : "Run in Claude Code →"}
                      </span>
                    </div>
                    <div
                      data-pencil-name="Meta"
                      className="text-[12px]/[normal] box-border text-[#A3A3A3] font-ds-ui font-normal text-left whitespace-nowrap"
                    >
                      {report.meta}
                    </div>
                  </div>
                  {report.reportersCount !== undefined && (
                    <div
                      data-pencil-name="Reporters"
                      className="box-border w-fit shrink-0 h-fit flex flex-row gap-[4px] justify-start items-center"
                    >
                      <svg
                        viewBox="0 0 16 16"
                        fill="none"
                        stroke="#A3A3A3"
                        strokeWidth="1.4"
                        strokeLinecap="round"
                        strokeLinejoin="round"
                        className="w-[12px] h-[12px] shrink-0"
                        aria-hidden="true"
                      >
                        <circle cx="6" cy="5" r="2.2" />
                        <path d="M2 13c0-2.2 1.8-3.8 4-3.8s4 1.6 4 3.8" />
                        <circle cx="11.5" cy="5.5" r="1.7" />
                        <path d="M11.5 9.5c1.5 0 2.7 1.1 2.7 2.8" />
                      </svg>
                      <div className="text-[11px]/[normal] box-border text-[#737373] font-ds-mono font-normal text-left whitespace-nowrap">
                        {report.reportersCount}
                      </div>
                    </div>
                  )}
                  <div
                    data-pencil-name="Status"
                    className="box-border w-fit shrink-0 h-[22px] flex flex-row gap-[6px] p-[0px_8px] justify-start items-center bg-[#FFFFFF] [outline:1px_solid_#1717171F] [outline-offset:-0.5px] rounded-[999px] transition-colors"
                  >
                    <div
                      data-pencil-name="Dot"
                      className={`box-border w-[6px] shrink-0 h-[6px] rounded-[50%] transition-colors ${STATUS_DOT_COLOR[liveStatus]}`}
                    />
                    <div
                      data-pencil-name="Label"
                      className="text-[11px]/[normal] box-border text-[#171717] font-ds-ui font-medium text-left whitespace-nowrap"
                    >
                      {liveStatus}
                    </div>
                  </div>
                  <div
                    data-pencil-name="Time"
                    className="text-[11px]/[normal] box-border w-[28px] shrink-0 text-[#A3A3A3] font-ds-mono font-normal text-right"
                  >
                    {report.time}
                  </div>
                </button>
              );
            })
          )}
        </div>
      </div>

      {/* Agent Terminal (Claude Code Typing + Streaming MCP Loop) */}
      <div
        data-pencil-name="Agent Terminal"
        className="box-border w-[540px] min-h-[388px] [box-shadow:0px_24px_60px_#17171740] absolute left-0 top-[564px] origin-top-left scale-[1.4444] sm:left-[740px] sm:top-[24px] sm:[scale:none] flex flex-col gap-0 justify-start items-start bg-[#0A0A0A] [outline:1px_solid_#FFFFFF1A] [outline-offset:-0.5px] rounded-[16px] overflow-hidden [z-index:1]"
      >
        <div
          data-pencil-name="Terminal Bar"
          className="box-border w-[540px] h-[39.5px] shrink-0 flex flex-row gap-[8px] p-[0px_16px] justify-between items-center [border-width:0px_0px_1px_0px] [border-style:solid] [border-color:#FFFFFF1A] [margin:0px_0px_-0.5px_0px]"
        >
          <div className="flex flex-row gap-[8px] items-center">
            <svg
              viewBox="0 0 16 16"
              fill="none"
              stroke="#FFFFFFB3"
              strokeWidth="1.35"
              strokeLinecap="round"
              strokeLinejoin="round"
              className="w-[14px] h-[14px] shrink-0"
              aria-hidden="true"
            >
              <rect x="2" y="2.5" width="12" height="11" rx="2" />
              <path d="M5 6.5 7 8.5 5 10.5" />
              <path d="M8.5 10.5h2.5" />
            </svg>
            <div
              data-pencil-name="Title"
              className="text-[12px]/[normal] box-border text-[#FFFFFFB3] font-ds-mono font-normal text-left whitespace-nowrap"
            >
              Claude Code · your-saas
            </div>
          </div>
        </div>

        <div
          data-pencil-name="Terminal Body"
          aria-live="polite"
          className="box-border w-full h-fit shrink-0 flex flex-col gap-[14px] p-[20px] justify-start items-start"
        >
          <div
            data-pencil-name="Line"
            className="text-[12.5px]/[19px] box-border w-full text-[#FFFFFF] font-ds-mono font-medium text-left"
          >
            <span>&gt; {selected.prompt.slice(0, typedChars)}</span>
            {(isTyping || isRunning) && (
              <span
                aria-hidden="true"
                className="inline-block w-[7px] h-[13px] ml-[2px] align-[-2px] bg-[#FFFFFF] animate-cursor-blink"
              />
            )}
          </div>

          {visibleSteps >= 1 && (
            <div
              key={`${selected.id}-${runKey}-1`}
              data-pencil-name="saidloop.list_open_feedback()"
              className="box-border w-full h-fit shrink-0 flex flex-col gap-[4px] justify-start items-start animate-terminal-step"
            >
              <div className="box-border w-fit h-fit shrink-0 flex flex-row gap-[8px] justify-start items-center">
                <div
                  className={`box-border w-[7px] shrink-0 h-[7px] rounded-[50%] ${
                    visibleSteps === 1 ? "bg-[#FFFFFF] animate-status-pulse" : "bg-[#737373]"
                  }`}
                />
                <div className="text-[12.5px]/[normal] box-border text-[#FFFFFF] font-ds-mono font-medium text-left whitespace-nowrap">
                  saidloop.list_open_feedback()
                </div>
              </div>
              <div className="box-border w-full h-fit shrink-0 flex flex-row gap-0 p-[0px_0px_0px_15px] justify-start items-start">
                <div className="text-[12.5px]/[19px] box-border [flex:1_1_0] text-[#FFFFFF8C] font-ds-mono font-normal text-left">
                  {selected.listSummary}
                </div>
              </div>
            </div>
          )}

          {visibleSteps >= 2 && (
            <div
              key={`${selected.id}-${runKey}-2`}
              data-pencil-name={`saidloop.get_feedback_context(${selected.id})`}
              className="box-border w-full h-fit shrink-0 flex flex-col gap-[4px] justify-start items-start animate-terminal-step"
            >
              <div className="box-border w-fit h-fit shrink-0 flex flex-row gap-[8px] justify-start items-center">
                <div
                  className={`box-border w-[7px] shrink-0 h-[7px] rounded-[50%] ${
                    visibleSteps === 2 ? "bg-[#FFFFFF] animate-status-pulse" : "bg-[#737373]"
                  }`}
                />
                <div className="text-[12.5px]/[normal] box-border text-[#FFFFFF] font-ds-mono font-medium text-left whitespace-nowrap">
                  saidloop.get_feedback_context({selected.id})
                </div>
              </div>
              <div className="box-border w-full h-fit shrink-0 flex flex-row gap-0 p-[0px_0px_0px_15px] justify-start items-start">
                <div className="text-[12.5px]/[19px] box-border [flex:1_1_0] text-[#FFFFFF8C] font-ds-mono font-normal text-left">
                  {selected.contextLines[0]}
                  <br />
                  {selected.contextLines[1]}
                  <br />
                  {selected.contextLines[2]}
                </div>
              </div>
            </div>
          )}

          {visibleSteps >= 3 && (
            <div
              key={`${selected.id}-${runKey}-3`}
              data-pencil-name={selected.editFile}
              className="box-border w-full h-fit shrink-0 flex flex-col gap-[4px] justify-start items-start animate-terminal-step"
            >
              <div className="box-border w-fit h-fit shrink-0 flex flex-row gap-[8px] justify-start items-center">
                <div
                  className={`box-border w-[7px] shrink-0 h-[7px] rounded-[50%] ${
                    visibleSteps === 3 ? "bg-[#FFFFFF] animate-status-pulse" : "bg-[#737373]"
                  }`}
                />
                <div className="text-[12.5px]/[normal] box-border text-[#FFFFFF] font-ds-mono font-medium text-left whitespace-nowrap">
                  {selected.editFile}
                </div>
              </div>
              <div className="box-border w-full h-fit shrink-0 flex flex-row gap-0 p-[0px_0px_0px_15px] justify-start items-start">
                <div className="text-[12.5px]/[19px] box-border [flex:1_1_0] text-[#FFFFFF8C] font-ds-mono font-normal text-left">
                  {selected.editSummary}
                </div>
              </div>
            </div>
          )}

          {visibleSteps >= 4 && (
            <div
              key={`${selected.id}-${runKey}-4`}
              data-pencil-name={`saidloop.mark_fixed(${selected.id})`}
              className="box-border w-full h-fit shrink-0 flex flex-col gap-[4px] justify-start items-start animate-terminal-step"
            >
              <div className="box-border w-fit h-fit shrink-0 flex flex-row gap-[8px] justify-start items-center">
                <div className="box-border w-[7px] shrink-0 h-[7px] bg-[#22C55E] rounded-[50%]" />
                <div className="text-[12.5px]/[normal] box-border text-[#FFFFFF] font-ds-mono font-medium text-left whitespace-nowrap">
                  saidloop.mark_fixed({selected.id})
                </div>
              </div>
              <div className="box-border w-full h-fit shrink-0 flex flex-row gap-0 p-[0px_0px_0px_15px] justify-start items-start">
                <div className="text-[12.5px]/[19px] box-border [flex:1_1_0] text-[#FFFFFF8C] font-ds-mono font-normal text-left">
                  note: &ldquo;{selected.fixNote}&rdquo;
                  <br />
                  {selected.notifySummary}
                </div>
              </div>
            </div>
          )}
        </div>
      </div>

      {/* Reporter Notified floating card (appears when mark_fixed finishes) */}
      {isComplete && (
        <div
          key={`toast-${selected.id}-${runKey}`}
          data-pencil-name="Reporter Notified"
          className="box-border w-[340px] h-fit [box-shadow:0px_16px_40px_#1717171F,_0px_4px_8px_#1717170F] absolute left-[40px] top-[382px] sm:top-[430px] flex flex-col gap-[10px] p-[16px] justify-start items-start bg-[#FFFFFF] [outline:1px_solid_#17171714] [outline-offset:-0.5px] rounded-[12px] [z-index:2] animate-toast-pop"
        >
          <div
            data-pencil-name="Head"
            className="box-border w-full h-fit shrink-0 flex flex-row gap-[10px] justify-start items-center"
          >
            <div
              data-pencil-name="Icon Wrap"
              className="box-border w-[28px] shrink-0 h-[28px] flex flex-row gap-0 justify-center items-center bg-[#F0FDF4] rounded-[999px]"
            >
              <svg
                viewBox="0 0 14 14"
                fill="none"
                stroke="#16A34A"
                strokeWidth="1.8"
                strokeLinecap="round"
                strokeLinejoin="round"
                className="w-[14px] h-[14px] shrink-0"
                aria-hidden="true"
              >
                <path d="M2.5 7.5 5.5 10.5 11.5 3.5" />
              </svg>
            </div>
            <div
              data-pencil-name="Text"
              className="box-border [flex:1_1_0] h-fit flex flex-col gap-[1px] justify-start items-start"
            >
              <div
                data-pencil-name="Title"
                className="text-[13px]/[normal] box-border text-[#171717] font-ds-ui font-semibold text-left whitespace-nowrap"
              >
                Your report was fixed
              </div>
              <div
                data-pencil-name="Meta"
                className="text-[11px]/[normal] box-border text-[#A3A3A3] font-ds-ui font-normal text-left whitespace-nowrap"
              >
                Your SaaS · just now
              </div>
            </div>
          </div>
          <div
            data-pencil-name="Body"
            className="text-[13px]/[19px] box-border w-full text-[#737373] font-ds-ui font-normal text-left"
          >
            {selected.toastBody}
          </div>
        </div>
      )}
          </div>
        </div>
      </div>
    </div>
  );
}

