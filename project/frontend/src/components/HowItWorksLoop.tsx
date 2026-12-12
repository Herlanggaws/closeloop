"use client";

import { useEffect, useState } from "react";

type TestBug = {
  id: number;
  title: string;
  capture: string;
  triage: string;
  fix: string;
  notify: string;
};

const TEST_BUGS: TestBug[] = [
  {
    id: 142,
    title: "Date filter doesn't refresh",
    capture: "#142 captured · Safari 18 + screenshot",
    triage: "#142 merged (3 reporters) · Sentry linked",
    fix: "Edit useFilter.ts (+4 −1) · tests pass",
    notify: "#142 fixed · 3 reporters notified ✓",
  },
  {
    id: 143,
    title: "Checkout button clipped on mobile",
    capture: "#143 captured · iOS 18 + 1 mark",
    triage: "#143 triaged · Web/iOS route attached",
    fix: "Edit CheckoutBar.tsx (+3 −1) · tests pass",
    notify: "#143 fixed · reporter notified ✓",
  },
  {
    id: 144,
    title: "CSV export drops currency symbol",
    capture: "#144 captured · Chrome 131 + console",
    triage: "#144 merged (2 reporters) · Replay linked",
    fix: "Edit exportCsv.ts (+5 −2) · tests pass",
    notify: "#144 fixed · 2 reporters notified ✓",
  },
];

type StepMeta = {
  num: string;
  name: string;
  title: string;
  desc: string;
  chips: readonly string[];
  monoChips?: boolean;
};

const STEPS: StepMeta[] = [
  {
    num: "01",
    name: "Step 01",
    title: "Users report in context",
    desc: "A Report button on web, a shake on mobile. Screenshot, device, app version, route and user id are attached automatically.",
    chips: ["Bug", "Idea", "Question"],
  },
  {
    num: "02",
    name: "Step 02",
    title: "You triage in one inbox",
    desc: "Filter by type, status and platform. Merge duplicates so one ticket carries every reporter. Sentry and PostHog context inline.",
    chips: ["3 reporters", "Sentry", "Replay"],
  },
  {
    num: "03",
    name: "Step 03",
    title: "Your agent fixes it",
    desc: "Cursor or Claude Code reads open reports over MCP, pulls full context, finds the root cause and edits the code.",
    chips: ["list_open_feedback", "get_feedback_context"],
    monoChips: true,
  },
  {
    num: "04",
    name: "Step 04",
    title: "Reporters hear back",
    desc: "mark_fixed sends your release note to everyone who reported it — by email and as a banner next time they open the app.",
    chips: ["Email", "In-app banner"],
  },
];

function StepIcon({ index, active }: { index: number; active: boolean }) {
  const stroke = active ? "#FFFFFF" : "#171717";
  if (index === 0) {
    return (
      <svg viewBox="0 0 16 16" fill="none" stroke={stroke} strokeWidth="1.4" strokeLinecap="round" strokeLinejoin="round" className="w-[18px] h-[18px] shrink-0" aria-hidden="true">
        <path d="M13.5 10a1.5 1.5 0 0 1-1.5 1.5H5l-2.5 2.5V3.5A1.5 1.5 0 0 1 4 2h8a1.5 1.5 0 0 1 1.5 1.5Z" />
        <path d="M8 5v2.5" />
        <path d="M8 9.5h.01" />
      </svg>
    );
  }
  if (index === 1) {
    return (
      <svg viewBox="0 0 16 16" fill="none" stroke={stroke} strokeWidth="1.4" strokeLinecap="round" strokeLinejoin="round" className="w-[18px] h-[18px] shrink-0" aria-hidden="true">
        <path d="M2.5 9h3l1.2 2h2.6l1.2-2h3" />
        <path d="M3.7 3.8 2.5 9v3.5A1.5 1.5 0 0 0 4 14h8a1.5 1.5 0 0 0 1.5-1.5V9l-1.2-5.2A1.5 1.5 0 0 0 10.8 2.5H5.2a1.5 1.5 0 0 0-1.5 1.3Z" />
      </svg>
    );
  }
  if (index === 2) {
    return (
      <svg viewBox="0 0 16 16" fill="none" stroke={stroke} strokeWidth="1.4" strokeLinecap="round" strokeLinejoin="round" className="w-[18px] h-[18px] shrink-0" aria-hidden="true">
        <rect x="2" y="2.5" width="12" height="11" rx="2" />
        <path d="M5 6.5 7 8.5 5 10.5" />
        <path d="M8.5 10.5h2.5" />
      </svg>
    );
  }
  return (
    <svg viewBox="0 0 16 16" fill="none" stroke={stroke} strokeWidth="1.4" strokeLinecap="round" strokeLinejoin="round" className="w-[18px] h-[18px] shrink-0" aria-hidden="true">
      <path d="M4.5 6.5a3.5 3.5 0 0 1 7 0c0 3 1.2 4 1.8 4.5H2.7c.6-.5 1.8-1.5 1.8-4.5Z" />
      <path d="M6.8 13a1.3 1.3 0 0 0 2.4 0" />
    </svg>
  );
}

