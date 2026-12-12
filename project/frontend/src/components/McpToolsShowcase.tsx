"use client";

import { useEffect, useState } from "react";

type ClientMode = "claude" | "cursor";

type McpToolItem = {
  name: string;
  desc: string;
  plan: "Free" | "Indie+";
  accent?: "green";
  claudePrompt: string;
  cursorPrompt: string;
  call: string;
  response: string;
};

const MCP_TOOLS: McpToolItem[] = [
  {
    name: "list_open_feedback",
    desc: "Open reports, filterable by type, platform and age.",
    plan: "Free",
    claudePrompt: "> what bugs came in today?",
    cursorPrompt: "@saidloop list open bugs from today",
    call: 'saidloop.list_open_feedback({ type: "bug", status: "open" })',
    response: "→ 3 open · #142 Web (2m) · #139 Android (18m) · #135 iOS (1h)",
  },
  {
    name: "get_feedback_context",
    desc: "Message, screenshot URL, device, build, route, Sentry and PostHog data.",
    plan: "Free",
    claudePrompt: "> inspect #142 and check Sentry",
    cursorPrompt: "@saidloop pull full context for #142",
    call: "saidloop.get_feedback_context({ id: 142 })",
    response: "→ Safari 18 · /transactions?range=7d · Sentry: TypeError (14 events)",
  },
  {
    name: "update_status",
    desc: "Move a ticket to in progress, won't fix or duplicate.",
    plan: "Indie+",
    claudePrompt: "> mark #142 in progress while I patch it",
    cursorPrompt: "@saidloop move #142 to in_progress",
    call: 'saidloop.update_status({ id: 142, status: "in_progress" })',
    response: "→ #142 updated: open → in_progress",
  },
  {
    name: "add_note",
    desc: "Leave an internal note with what the agent found.",
    plan: "Indie+",
    claudePrompt: "> log the root cause on #142",
    cursorPrompt: "@saidloop add root cause note to #142",
    call: 'saidloop.add_note({ id: 142, body: "dateRange missing in useMemo" })',
    response: "→ Internal note saved on #142 (visible to team only)",
  },
  {
    name: "mark_fixed",
    desc: "Close the ticket and notify every reporter with your release note.",
    plan: "Indie+",
    accent: "green",
    claudePrompt: "> ship fix and notify everyone on #142",
    cursorPrompt: "@saidloop mark #142 fixed and notify reporters",
    call: 'saidloop.mark_fixed({ id: 142, note: "Filters now refresh on date change." })',
    response: "→ #142 fixed · 3 reporters notified by email & in-app banner",
  },
];

