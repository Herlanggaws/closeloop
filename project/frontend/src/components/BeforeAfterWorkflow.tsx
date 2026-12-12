"use client";

import { useEffect, useState } from "react";

type WorkflowStep = {
  label: string;
  beforeText: string;
  beforeTime: string;
  beforeTag: string;
  beforeSnippet: string;
  beforeSub: string;
  afterText: string;
  afterTime: string;
  afterTag: string;
  afterSnippet: string;
  afterSub: string;
};

const WORKFLOW_STEPS: WorkflowStep[] = [
  {
    label: "1. Report",
    beforeText: "Users send text-only feedback. No screenshot, no device, no version.",
    beforeTime: "00:12",
    beforeTag: "DM / Email",
    beforeSnippet: '"hey the filter is broken pls fix"',
    beforeSub: "You: Which page? Which browser? Can you send a screenshot?",
    afterText: "Reports arrive with an annotated screenshot and full context.",
    afterTime: "00:15",
    afterTag: "Widget · #142",
    afterSnippet: "Annotated screenshot + Safari 18 · /transactions?range=7d",
    afterSub: "Auto-captured with blurred amounts & linked Sentry trace",
  },
  {
    label: "2. Triage",
    beforeText: "SSH into prod and query user_feedbacks with psql.",
    beforeTime: "00:24",
    beforeTag: "Terminal",
    beforeSnippet: "$ ssh prod-1 && psql -c 'SELECT * FROM user_feedbacks;'",
    beforeSub: "Scrolling 200 raw rows to see if anyone else hit this...",
    afterText: "Everything lands in one inbox, filtered and de-duplicated.",
    afterTime: "00:40",
    afterTag: "Inbox",
    afterSnippet: "3 duplicate reports merged → #142 (Rina + 2 others)",
    afterSub: "Filtered by Bug · Open · Web — zero SQL required",
  },
  {
    label: "3. Fix",
    beforeText: "Copy rows into doc/feedback.md and paste them into the agent.",
    beforeTime: "00:35",
    beforeTag: "Copy-paste",
    beforeSnippet: "⌘C → doc/feedback.md → ⌘V → 'wait, forgot the stack trace'",
    beforeSub: "3 rounds of manual pasting before the agent can reproduce",
    afterText: "The agent calls get_feedback_context directly over MCP.",
    afterTime: "02:10",
    afterTag: "MCP · Claude Code",
    afterSnippet: "saidloop.get_feedback_context(142) → Edit useFilter.ts (+4 −1)",
    afterSub: "Reproduced and patched in one shot inside your IDE/CLI",
  },
  {
    label: "4. Notify",
    beforeText: "Update backlog.md by hand. The reporter never hears back.",
    beforeTime: "42m total",
    beforeTag: "Silent close",
    beforeSnippet: "backlog.md: - [x] fix filter (probably)",
    beforeSub: "0 users notified · Rina thinks the app is abandoned",
    afterText: "mark_fixed closes the ticket and tells every reporter.",
    afterTime: "3m total",
    afterTag: "Loop closed",
    afterSnippet: "saidloop.mark_fixed(142) → 3 reporters emailed + in-app banner",
    afterSub: 'Rina: "Whoa, you fixed that in 3 minutes?!"',
  },
];