export function HowItWorksLoop() {
  const [activeStep, setActiveStep] = useState(0);
  const [bugIndex, setBugIndex] = useState(0);
  const [runningDemo, setRunningDemo] = useState(false);
  const [hovered, setHovered] = useState(false);
  const [reducedMotion, setReducedMotion] = useState(false);

  useEffect(() => {
    const mq = window.matchMedia("(prefers-reduced-motion: reduce)");
    const sync = () => setReducedMotion(mq.matches);
    sync();
    mq.addEventListener("change", sync);
    return () => mq.removeEventListener("change", sync);
  }, []);

  // Fast cascade when user clicks "Send test bug", or gentle auto-loop when idle
  useEffect(() => {
    if (reducedMotion) return;

    if (runningDemo) {
      if (activeStep >= 3) {
        const finishTimer = window.setTimeout(() => {
          setRunningDemo(false);
        }, 1800);
        return () => window.clearTimeout(finishTimer);
      }
      const stepTimer = window.setTimeout(() => {
        setActiveStep((s) => s + 1);
      }, 1050);
      return () => window.clearTimeout(stepTimer);
    }

    if (hovered) return;
    const idleTimer = window.setInterval(() => {
      setActiveStep((s) => {
        const next = (s + 1) % 4;
        if (next === 0) setBugIndex((b) => (b + 1) % TEST_BUGS.length);
        return next;
      });
    }, 3000);
    return () => window.clearInterval(idleTimer);
  }, [runningDemo, activeStep, hovered, reducedMotion]);

  const bug = TEST_BUGS[bugIndex];
  const stepLines = [bug.capture, bug.triage, bug.fix, bug.notify];

  function fireTestBug() {
    setBugIndex((b) => (b + 1) % TEST_BUGS.length);
    setActiveStep(0);
    setRunningDemo(true);
  }

  return (
    <>
      <div
        data-pencil-name="Steps"
        onMouseEnter={() => setHovered(true)}
        onMouseLeave={() => setHovered(false)}
        onFocus={() => setHovered(true)}
        onBlur={() => setHovered(false)}
        className="box-border w-full h-fit shrink-0 grid grid-cols-1 sm:grid-cols-2 xl:flex xl:flex-row gap-0 justify-start items-stretch bg-[#FFFFFF] [outline:1px_solid_#17171714] [outline-offset:-0.5px] rounded-[16px] overflow-hidden"
      >
        {STEPS.map((step, idx) => {
          const isActive = activeStep === idx;
          const isCompleted = runningDemo && idx < activeStep;
          const isFinalActive = idx === 3 && isActive;

          return (
            <div
              key={step.num}
              data-pencil-name={step.name}
              onClick={() => {
                setRunningDemo(false);
                setActiveStep(idx);
              }}
              className={`relative box-border [flex:1_1_0] flex flex-col gap-4 sm:gap-[18px] p-5 sm:p-[28px] justify-between items-start cursor-pointer transition-colors duration-200 ${
                idx > 0
                  ? "[border-width:1px_0px_0px_0px] sm:[border-width:0px_0px_0px_1px] xl:[border-width:0px_0px_0px_1px] [border-style:solid] [border-color:#17171714] xl:[margin:0px_0px_0px_-0.5px]"
                  : ""
              } ${
                isFinalActive
                  ? "bg-[#F0FDF480]"
                  : isActive
                    ? "bg-[#FAFAFA]"
                    : idx === 3
                      ? "bg-[#FAFAFA80] hover:bg-[#FAFAFA]"
                      : "bg-[#FFFFFF] hover:bg-[#FAFAFA80]"
              }`}
            >
              {/* Top active progress bar */}
              <span
                aria-hidden="true"
                className={`absolute left-0 right-0 top-0 h-[2.5px] transition-opacity duration-250 ${
                  isFinalActive
                    ? "bg-[#16A34A] opacity-100"
                    : isActive
                      ? "bg-[#171717] opacity-100"
                      : isCompleted
                        ? "bg-[#16A34A80] opacity-100"
                        : "opacity-0"
                }`}
              />

              <div className="w-full flex flex-col gap-[18px]">
                <div
                  data-pencil-name="Top"
                  className="box-border w-full h-fit shrink-0 flex flex-row gap-0 justify-between items-center"
                >
                  <div
                    data-pencil-name="Icon Tile"
                    className={`box-border w-[36px] shrink-0 h-[36px] flex flex-row gap-0 justify-center items-center rounded-[10px] transition-colors duration-200 ${
                      isFinalActive
                        ? "bg-[#16A34A]"
                        : isActive || idx === 3
                          ? "bg-[#171717]"
                          : "bg-[#F5F5F5]"
                    }`}
                  >
                    <StepIcon index={idx} active={isActive || idx === 3} />
                  </div>
                  <div className="flex items-center gap-1.5">
                    {isCompleted && (
                      <span className="text-[11px] font-ds-mono text-[#16A34A]">✓</span>
                    )}
                    <div
                      data-pencil-name="Num"
                      className={`text-[12px]/[normal] box-border font-ds-mono font-normal text-left whitespace-nowrap transition-colors ${
                        isFinalActive
                          ? "text-[#16A34A] font-medium"
                          : isActive
                            ? "text-[#171717] font-medium"
                            : "text-[#A3A3A3]"
                      }`}
                    >
                      {step.num}
                    </div>
                  </div>
                </div>

                <div
                  data-pencil-name="Text"
                  className="box-border w-full h-fit shrink-0 flex flex-col gap-[8px] justify-start items-start"
                >
                  <div
                    data-pencil-name="Title"
                    className="text-[18px]/[normal] box-border text-[#171717] font-ds-sans font-semibold tracking-[-0.36px] text-left"
                  >
                    {step.title}
                  </div>
                  <div
                    data-pencil-name="Desc"
                    className="text-[14px]/[21px] box-border w-full text-[#737373] font-ds-sans font-normal tracking-[-0.2px] text-left"
                  >
                    {step.desc}
                  </div>
                </div>
              </div>

              <div className="w-full flex flex-col gap-2.5 pt-1">
                {/* Live payload chip when step is active or completed */}
                <div
                  className={`min-h-[26px] flex items-center transition-opacity duration-200 ${
                    isActive || isCompleted ? "opacity-100" : "opacity-0 pointer-events-none"
                  }`}
                >
                  {(isActive || isCompleted) && (
                    <span
                      key={`${bug.id}-${idx}`}
                      className={`inline-flex items-center gap-1.5 px-2 py-1 rounded-[6px] text-[11px] font-ds-mono max-w-full whitespace-normal animate-terminal-step ${
                        isFinalActive || isCompleted
                          ? "bg-[#F0FDF4] text-[#16A34A] [outline:1px_solid_#16A34A26]"
                          : "bg-[#171717] text-[#FFFFFF]"
                      }`}
                    >
                      {isActive && !isFinalActive && (
                        <span className="w-[5px] h-[5px] rounded-full bg-[#22C55E] animate-status-pulse" />
                      )}
                      {stepLines[idx]}
                    </span>
                  )}
                </div>

                <div className="w-full flex flex-wrap items-center justify-between gap-2">
                  <div
                    data-pencil-name="Chips"
                    className={`box-border h-fit flex ${
                      step.monoChips ? "flex-col" : "flex-row flex-wrap"
                    } gap-[6px] justify-start items-start`}
                  >
                    {step.chips.map((chip) => (
                      <div
                        key={chip}
                        data-pencil-name={chip}
                        className="box-border w-fit shrink-0 h-fit flex flex-row gap-0 p-[3px_7px] justify-start items-start bg-[#F5F5F5] [outline:1px_solid_#17171714] [outline-offset:-0.5px] rounded-[4px]"
                      >
                        <div
                          className={`text-[11px]/[normal] box-border text-[#737373] ${
                            step.monoChips ? "font-ds-mono" : "font-ds-ui"
                          } font-medium text-left whitespace-nowrap`}
                        >
                          {chip}
                        </div>
                      </div>
                    ))}
                  </div>

                  {idx === 0 && (
                    <button
                      type="button"
                      onClick={(e) => {
                        e.stopPropagation();
                        fireTestBug();
                      }}
                      className="inline-flex items-center gap-1 px-2.5 py-1 rounded-[6px] bg-[#171717] hover:bg-[#262626] text-[#FFFFFF] text-[11px] font-ds-mono cursor-pointer transition-transform active:scale-[0.97]"
                    >
                      {runningDemo ? `Running #${bug.id}…` : "Send test bug →"}
                    </button>
                  )}
                </div>
              </div>
            </div>
          );
        })}
      </div>

      {/* Loop Back footer bar (lights up green when Step 04 finishes) */}
      <div
        data-pencil-name="Loop Back"
        className="box-border w-full h-fit shrink-0 flex flex-row gap-[10px] justify-center items-center"
      >
        <svg
          data-pencil-name="Icon"
          data-icon-name="undo-2"
          data-icon-set="lucide"
          viewBox="0 0 16 16"
          fill="none"
          stroke="#16A34A"
          strokeWidth="1.5"
          strokeLinecap="round"
          strokeLinejoin="round"
          className={`w-[16px] h-[16px] shrink-0 transition-transform duration-300 ${
            activeStep === 3 ? "scale-110" : "scale-100"
          }`}
          aria-hidden="true"
        >
          <path d="M6 3 2.5 6.5 6 10" />
          <path d="M2.5 6.5h6.75a3.75 3.75 0 0 1 0 7.5H7" />
        </svg>
        <div
          data-pencil-name="Text"
          className={`text-[14px]/[normal] box-border font-ds-ui font-normal text-left [white-space:normal] transition-colors duration-200 ${
            activeStep === 3 ? "text-[#16A34A] font-medium" : "text-[#737373]"
          }`}
        >
          {activeStep === 3
            ? `Loop closed on #${bug.id} — users who hear back report the next bug before it churns them.`
            : "Users who hear back report again — and that's how you find the next bug before it churns someone."}
        </div>
      </div>
    </>
  );
}