export function McpToolsShowcase() {
  const [activeIndex, setActiveIndex] = useState(0);
  const [client, setClient] = useState<ClientMode>("claude");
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
      setActiveIndex((i) => (i + 1) % MCP_TOOLS.length);
    }, 3200);
    return () => window.clearInterval(id);
  }, [reducedMotion, hovered]);

  const activeTool = MCP_TOOLS[activeIndex];

  return (
    <div
      data-pencil-name="Tools"
      onMouseEnter={() => setHovered(true)}
      onMouseLeave={() => setHovered(false)}
      onFocus={() => setHovered(true)}
      onBlur={() => setHovered(false)}
      className="box-border w-full shrink-0 xl:max-w-[560px] xl:shrink h-fit flex flex-col gap-0 justify-start items-start bg-[#171717] [outline:1px_solid_#FFFFFF1A] [outline-offset:-0.5px] rounded-[16px] overflow-hidden"
    >
      {/* Header (JSON-RPC 2.0 removed; replaced with IDE/CLI switcher + Pause control) */}
      <div
        data-pencil-name="Head"
        className="box-border w-full h-auto min-h-[47.5px] shrink-0 flex flex-row flex-wrap gap-2 px-4 sm:px-5 py-3 justify-between items-center [border-width:0px_0px_1px_0px] [border-style:solid] [border-color:#FFFFFF1A] [margin:0px_0px_-0.5px_0px]"
      >
        <div
          data-pencil-name="T"
          className="text-[13px]/[normal] box-border text-[#FFFFFF] font-ds-ui font-medium text-left whitespace-nowrap"
        >
          Tools
        </div>
        <div className="flex items-center gap-1.5">
          <div
            role="tablist"
            aria-label="Preview MCP client"
            className="flex items-center gap-0.5 p-0.5 rounded-[6px] bg-[#0A0A0A] [outline:1px_solid_#FFFFFF14]"
          >
            <button
              type="button"
              role="tab"
              aria-selected={client === "claude"}
              onClick={() => setClient("claude")}
              className={`px-2 py-0.5 rounded-[4px] text-[11px] font-ds-mono cursor-pointer transition-colors ${
                client === "claude"
                  ? "bg-[#262626] text-[#FFFFFF]"
                  : "text-[#FFFFFF8C] hover:text-[#FFFFFF]"
              }`}
            >
              Claude Code
            </button>
            <button
              type="button"
              role="tab"
              aria-selected={client === "cursor"}
              onClick={() => setClient("cursor")}
              className={`px-2 py-0.5 rounded-[4px] text-[11px] font-ds-mono cursor-pointer transition-colors ${
                client === "cursor"
                  ? "bg-[#262626] text-[#FFFFFF]"
                  : "text-[#FFFFFF8C] hover:text-[#FFFFFF]"
              }`}
            >
              Cursor
            </button>
          </div>
        </div>
      </div>

      {/* Tool rows */}
      <div role="listbox" aria-label="Saidloop MCP tools" className="w-full flex flex-col">
        {MCP_TOOLS.map((tool, idx) => {
          const isActive = idx === activeIndex;
          const isGreen = tool.accent === "green";
          return (
            <button
              key={tool.name}
              type="button"
              role="option"
              aria-selected={isActive}
              data-pencil-name={tool.name}
              onClick={() => setActiveIndex(idx)}
              className={`relative box-border w-full h-auto min-h-[68px] shrink-0 flex flex-row gap-3 sm:gap-[14px] p-4 sm:p-[15px_20px] justify-start items-start text-left cursor-pointer transition-colors duration-200 ${
                idx > 0
                  ? "[border-width:1px_0px_0px_0px] [border-style:solid] [border-color:#FFFFFF1A] [margin:-0.5px_0px_0px_0px]"
                  : ""
              } ${
                isGreen
                  ? isActive
                    ? "bg-[#22C55E22]"
                    : "bg-[#22C55E10] hover:bg-[#22C55E1A]"
                  : isActive
                    ? "bg-[#FFFFFF0F]"
                    : "bg-transparent hover:bg-[#FFFFFF08]"
              }`}
            >
              <span
                aria-hidden="true"
                className={`absolute left-0 top-0 bottom-0 w-[2.5px] transition-opacity duration-200 ${
                  isGreen ? "bg-[#22C55E]" : "bg-[#FFFFFF]"
                } ${isActive ? "opacity-100" : "opacity-0"}`}
              />
              <div className="box-border [flex:1_1_0] h-fit flex flex-col gap-[4px] justify-start items-start">
                <div className="flex items-center gap-2">
                  <span
                    aria-hidden="true"
                    className={`w-[6px] h-[6px] rounded-full shrink-0 transition-colors ${
                      isActive
                        ? isGreen
                          ? "bg-[#22C55E] animate-status-pulse"
                          : "bg-[#FFFFFF] animate-status-pulse"
                        : "bg-[#FFFFFF33]"
                    }`}
                  />
                  <div
                    data-pencil-name="Name"
                    className={`text-[13px]/[normal] box-border font-ds-mono font-medium text-left whitespace-nowrap ${
                      isGreen ? "text-[#22C55E]" : "text-[#FFFFFF]"
                    }`}
                  >
                    {tool.name}
                  </div>
                </div>
                <div
                  data-pencil-name="Desc"
                  className="text-[13px]/[19px] box-border w-full text-[#FFFFFFB3] font-ds-ui font-normal text-left pl-[14px]"
                >
                  {tool.desc}
                </div>
              </div>
              <div
                data-pencil-name="Plan"
                className="box-border w-fit shrink-0 h-fit flex flex-row gap-0 p-[2px_6px] justify-start items-start [outline:1px_solid_#FFFFFF1A] [outline-offset:-0.5px] rounded-[4px]"
              >
                <div className="text-[11px]/[normal] box-border text-[#FFFFFFB3] font-ds-ui font-medium text-left whitespace-nowrap">
                  {tool.plan}
                </div>
              </div>
            </button>
          );
        })}
      </div>

      {/* Mini IDE / CLI live call preview */}
      <div
        aria-live="polite"
        className="box-border w-full bg-[#0A0A0A] [border-width:1px_0px_0px_0px] [border-style:solid] [border-color:#FFFFFF1A] p-4 sm:p-[14px_20px] flex flex-col gap-[8px]"
      >
        <div className="w-full flex items-center justify-between gap-2">
          <span className="text-[11px] font-ds-mono text-[#FFFFFF8C]">
            {client === "claude" ? "Claude Code · CLI" : "Cursor · Composer"}
          </span>
          <span className="text-[10.5px] font-ds-mono text-[#22C55E]">
            live tool call ({activeIndex + 1}/{MCP_TOOLS.length})
          </span>
        </div>
        <div
          key={`${client}-${activeTool.name}`}
          className="flex flex-col gap-[5px] font-ds-mono text-[12px]/[18px] animate-terminal-step"
        >
          <div className="text-[#FFFFFF] font-medium">
            {client === "claude" ? activeTool.claudePrompt : activeTool.cursorPrompt}
          </div>
          <div className="text-[#FFFFFFB3] break-all">
            <span className="text-[#22C55E]">●</span> {activeTool.call}
          </div>
          <div className="text-[#FFFFFF8C] pl-[12px]">{activeTool.response}</div>
        </div>
      </div>
    </div>
  );
}