export function BeforeAfterWorkflow() {
  const [step, setStep] = useState(0);
  const [hovered, setHovered] = useState(false);
  const [reducedMotion, setReducedMotion] = useState(false);

  useEffect(() => {
    const mq = window.matchMedia("(prefers-reduced-motion: reduce)");
    const sync = () => setReducedMotion(mq.matches);
    sync();
    mq.addEventListener("change", sync);
    return () => mq.removeEventListener("change", sync);
  }, []);

  useEffect(() => {
    if (reducedMotion || hovered) return;
    const id = window.setInterval(() => {
      setStep((s) => (s + 1) % WORKFLOW_STEPS.length);
    }, 4800);
    return () => window.clearInterval(id);
  }, [reducedMotion, hovered]);

  const active = WORKFLOW_STEPS[step];

  return (
    <div
      className="box-border w-full flex flex-col gap-5"
      onMouseEnter={() => setHovered(true)}
      onMouseLeave={() => setHovered(false)}
      onFocus={() => setHovered(true)}
      onBlur={() => setHovered(false)}
    >
      {/* Interactive step bar */}
      <div className="w-full flex flex-wrap items-center justify-center gap-3">
        <div
          role="tablist"
          aria-label="Compare before and after workflow steps"
          className="flex flex-wrap items-center gap-1.5"
        >
          {WORKFLOW_STEPS.map((s, idx) => {
            const isActive = idx === step;
            return (
              <button
                key={s.label}
                type="button"
                role="tab"
                aria-selected={isActive}
                onClick={() => setStep(idx)}
                className={`px-3 py-1.5 rounded-[8px] text-[12px] font-ds-mono cursor-pointer transition-colors ${
                  isActive
                    ? "bg-[#171717] text-[#FFFFFF]"
                    : "bg-[#FFFFFF] text-[#737373] [outline:1px_solid_#1717171A] hover:text-[#171717]"
                }`}
              >
                {s.label}
              </button>
            );
          })}
        </div>
      </div>

      {/* Side-by-side Before vs With Saidloop */}
      <div
        data-pencil-name="Columns"
        className="box-border w-full h-fit shrink-0 flex flex-col md:flex-row gap-4 md:gap-[16px] justify-start items-stretch"
      >
        {/* BEFORE */}
        <div
          data-pencil-name="Before"
          className="box-border [flex:1_1_0] flex flex-col gap-[4px] p-5 sm:p-[28px] justify-start items-start bg-[#FAFAFA] [outline:1px_solid_#1717171F] [outline-offset:-0.5px] rounded-[16px]"
        >
          <div
            data-pencil-name="Head"
            className="box-border w-full h-fit shrink-0 flex flex-row flex-wrap gap-2 pb-3 justify-between items-center"
          >
            <div className="flex items-center gap-2">
              <div
                data-pencil-name="T"
                className="text-[18px]/[normal] box-border text-[#737373] font-ds-sans font-semibold tracking-[-0.36px] text-left whitespace-nowrap"
              >
                Before
              </div>
              <span className="text-[11px] font-ds-mono text-[#DA314A] bg-[#FEF2F2] px-2 py-0.5 rounded-[999px]">
                {active.beforeTime}
              </span>
            </div>
            <div
              data-pencil-name="S"
              className="text-[12px]/[normal] box-border text-[#A3A3A3] font-ds-ui font-normal text-left whitespace-nowrap"
            >
              SSH + psql + markdown
            </div>
          </div>

          {/* Live animated mini-stage (Before) */}
          <div
            key={`before-${step}`}
            aria-live="polite"
            className="w-full mb-3 p-3.5 rounded-[10px] bg-[#FFFFFF] [outline:1px_solid_#17171714] flex flex-col gap-1.5 animate-terminal-step"
          >
            <div className="flex items-center justify-between gap-2">
              <span className="text-[10.5px] font-ds-mono text-[#DA314A] uppercase tracking-wider">
                {active.beforeTag}
              </span>
              <span className="text-[10.5px] font-ds-mono text-[#A3A3A3]">
                step {step + 1}/4
              </span>
            </div>
            <div className="text-[12.5px]/[18px] font-ds-mono text-[#171717] break-words">
              {active.beforeSnippet}
            </div>
            <div className="text-[12px]/[17px] font-ds-ui text-[#737373]">
              {active.beforeSub}
            </div>
          </div>

          {WORKFLOW_STEPS.map((item, idx) => {
            const isActive = idx === step;
            return (
              <button
                key={item.label}
                type="button"
                data-pencil-name={`Item ${idx + 1}`}
                onClick={() => setStep(idx)}
                className={`box-border w-full h-auto min-h-[49.5px] shrink-0 flex flex-row gap-[12px] py-3 px-2 -mx-2 rounded-[8px] justify-start items-start text-left cursor-pointer transition-colors [border-width:1px_0px_0px_0px] [border-style:solid] [border-color:#17171714] [margin-top:-0.5px] ${
                  isActive ? "bg-[#FFFFFF]" : "bg-transparent hover:bg-[#FFFFFF80]"
                }`}
              >
                <div
                  className={`box-border w-[22px] shrink-0 h-[22px] flex flex-row justify-center items-center rounded-[999px] transition-colors ${
                    isActive ? "bg-[#FEF2F2] text-[#DA314A]" : "bg-[#F5F5F5] text-[#A3A3A3]"
                  }`}
                >
                  <span className="text-[11px] font-ds-mono font-bold leading-none" aria-hidden="true">
                    ×
                  </span>
                </div>
                <div
                  className={`text-[15px]/[22px] box-border [flex:1_1_0] font-ds-sans font-normal tracking-[-0.2px] text-left transition-colors ${
                    isActive ? "text-[#171717]" : "text-[#737373]"
                  }`}
                >
                  {item.beforeText}
                </div>
              </button>
            );
          })}
        </div>

        {/* WITH SAIDLOOP */}
        <div
          data-pencil-name="With Saidloop"
          className="box-border [flex:1_1_0] [box-shadow:0px_4px_4px_#1717170A] flex flex-col gap-[4px] p-5 sm:p-[28px] justify-start items-start bg-[#FFFFFF] [outline:1px_solid_#17171714] [outline-offset:-0.5px] rounded-[16px]"
        >
          <div
            data-pencil-name="Head"
            className="box-border w-full h-fit shrink-0 flex flex-row flex-wrap gap-2 pb-3 justify-between items-center"
          >
            <div className="flex items-center gap-2">
              <div
                data-pencil-name="T"
                className="text-[18px]/[normal] box-border text-[#171717] font-ds-sans font-semibold tracking-[-0.36px] text-left whitespace-nowrap"
              >
                With Saidloop
              </div>
              <span className="text-[11px] font-ds-mono text-[#16A34A] bg-[#F0FDF4] px-2 py-0.5 rounded-[999px]">
                {active.afterTime}
              </span>
            </div>
            <div
              data-pencil-name="S"
              className="text-[12px]/[normal] box-border text-[#A3A3A3] font-ds-ui font-normal text-left whitespace-nowrap"
            >
              one loop, no copy-paste
            </div>
          </div>

          {/* Live animated mini-stage (With Saidloop) */}
          <div
            key={`after-${step}`}
            aria-live="polite"
            className="w-full mb-3 p-3.5 rounded-[10px] bg-[#0A0A0A] [outline:1px_solid_#171717] flex flex-col gap-1.5 animate-terminal-step"
          >
            <div className="flex items-center justify-between gap-2">
              <span className="inline-flex items-center gap-1.5 text-[10.5px] font-ds-mono text-[#22C55E] uppercase tracking-wider">
                <span className="w-[6px] h-[6px] rounded-full bg-[#22C55E] animate-status-pulse" />
                {active.afterTag}
              </span>
              <span className="text-[10.5px] font-ds-mono text-[#FFFFFF8C]">
                step {step + 1}/4
              </span>
            </div>
            <div className="text-[12.5px]/[18px] font-ds-mono text-[#FFFFFF] break-words">
              {active.afterSnippet}
            </div>
            <div className="text-[12px]/[17px] font-ds-ui text-[#FFFFFFB3]">
              {active.afterSub}
            </div>
          </div>

          {WORKFLOW_STEPS.map((item, idx) => {
            const isActive = idx === step;
            return (
              <button
                key={item.label}
                type="button"
                data-pencil-name={`Item ${idx + 1}`}
                onClick={() => setStep(idx)}
                className={`box-border w-full h-auto min-h-[49.5px] shrink-0 flex flex-row gap-[12px] py-3 px-2 -mx-2 rounded-[8px] justify-start items-start text-left cursor-pointer transition-colors [border-width:1px_0px_0px_0px] [border-style:solid] [border-color:#17171714] [margin-top:-0.5px] ${
                  isActive ? "bg-[#F0FDF480]" : "bg-transparent hover:bg-[#FAFAFA]"
                }`}
              >
                <div
                  className={`box-border w-[22px] shrink-0 h-[22px] flex flex-row justify-center items-center rounded-[999px] transition-colors ${
                    isActive ? "bg-[#16A34A] text-[#FFFFFF]" : "bg-[#F0FDF4] text-[#16A34A]"
                  }`}
                >
                  <span className="text-[11px] font-ds-mono font-bold leading-none" aria-hidden="true">
                    ✓
                  </span>
                </div>
                <div
                  className={`text-[15px]/[22px] box-border [flex:1_1_0] font-ds-sans tracking-[-0.2px] text-left transition-colors ${
                    isActive ? "text-[#171717] font-medium" : "text-[#171717] font-normal"
                  }`}
                >
                  {item.afterText}
                </div>
              </button>
            );
          })}
        </div>
      </div>
    </div>
  );
}

