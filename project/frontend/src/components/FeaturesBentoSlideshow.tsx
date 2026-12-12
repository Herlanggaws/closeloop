"use client";

import { useEffect, useState } from "react";
import { AUTO_PR_VISIBLE } from "@/lib/plans";

export function nextSlide(current: number, total: number): number {
  if (total <= 0) return 0;
  return (current + 1) % total;
}

function useAutoSlide(total: number, intervalMs: number, paused: boolean, initialOffset = 0) {
  const [step, setStep] = useState(initialOffset % total);
  const [hovered, setHovered] = useState(false);

  useEffect(() => {
    if (paused || hovered) return;
    const id = window.setInterval(() => {
      setStep((s) => nextSlide(s, total));
    }, intervalMs);
    return () => window.clearInterval(id);
  }, [total, intervalMs, paused, hovered]);

  return {
    step,
    setStep,
    bind: {
      onMouseEnter: () => setHovered(true),
      onMouseLeave: () => setHovered(false),
      onFocus: () => setHovered(true),
      onBlur: () => setHovered(false),
    },
  };
}

function StepPills({
  steps,
  active,
  onSelect,
}: {
  steps: readonly string[];
  active: number;
  onSelect: (index: number) => void;
}) {
  return (
    <div
      role="tablist"
      aria-label="Feature walkthrough steps"
      className="flex flex-wrap items-center gap-1 pt-1"
    >
      {steps.map((label, i) => {
        const isActive = i === active;
        return (
          <button
            key={label}
            type="button"
            role="tab"
            aria-selected={isActive}
            onClick={() => onSelect(i)}
            className={`px-2 py-0.5 rounded-[5px] text-[11px] font-ds-mono cursor-pointer transition-colors ${
              isActive
                ? "bg-[#171717] text-[#FFFFFF]"
                : "bg-[#F5F5F5] text-[#737373] hover:text-[#171717]"
            }`}
          >
            {label}
          </button>
        );
      })}
    </div>
  );
}

const WIDGET_STEPS = ["1. Auto capture", "2. ✂ Snip area", "3. Send"] as const;
const MOBILE_STEPS = ["1. Shake", "2. Queue offline", "3. Auto-sync"] as const;
const CONTEXT_STEPS = ["1. Device & route", "2. Sentry", "3. PostHog"] as const;
const BOARD_STEPS = ["1. Upvote", "2. In progress", "3. Released"] as const;
const PR_STEPS = ["1. Sandbox", "2. Root cause", "3. Review"] as const;

const WIDGET_ROWS = [
  { name: "Groceries", amount: "$142.80" },
  { name: "Salary", amount: "$4,200.00" },
  { name: "Coffee", amount: "$5.40" },
  { name: "Rent", amount: "$1,650.00" },
] as const;

const BOARD_ITEMS = [
  { id: "sheets", title: "Export to Google Sheets", votes: 128, status: "Planned", dot: "bg-[#266DF0]" },
  { id: "recurring", title: "Recurring transactions", votes: 94, status: "In progress", dot: "bg-[#EA6C0C]" },
  { id: "dark", title: "Dark mode", votes: 61, status: "Released", dot: "bg-[#16A34A]" },
] as const;

export function FeaturesBentoSlideshow() {
  const [reducedMotion, setReducedMotion] = useState(false);
  const [widgetType, setWidgetType] = useState<"Bug" | "Idea" | "Question">("Bug");
  const [votedIds, setVotedIds] = useState<Set<string>>(() => new Set());

  useEffect(() => {
    const mq = window.matchMedia("(prefers-reduced-motion: reduce)");
    const sync = () => setReducedMotion(mq.matches);
    sync();
    mq.addEventListener("change", sync);
    return () => mq.removeEventListener("change", sync);
  }, []);

  const widget = useAutoSlide(WIDGET_STEPS.length, 4200, reducedMotion, 1);
  const mobile = useAutoSlide(MOBILE_STEPS.length, 4500, reducedMotion, 1);
  const context = useAutoSlide(CONTEXT_STEPS.length, 4100, reducedMotion, 0);
  const board = useAutoSlide(BOARD_STEPS.length, 4400, reducedMotion, 0);
  const autopr = useAutoSlide(PR_STEPS.length, 4700, reducedMotion, 2);

  function toggleVote(id: string) {
    setVotedIds((prev) => {
      const next = new Set(prev);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  }

  return (
    <div
      data-pencil-name="Bento"
      className="box-border w-full h-fit shrink-0 flex flex-col gap-[16px] justify-start items-start"
    >
      {/* Row A */}
      <div
        data-pencil-name="Row A"
        className="box-border w-full h-fit shrink-0 flex flex-col xl:min-h-[440px] min-[1440px]:h-[440px] xl:flex-row gap-4 justify-start items-stretch"
      >
        {/* Card 1: In-app widget with annotated screenshots */}
        <div
          data-pencil-name="In-app widget with annotated screenshots"
          {...widget.bind}
          className="box-border flex-none xl:[flex:1_1_0] h-auto min-[1440px]:h-full [box-shadow:0px_4px_4px_#1717170A] flex flex-col gap-0 justify-start items-start bg-[#FFFFFF] [outline:1px_solid_#17171714] [outline-offset:-0.5px] rounded-[16px] overflow-hidden"
        >
          <div
            data-pencil-name="Text"
            className="box-border w-full h-fit shrink-0 flex flex-col gap-[8px] p-[28px_28px_16px_28px] justify-start items-start"
          >
            <div
              data-pencil-name="Title Row"
              className="box-border w-full h-fit shrink-0 flex flex-row gap-[8px] justify-between items-center flex-wrap"
            >
              <div
                data-pencil-name="Title"
                className="text-[18px]/[normal] box-border text-[#171717] font-ds-sans font-semibold tracking-[-0.36px] text-left [white-space:normal]"
              >
                In-app widget with annotated screenshots
              </div>
            </div>
            <div
              data-pencil-name="Desc"
              className="text-[14px]/[21px] box-border w-full text-[#737373] font-ds-sans font-normal tracking-[-0.2px] text-left"
            >
              One script tag or npm package. Users pick Bug, Idea or Question, mark up the
              screenshot, and send. Elements you flag as sensitive are blurred before upload.
            </div>
            <StepPills steps={WIDGET_STEPS} active={widget.step} onSelect={widget.setStep} />
          </div>

          <div
            data-pencil-name="Visual"
            className="box-border @container w-full flex-none xl:flex-auto min-[1440px]:[flex:1_1_0] flex flex-col gap-0 px-4 sm:px-[28px] justify-end items-start"
          >
            <div
              data-pencil-name="Browser"
              className="box-border w-full h-auto @min-[560px]:h-[250px] shrink-0 flex flex-col gap-5 p-6 @min-[560px]:block @min-[560px]:p-0 bg-[#FAFAFA] [outline:1px_solid_#17171714] [outline-offset:-0.5px] rounded-[12px_12px_0px_0px] overflow-hidden relative"
            >
              {/* Host page: Transactions with blurred sensitive amounts */}
              <div
                data-pencil-name="App Content"
                className="box-border w-full @min-[560px]:w-[min(370px,calc(100%-300px))] h-fit relative @min-[560px]:absolute @min-[560px]:left-[20px] @min-[560px]:top-[20px] flex flex-col gap-[8px] justify-start items-start [z-index:0]"
              >
                <div className="w-full flex items-center justify-between gap-2">
                  <div
                    data-pencil-name="H"
                    className="text-[15px]/[normal] box-border text-[#171717] font-ds-sans font-semibold text-left whitespace-nowrap"
                  >
                    Transactions
                  </div>
                  <span className="text-[10px] font-ds-mono px-1.5 py-0.5 rounded bg-[#F5F5F5] text-[#737373]">
                    {widget.step === 1 ? "Snipping area…" : "4 blurred"}
                  </span>
                </div>
                {WIDGET_ROWS.map((row, rIdx) => (
                  <div
                    key={row.name}
                    data-pencil-name={row.name}
                    className={`box-border w-full h-fit shrink-0 flex flex-row gap-0 p-[9px_11px] justify-between items-center bg-[#FFFFFF] rounded-[6px] transition-all duration-200 ${
                      widget.step === 1 && rIdx === 0
                        ? "[outline:1.5px_dashed_#2563EB] [outline-offset:-0.5px] bg-[#EFF6FF66]"
                        : "[outline:1px_solid_#17171714] [outline-offset:-0.5px]"
                    }`}
                  >
                    <div className="text-[12px]/[normal] box-border text-[#171717] font-ds-ui font-normal text-left whitespace-nowrap">
                      {row.name}
                    </div>
                    <div
                      data-pencil-name="Amount Blur"
                      className="box-border w-[60px] shrink-0 h-[13px] flex items-center justify-end bg-[#E5E5E5] rounded-[3px] [filter:blur(3px)] select-none"
                    >
                      <span className="text-[10px] font-ds-mono text-[#737373]">{row.amount}</span>
                    </div>
                  </div>
                ))}
              </div>

              {/* Snip crosshair overlay badge on step 1 (Snip area) */}
              <div
                data-pencil-name="Annotation"
                className={`pointer-events-none absolute left-[20px] top-[56px] @min-[560px]:left-[14px] @min-[560px]:top-[46px] w-[min(220px,calc(100%-40px))] h-[44px] rounded-[8px] [z-index:1] transition-all duration-300 ${
                  widget.step === 1
                    ? "opacity-100 scale-100 [outline:2px_dashed_#2563EB] bg-[#2563EB0D]"
                    : widget.step === 2
                      ? "opacity-100 scale-100 [outline:2px_solid_#DA314A]"
                      : "opacity-0 scale-95"
                }`}
              >
                {widget.step === 1 && (
                  <span className="absolute -top-5 left-1 px-1.5 py-0.5 rounded bg-[#171717] text-[#FFFFFF] text-[9.5px] font-ds-mono whitespace-nowrap">
                    ✂ Drag to snip area
                  </span>
                )}
              </div>

              {/* Real Saidloop Widget Panel */}
              <div
                data-pencil-name="Report Form"
                className="box-border w-full max-w-[264px] @min-[560px]:w-[264px] h-fit [box-shadow:0px_12px_36px_#17171722] relative self-center @min-[560px]:absolute @min-[560px]:left-[min(436px,calc(100%-280px))] @min-[560px]:top-[14px] flex flex-col gap-[8px] p-[12px] justify-start items-start bg-[#FFFFFF] [outline:1px_solid_#1717171F] [outline-offset:-0.5px] rounded-[14px] [z-index:2]"
              >
                <div className="w-full flex items-center justify-between gap-2">
                  <div className="text-[12.5px]/[normal] box-border text-[#171717] font-ds-sans font-semibold text-left whitespace-nowrap">
                    Report a problem
                  </div>
                  <div className="flex items-center gap-1">
                    {(["Bug", "Idea", "Question"] as const).map((t) => (
                      <button
                        key={t}
                        type="button"
                        onClick={() => setWidgetType(t)}
                        className={`px-2 py-0.5 rounded-full text-[10px] font-ds-ui font-medium cursor-pointer transition-colors ${
                          widgetType === t
                            ? "bg-[#171717] text-[#FFFFFF]"
                            : "bg-[#FAFAFA] text-[#737373] [outline:1px_solid_#1717171F] hover:text-[#171717]"
                        }`}
                      >
                        {t}
                      </button>
                    ))}
                  </div>
                </div>

                {/* Screenshot header with real widget actions: ✂ Snip area / Visible area */}
                <div className="w-full flex items-center justify-between gap-2 pt-0.5">
                  <span className="text-[10.5px] font-ds-ui font-semibold text-[#171717]">
                    Screenshot
                  </span>
                  <div className="flex items-center gap-2">
                    <button
                      type="button"
                      onClick={() => widget.setStep(1)}
                      className={`text-[10.5px] font-ds-ui font-medium cursor-pointer bg-transparent border-0 p-0 transition-colors ${
                        widget.step === 1
                          ? "text-[#1D4ED8] underline"
                          : "text-[#2563EB] hover:text-[#1D4ED8]"
                      }`}
                    >
                      ✂ Snip area
                    </button>
                    <button
                      type="button"
                      onClick={() => widget.setStep(0)}
                      className={`text-[10.5px] font-ds-ui font-medium cursor-pointer bg-transparent border-0 p-0 transition-colors ${
                        widget.step === 0
                          ? "text-[#1D4ED8] underline"
                          : "text-[#2563EB] hover:text-[#1D4ED8]"
                      }`}
                    >
                      Visible area
                    </button>
                  </div>
                </div>

                {/* Automatic screenshot preview canvas + annotation dock */}
                <div className="relative w-full h-[78px] rounded-[8px] bg-[#F5F5F5] [outline:1px_solid_#17171714] overflow-hidden p-2 flex flex-col justify-between">
                  <div className="flex flex-col gap-1">
                    <div className="flex items-center justify-between text-[9.5px] font-ds-mono text-[#737373]">
                      <span>
                        {widget.step === 1
                          ? "Snipped: Groceries row"
                          : "Auto-captured · Visible area"}
                      </span>
                      <span className="text-[#16A34A]">PII blurred</span>
                    </div>
                    <div className="w-full rounded bg-[#FFFFFF] [outline:1px_solid_#17171714] px-2 py-1 flex items-center justify-between">
                      <span className="text-[10px] font-ds-ui text-[#171717]">Groceries</span>
                      <span className="w-[34px] h-[8px] rounded-[2px] bg-[#D4D4D4] [filter:blur(1.5px)]" />
                    </div>
                  </div>
                  {/* Red annotation box inside preview on step 2 */}
                  {widget.step === 2 && (
                    <span
                      aria-hidden="true"
                      className="pointer-events-none absolute left-[6px] top-[22px] right-[6px] h-[24px] rounded-[5px] [outline:1.5px_solid_#DA314A] animate-terminal-step"
                    />
                  )}
                  {/* Real widget annotation dock: Draw / Box / Mask / Undo */}
                  <div className="self-center inline-flex items-center gap-1 px-1.5 py-0.5 rounded-full bg-[#171717] text-[#FFFFFF] text-[9.5px] font-ds-mono">
                    <span className="px-1 opacity-75">✎</span>
                    <span
                      className={`px-1 rounded ${
                        widget.step === 2 ? "bg-[#FFFFFF] text-[#171717]" : "opacity-75"
                      }`}
                    >
                      ▢
                    </span>
                    <span className="px-1 opacity-75">▮</span>
                    <span className="px-1 opacity-75">↶</span>
                  </div>
                </div>

                <div
                  data-pencil-name="Message"
                  className="box-border w-full h-[34px] shrink-0 flex flex-row gap-0 px-2 py-1.5 justify-start items-start [outline:1px_solid_#1717171F] [outline-offset:-0.5px] rounded-[6px]"
                >
                  <div className="text-[10.5px]/[14px] box-border [flex:1_1_0] text-[#171717] font-ds-ui font-normal text-left truncate">
                    {widgetType === "Bug"
                      ? "Filter doesn't refresh after changing dates"
                      : widgetType === "Idea"
                        ? "Export filtered transactions to Sheets"
                        : "How do I split a shared expense?"}
                  </div>
                </div>

                <div className="w-full flex items-center gap-1.5">
                  <div
                    data-pencil-name="Send"
                    className={`box-border flex-1 h-[28px] [box-shadow:0px_2px_4px_#1717170A] flex flex-row gap-[6px] px-3 justify-center items-center rounded-[7px] transition-colors duration-300 ${
                      widget.step === 2 ? "bg-[#16A34A]" : "bg-[#171717]"
                    }`}
                  >
                    <div className="text-[11.5px]/[normal] box-border text-[#FFFFFF] font-ds-sans font-medium tracking-[-0.2px] text-left whitespace-nowrap">
                      {widget.step === 2 ? "✓ Report #142 sent" : "Send report"}
                    </div>
                  </div>
                  <div className="h-[28px] px-2.5 rounded-full bg-[#FAFAFA] [outline:1px_solid_#1717171F] flex items-center justify-center text-[11px] font-ds-ui text-[#737373]">
                    Cancel
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>

        {/* Card 2: Native SDKs, offline-safe */}
        <div
          data-pencil-name="Native SDKs, offline-safe"
          {...mobile.bind}
          className="box-border w-full xl:w-[420px] shrink-0 h-auto min-[1440px]:h-full [box-shadow:0px_4px_4px_#1717170A] flex flex-col gap-0 justify-start items-start bg-[#FFFFFF] [outline:1px_solid_#17171714] [outline-offset:-0.5px] rounded-[16px] overflow-hidden"
        >
          <div
            data-pencil-name="Text"
            className="box-border w-full h-fit shrink-0 flex flex-col gap-[8px] p-[28px_28px_16px_28px] justify-start items-start"
          >
            <div
              data-pencil-name="Title Row"
              className="box-border w-full h-fit shrink-0 flex flex-row gap-[8px] justify-start items-center"
            >
              <div
                data-pencil-name="Title"
                className="text-[18px]/[normal] box-border text-[#171717] font-ds-sans font-semibold tracking-[-0.36px] text-left whitespace-nowrap"
              >
                Native SDKs, offline-safe
              </div>
            </div>
            <div
              data-pencil-name="Desc"
              className="text-[14px]/[21px] box-border w-full text-[#737373] font-ds-sans font-normal tracking-[-0.2px] text-left"
            >
              Kotlin on Maven Central, Swift Package for iOS, wrappers for Flutter and React
              Native with Expo support. Shake to report; queued when offline.
            </div>
            <StepPills steps={MOBILE_STEPS} active={mobile.step} onSelect={mobile.setStep} />
          </div>

          <div
            data-pencil-name="Visual"
            className="box-border w-full flex-none xl:flex-auto min-[1440px]:[flex:1_1_0] flex flex-col gap-0 p-[0px_28px] justify-end items-center"
          >
            <div
              key={mobile.step === 0 ? "shake" : "still"}
              data-pencil-name="Phone"
              className={`box-border w-[214px] h-[227px] shrink-0 flex flex-col gap-0 justify-end items-start bg-[#F5F5F5] [border-width:6px_6px_0px_6px] [border-style:solid] [border-color:#1717171F] [margin:-3px_-3px_0px_-3px] rounded-[28px_28px_0px_0px] overflow-hidden ${
                mobile.step === 0 ? "animate-phone-shake" : ""
              }`}
            >
              <div
                data-pencil-name="Sheet"
                className="box-border w-full h-fit shrink-0 [box-shadow:0px_-4px_16px_#17171714] flex flex-col gap-[10px] p-[14px] justify-start items-start bg-[#FFFFFF] rounded-[16px_16px_0px_0px] transition-transform duration-300"
              >
                <div className="box-border w-[32px] h-[4px] shrink-0 bg-[#D4D4D4] rounded-[2px] self-center" />
                <div className="w-full flex items-center justify-between">
                  <div className="text-[13px]/[normal] box-border text-[#171717] font-ds-sans font-semibold text-left whitespace-nowrap">
                    Report a bug
                  </div>
                  <span className="text-[10px] font-ds-mono text-[#A3A3A3]">
                    {mobile.step === 0 ? "Shake detected" : mobile.step === 1 ? "Offline" : "Online"}
                  </span>
                </div>
                <div
                  data-pencil-name="Offline"
                  className={`box-border w-full h-fit shrink-0 flex flex-row gap-[8px] p-[10px] justify-start items-center rounded-[6px] transition-colors duration-300 ${
                    mobile.step === 2 ? "bg-[#F0FDF4]" : "bg-[#FFF7ED]"
                  }`}
                >
                  <span
                    aria-hidden="true"
                    className={`w-[7px] h-[7px] shrink-0 rounded-full ${
                      mobile.step === 2
                        ? "bg-[#16A34A]"
                        : "bg-[#EA6C0C] animate-status-pulse"
                    }`}
                  />
                  <div
                    className={`text-[10.5px]/[normal] box-border [flex:1_1_0] font-ds-ui font-normal text-left ${
                      mobile.step === 2 ? "text-[#16A34A]" : "text-[#EA6C0C]"
                    }`}
                  >
                    {mobile.step === 0
                      ? "Captured screen + Android 14 device logs."
                      : mobile.step === 1
                        ? "You're offline. We'll send it when you reconnect."
                        : "Back online. Queued report #139 synced."}
                  </div>
                </div>
                <div
                  data-pencil-name="Queue"
                  className={`box-border w-full h-[30px] shrink-0 [box-shadow:0px_4px_4px_#1717170A] flex flex-row gap-[8px] p-[0px_16px] justify-center items-center rounded-[6px] transition-colors duration-300 ${
                    mobile.step === 2 ? "bg-[#16A34A]" : "bg-[#171717]"
                  }`}
                >
                  <div className="text-[12px]/[normal] box-border text-[#FFFFFF] font-ds-sans font-medium tracking-[-0.2px] text-left whitespace-nowrap">
                    {mobile.step === 0
                      ? "Send report"
                      : mobile.step === 1
                        ? "Queued locally (1)"
                        : "✓ Synced to Inbox"}
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      {/* Row B */}
      <div
        data-pencil-name="Row B"
        className="box-border w-full h-fit shrink-0 flex flex-col xl:min-h-[400px] min-[1440px]:h-[400px] xl:flex-row gap-4 justify-start items-stretch"
      >
        {/* Card 3: Context that reproduces */}
        <div
          data-pencil-name="Context that reproduces"
          {...context.bind}
          className="box-border flex-none xl:[flex:1_1_0] h-auto min-[1440px]:h-full [box-shadow:0px_4px_4px_#1717170A] flex flex-col gap-0 justify-start items-start bg-[#FFFFFF] [outline:1px_solid_#17171714] [outline-offset:-0.5px] rounded-[16px] overflow-hidden"
        >
          <div
            data-pencil-name="Text"
            className="box-border w-full h-fit shrink-0 flex flex-col gap-[8px] p-[28px_28px_16px_28px] justify-start items-start"
          >
            <div
              data-pencil-name="Title Row"
              className="box-border w-full h-fit shrink-0 flex flex-row gap-[8px] justify-start items-center"
            >
              <div
                data-pencil-name="Title"
                className="text-[18px]/[normal] box-border text-[#171717] font-ds-sans font-semibold tracking-[-0.36px] text-left [white-space:normal]"
              >
                Context that reproduces
              </div>
            </div>
            <div
              data-pencil-name="Desc"
              className="text-[14px]/[21px] box-border w-full text-[#737373] font-ds-sans font-normal tracking-[-0.2px] text-left"
            >
              Device, OS, build, route and user id on every report — plus the linked Sentry
              error and PostHog session when you connect them.
            </div>
            <StepPills steps={CONTEXT_STEPS} active={context.step} onSelect={context.setStep} />
          </div>

          <div
            data-pencil-name="Visual"
            className="box-border w-full flex-none xl:flex-auto min-[1440px]:[flex:1_1_0] flex flex-col gap-0 p-[0px_28px] justify-end items-start"
          >
            <div
              data-pencil-name="Context Table"
              className="box-border w-full h-fit shrink-0 flex flex-col gap-0 justify-start items-start bg-[#FFFFFF] [outline:1px_solid_#17171714] [outline-offset:-0.5px] rounded-[12px_12px_0px_0px] overflow-hidden"
            >
              {[
                { key: "Device", val: "Pixel 7 · Android 14", activeOn: 0 },
                { key: "Build", val: "2.4.1 (241)", activeOn: 0 },
                { key: "Route", val: "/transactions?range=7d", activeOn: 0 },
                { key: "Sentry", val: "TypeError · 14 events", activeOn: 1, extra: "useFilteredTransactions.ts:42" },
                { key: "PostHog", val: "Session · 2m before report", activeOn: 2, extra: "Replay 01:48 / 02:00" },
              ].map((row, idx) => {
                const highlighted = context.step === row.activeOn;
                return (
                  <div
                    key={row.key}
                    data-pencil-name={row.key}
                    className={`box-border w-full shrink-0 flex flex-col gap-1 p-[9px_14px] transition-colors duration-200 ${
                      idx > 0
                        ? "[border-width:1px_0px_0px_0px] [border-style:solid] [border-color:#17171714] [margin:-0.5px_0px_0px_0px]"
                        : ""
                    } ${highlighted ? "bg-[#FAFAFA]" : "bg-[#FFFFFF]"}`}
                  >
                    <div className="w-full flex flex-row gap-[10px] items-center">
                      <span
                        aria-hidden="true"
                        className={`w-[6px] h-[6px] shrink-0 rounded-full transition-colors ${
                          highlighted ? "bg-[#171717]" : "bg-[#D4D4D4]"
                        }`}
                      />
                      <div className="text-[12px]/[normal] box-border w-[60px] shrink-0 text-[#737373] font-ds-ui font-normal text-left">
                        {row.key}
                      </div>
                      <div className="text-[11.5px]/[normal] box-border text-[#171717] font-ds-mono font-normal text-left min-w-0 [overflow-wrap:anywhere]">
                        {row.val}
                      </div>
                    </div>
                    {highlighted && row.extra && (
                      <div className="pl-4 sm:pl-[76px] text-[10.5px] font-ds-mono text-[#737373] break-words animate-terminal-step">
                        {row.extra}
                      </div>
                    )}
                  </div>
                );
              })}
            </div>
          </div>
        </div>

        {/* Card 4: Public board and voting */}
        <div
          data-pencil-name="Public board and voting"
          {...board.bind}
          className="box-border flex-none xl:[flex:1_1_0] h-auto min-[1440px]:h-full [box-shadow:0px_4px_4px_#1717170A] flex flex-col gap-0 justify-start items-start bg-[#FFFFFF] [outline:1px_solid_#17171714] [outline-offset:-0.5px] rounded-[16px] overflow-hidden"
        >
          <div
            data-pencil-name="Text"
            className="box-border w-full h-fit shrink-0 flex flex-col gap-[8px] p-[28px_28px_16px_28px] justify-start items-start"
          >
            <div
              data-pencil-name="Title Row"
              className="box-border w-full h-fit shrink-0 flex flex-row gap-[8px] justify-start items-center"
            >
              <div
                data-pencil-name="Title"
                className="text-[18px]/[normal] box-border text-[#171717] font-ds-sans font-semibold tracking-[-0.36px] text-left [white-space:normal]"
              >
                Public board and voting
              </div>
              <div
                data-pencil-name="Tag"
                className="box-border w-fit shrink-0 h-fit flex flex-row gap-0 p-[2px_6px] justify-start items-start bg-[#F5F5F5] [outline:1px_solid_#17171714] [outline-offset:-0.5px] rounded-[4px]"
              >
                <div className="text-[11px]/[normal] box-border text-[#737373] font-ds-ui font-medium text-left whitespace-nowrap">
                  Indie+
                </div>
              </div>
            </div>
            <div
              data-pencil-name="Desc"
              className="text-[14px]/[21px] box-border w-full text-[#737373] font-ds-sans font-normal tracking-[-0.2px] text-left"
            >
              Choose which ideas go public. Visitors vote with a verified email and get notified
              when their idea ships.
            </div>
            <StepPills steps={BOARD_STEPS} active={board.step} onSelect={board.setStep} />
          </div>

          <div
            data-pencil-name="Visual"
            className="box-border w-full flex-none xl:flex-auto min-[1440px]:[flex:1_1_0] flex flex-col gap-0 p-[0px_28px] justify-end items-start"
          >
            <div
              data-pencil-name="Board"
              className="box-border w-full h-fit shrink-0 flex flex-col gap-[8px] p-[0px_0px_24px_0px] justify-start items-start"
            >
              {BOARD_ITEMS.map((item, idx) => {
                const isActive = board.step === idx;
                const userVoted = votedIds.has(item.id);
                const liveVotes = item.votes + (userVoted ? 1 : idx === 0 && isActive ? 1 : 0);
                return (
                  <div
                    key={item.id}
                    data-pencil-name={item.title}
                    className={`box-border w-full h-fit shrink-0 flex flex-row flex-wrap min-[1440px]:flex-nowrap gap-[12px] p-[10px] justify-start items-center rounded-[10px] transition-all duration-200 [outline-offset:-0.5px] ${
                      isActive
                        ? "bg-[#FAFAFA] [outline:1px_solid_#17171733] -translate-y-[1px]"
                        : "bg-[#FFFFFF] [outline:1px_solid_#17171714]"
                    }`}
                  >
                    <button
                      type="button"
                      data-pencil-name="Vote"
                      onClick={() => toggleVote(item.id)}
                      aria-label={`Upvote ${item.title}`}
                      className={`box-border w-[40px] shrink-0 h-[40px] flex flex-col gap-0 justify-center items-center rounded-[6px] cursor-pointer transition-colors [outline-offset:-0.5px] ${
                        userVoted || (idx === 0 && isActive)
                          ? "bg-[#171717] text-[#FFFFFF] [outline:1px_solid_#171717]"
                          : "bg-[#FFFFFF] text-[#171717] [outline:1px_solid_#1717171F] hover:bg-[#F5F5F5]"
                      }`}
                    >
                      <span className="text-[10px] leading-none" aria-hidden="true">▲</span>
                      <span className="text-[11px]/[normal] font-ds-mono font-medium whitespace-nowrap">
                        {liveVotes}
                      </span>
                    </button>
                    <div className="box-border [flex:1_1_0] min-w-0 flex flex-col gap-0.5">
                      <div className="text-[12.5px]/[normal] text-[#171717] font-ds-ui font-medium text-left truncate">
                        {item.title}
                      </div>
                      {idx === 2 && isActive && (
                        <div className="text-[10.5px] font-ds-mono text-[#16A34A] animate-terminal-step">
                          61 voters notified
                        </div>
                      )}
                    </div>
                    <div
                      data-pencil-name="Status"
                      className="box-border w-fit shrink-0 h-[22px] flex flex-row gap-[6px] p-[0px_8px] justify-start items-center bg-[#FFFFFF] [outline:1px_solid_#1717171F] [outline-offset:-0.5px] rounded-[999px]"
                    >
                      <div
                        className={`box-border w-[6px] shrink-0 h-[6px] rounded-[50%] ${item.dot} ${
                          isActive ? "animate-status-pulse" : ""
                        }`}
                      />
                      <div className="text-[11px]/[normal] box-border text-[#171717] font-ds-ui font-medium text-left whitespace-nowrap">
                        {item.status}
                      </div>
                    </div>
                  </div>
                );
              })}
            </div>
          </div>
        </div>

        {/* Card 5: AI auto pull requests */}
        <div
          data-pencil-name="AI auto pull requests"
          {...autopr.bind}
          className="box-border flex-none xl:[flex:1_1_0] h-auto min-[1440px]:h-full [box-shadow:0px_4px_4px_#1717170A] flex flex-col gap-0 justify-start items-start bg-[#FFFFFF] [outline:1px_solid_#17171714] [outline-offset:-0.5px] rounded-[16px] overflow-hidden"
        >
          <div
            data-pencil-name="Text"
            className="box-border w-full h-fit shrink-0 flex flex-col gap-[8px] p-[28px_28px_16px_28px] justify-start items-start"
          >
            <div
              data-pencil-name="Title Row"
              className="box-border w-full h-fit shrink-0 flex flex-row gap-[8px] justify-start items-center"
            >
              <div
                data-pencil-name="Title"
                className="text-[18px]/[normal] box-border text-[#171717] font-ds-sans font-semibold tracking-[-0.36px] text-left [white-space:normal]"
              >
                AI auto pull requests
              </div>
              <div
                data-pencil-name="Tag"
                className="box-border w-fit shrink-0 h-fit flex flex-row gap-0 p-[2px_6px] justify-start items-start bg-[#F5F5F5] [outline:1px_solid_#17171714] [outline-offset:-0.5px] rounded-[4px]"
              >
                <div className="text-[11px]/[normal] box-border text-[#737373] font-ds-ui font-medium text-left whitespace-nowrap">
                  {AUTO_PR_VISIBLE ? "Add-on" : "Coming soon"}
                </div>
              </div>
            </div>
            <div
              data-pencil-name="Desc"
              className="text-[14px]/[21px] box-border w-full text-[#737373] font-ds-sans font-normal tracking-[-0.2px] text-left"
            >
              {AUTO_PR_VISIBLE
                ? "Connect a repo through the GitHub App. An agent runs in a sandbox and opens a PR with the fix and root cause. It never merges."
                : "We are building an agent that turns a bug ticket into a fix PR for you to review. It will never merge. Not available yet."}
            </div>
            <StepPills steps={PR_STEPS} active={autopr.step} onSelect={autopr.setStep} />
          </div>

          <div
            data-pencil-name="Visual"
            className="box-border w-full flex-none xl:flex-auto min-[1440px]:[flex:1_1_0] flex flex-col gap-0 p-[0px_28px] justify-end items-start"
          >
            <div
              key={autopr.step}
              data-pencil-name="PR Card"
              className="box-border w-full h-fit shrink-0 flex flex-col gap-[12px] p-[16px] justify-start items-start bg-[#FFFFFF] [outline:1px_solid_#17171714] [outline-offset:-0.5px] rounded-[12px_12px_0px_0px] animate-terminal-step"
            >
              <div className="box-border w-full h-fit shrink-0 flex flex-row gap-[8px] justify-start items-center">
                <span
                  aria-hidden="true"
                  className={`w-[10px] h-[10px] shrink-0 rounded-full ${
                    autopr.step === 2 ? "bg-[#16A34A]" : "bg-[#EA6C0C] animate-status-pulse"
                  }`}
                />
                <div className="text-[13px]/[normal] box-border [flex:1_1_0] text-[#171717] font-ds-ui font-semibold text-left">
                  Fix filter refresh on date change
                </div>
                <div className="text-[11px]/[normal] box-border text-[#A3A3A3] font-ds-mono font-normal text-left whitespace-nowrap">
                  #318
                </div>
              </div>
              <div
                data-pencil-name="Root"
                className="text-[12px]/[18px] box-border w-full text-[#737373] font-ds-ui font-normal text-left"
              >
                {autopr.step === 0
                  ? "Sandbox: reproducing #142 in isolated runner & tracing dateRange state..."
                  : AUTO_PR_VISIBLE
                    ? "Root cause: useFilteredTransactions memoized on account only, so dateRange changes were ignored."
                    : "Preview of the planned PR card. Not a real run."}
              </div>
              <div
                data-pencil-name="Meta"
                className="box-border w-full h-fit shrink-0 flex flex-row flex-wrap min-[1440px]:flex-nowrap gap-[12px] justify-start items-center"
              >
                <div className="text-[11px]/[normal] box-border text-[#16A34A] font-ds-mono font-normal text-left whitespace-nowrap">
                  {autopr.step === 0 ? "running..." : "+4 −1"}
                </div>
                <div className="text-[11px]/[normal] box-border [flex:1_1_0] text-[#A3A3A3] font-ds-ui font-normal text-left">
                  {AUTO_PR_VISIBLE ? "1 credit · 3m 12s" : "Preview"}
                </div>
                <div
                  data-pencil-name="Status"
                  className="box-border w-fit shrink-0 h-[22px] flex flex-row gap-[6px] p-[0px_8px] justify-start items-center bg-[#FFFFFF] [outline:1px_solid_#1717171F] [outline-offset:-0.5px] rounded-[999px]"
                >
                  <div
                    className={`box-border w-[6px] shrink-0 h-[6px] rounded-[50%] ${
                      autopr.step === 2 ? "bg-[#16A34A]" : "bg-[#EA6C0C]"
                    }`}
                  />
                  <div className="text-[11px]/[normal] box-border text-[#171717] font-ds-ui font-medium text-left whitespace-nowrap">
                    {autopr.step === 0
                      ? "Running"
                      : autopr.step === 1
                        ? "Drafting PR"
                        : AUTO_PR_VISIBLE
                          ? "Ready for review"
                          : "Coming soon"}
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}

