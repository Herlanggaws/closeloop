/* Auto-converted from closeloop.pen S-01 Landing Page for pixel-perfect review */
"use client";

import { useEffect, useState } from "react";
import { BeforeAfterWorkflow } from "@/components/BeforeAfterWorkflow";
import { FeaturesBentoSlideshow } from "@/components/FeaturesBentoSlideshow";
import { HeroInteractiveDemo } from "@/components/HeroInteractiveDemo";
import { HowItWorksLoop } from "@/components/HowItWorksLoop";
import { McpToolsShowcase } from "@/components/McpToolsShowcase";
import { LandingNav } from "@/components/LandingNav";
import { MarketingFooter } from "@/components/MarketingFooter";
import { WaitlistForm } from "@/components/WaitlistForm";
import { LANDING_FAQ_ITEMS } from "@/lib/landing-faq";
import { AUTO_PR_VISIBLE, visiblePlans, type PlanInfo } from "@/lib/plans";

const MCP_SNIPPETS = {
  claude: `claude mcp add saidloop \\\n  --transport http https://api.saidloop.com/mcp \\\n  --header "Authorization: Bearer cl_live_••••••••3f9a"`,
  cursor: `{\n  "mcpServers": {\n    "saidloop": {\n      "url": "https://api.saidloop.com/mcp",\n      "headers": { "Authorization": "Bearer cl_live_••••••••3f9a" }\n    }\n  }\n}`,
} as const;

function McpSnippetBox() {
  const [tab, setTab] = useState<"claude" | "cursor">("claude");
  const [copied, setCopied] = useState(false);

  function copySnippet() {
    if (typeof navigator !== "undefined" && navigator.clipboard) {
      navigator.clipboard.writeText(MCP_SNIPPETS[tab]).catch(() => {});
    }
    setCopied(true);
    window.setTimeout(() => setCopied(false), 1800);
  }

  return (
    <div
      data-pencil-name="Install Snippet"
      className="box-border w-full h-fit shrink-0 flex flex-col gap-0 justify-start items-start bg-[#171717] [outline:1px_solid_#FFFFFF1A] [outline-offset:-0.5px] rounded-[12px] overflow-hidden"
    >
      <div
        data-pencil-name="Tabs"
        role="tablist"
        aria-label="MCP client setup"
        className="box-border w-full h-[38.5px] shrink-0 flex flex-row gap-[4px] px-3 justify-start items-center overflow-x-auto [border-width:0px_0px_1px_0px] [border-style:solid] [border-color:#FFFFFF1A] [margin:0px_0px_-0.5px_0px]"
      >
        <button
          type="button"
          role="tab"
          aria-selected={tab === "claude"}
          data-pencil-name="Claude Code"
          onClick={() => setTab("claude")}
          className={`box-border shrink-0 h-[38.25px] flex flex-row gap-0 p-[12px_8px] justify-start items-center cursor-pointer transition-colors ${
            tab === "claude"
              ? "text-[#FFFFFF] [border-width:0px_0px_1.5px_0px] [border-style:solid] [border-color:#FFFFFF] [margin:0px_0px_-0.75px_0px]"
              : "text-[#FFFFFFB3] hover:text-[#FFFFFF]"
          }`}
        >
          <span className="text-[12px]/[normal] font-ds-ui font-medium whitespace-nowrap">
            Claude Code
          </span>
        </button>
        <button
          type="button"
          role="tab"
          aria-selected={tab === "cursor"}
          data-pencil-name="Cursor"
          onClick={() => setTab("cursor")}
          className={`box-border shrink-0 h-[38.25px] flex flex-row gap-0 p-[12px_8px] justify-start items-center cursor-pointer transition-colors ${
            tab === "cursor"
              ? "text-[#FFFFFF] [border-width:0px_0px_1.5px_0px] [border-style:solid] [border-color:#FFFFFF] [margin:0px_0px_-0.75px_0px]"
              : "text-[#FFFFFFB3] hover:text-[#FFFFFF]"
          }`}
        >
          <span className="text-[12px]/[normal] font-ds-ui font-medium whitespace-nowrap">
            Cursor
          </span>
        </button>
        <div className="flex-1" />
        <button
          type="button"
          onClick={copySnippet}
          aria-label="Copy MCP snippet"
          className="inline-flex items-center gap-1.5 text-[11px] font-ds-mono text-[#FFFFFFB3] hover:text-[#FFFFFF] cursor-pointer px-2 py-1 rounded transition-colors"
        >
          {copied ? (
            <span className="text-[#22C55E]">Copied</span>
          ) : (
            <span>Copy</span>
          )}
        </button>
      </div>
      <div
        data-pencil-name="Code"
        className="box-border w-full h-fit shrink-0 flex flex-row gap-0 p-[20px] justify-start items-start overflow-x-auto"
      >
        <pre
          data-pencil-name="Line"
          className="m-0 text-[13px]/[22px] box-border [flex:1_1_0] text-[#E5E5E5] font-ds-mono font-normal text-left whitespace-pre"
        >
          {MCP_SNIPPETS[tab]}
        </pre>
      </div>
    </div>
  );
}

type Props = {
  onJoinWaitlist?: () => void;
};

function FaqChevron({ open }: { open: boolean }) {
  return (
    <svg
      data-pencil-name="Chevron"
      data-icon-name={open ? "chevron-up" : "chevron-down"}
      data-icon-set="lucide"
      viewBox="0 0 14 14"
      preserveAspectRatio="xMidYMid meet"
      xmlns="http://www.w3.org/2000/svg"
      className={`box-border w-[16px] shrink-0 h-[16px] transition-[transform,color] duration-250 ease-[cubic-bezier(0.23,1,0.32,1)] motion-reduce:transition-none ${
        open ? "rotate-180 text-[#171717]" : "rotate-0 text-[#A3A3A3]"
      }`}
      aria-hidden
    >
      <path
        d="M3.34619 4.68945q-0.25293 0.08545-0.37939 0.30762-0.04102 0.08545-0.04102 0.25293 0 0.16748 0.04785 0.25977 0.05127 0.08887 1.8628 1.9038 1.81494 1.81152 1.9038 1.8628 0.09229 0.04785 0.25977 0.04785 0.16748 0 0.25635-0.04785 0.09229-0.05127 1.90381-1.8628 1.81494-1.81494 1.86279-1.9038 0.05127-0.09229 0.05127-0.25977 0-0.16748-0.04102-0.25293-0.09912-0.16748-0.28027-0.2666-0.05811-0.02734-0.09912-0.04102-0.04102-0.01367-0.15381-0.01367-0.11279 0-0.15381 0.01367-0.04101 0.01367-0.11279 0.04102-0.09912 0.05811-1.66455 1.62695l-1.56885 1.56543-2.82666-2.81299q-0.31104-0.29395-0.42041-0.37939-0.08545-0.05469-0.19824-0.05469l-0.02735 0q-0.14014 0-0.18115 0.01367z"
        fill="currentColor"
      />
    </svg>
  );
}

function FaqList() {
  const [openIndex, setOpenIndex] = useState<number | null>(0);

  const toggle = (index: number) => {
    setOpenIndex((current) => (current === index ? null : index));
  };

  return (
    <div
      data-pencil-name="List"
      className="box-border [flex:1_1_0] h-fit flex flex-col gap-0 justify-start items-start [border-width:1px_0px_0px_0px] [border-style:solid] [border-color:#1717171F] [margin:-0.5px_0px_0px_0px] w-full max-w-[800px]"
    >
      {LANDING_FAQ_ITEMS.map((item, index) => {
        const isOpen = openIndex === index;
        const answerId = `faq-answer-${index}`;

        return (
          <div
            key={item.question}
            data-pencil-name={item.question}
            className="box-border w-full max-w-[800px] h-fit shrink-0 flex flex-col p-[20px_0px] justify-start items-start [border-width:0px_0px_1px_0px] [border-style:solid] [border-color:#1717171F] [margin:0px_0px_-0.5px_0px]"
          >
            <button
              type="button"
              data-pencil-name="Head"
              aria-expanded={isOpen}
              aria-controls={answerId}
              onClick={() => toggle(index)}
              className="group cursor-pointer border-0 bg-transparent p-0 box-border w-full h-fit shrink-0 flex flex-row gap-[16px] justify-start items-center text-left"
            >
              <div
                data-pencil-name="Question"
                className="text-[16px]/[normal] box-border [flex:1_1_0] text-[#171717] group-hover:text-[#525252] font-ds-sans font-medium tracking-[-0.2px] text-left transition-colors duration-150"
              >
                {item.question}
              </div>
              <FaqChevron open={isOpen} />
            </button>
            <div
              id={answerId}
              role="region"
              aria-hidden={!isOpen}
              className={`grid w-full transition-[grid-template-rows,opacity] duration-250 ease-[cubic-bezier(0.23,1,0.32,1)] motion-reduce:transition-none ${
                isOpen ? "grid-rows-[1fr] opacity-100" : "grid-rows-[0fr] opacity-0"
              }`}
            >
              <div className="overflow-hidden">
                <div
                  data-pencil-name="Answer"
                  className="pt-[10px] text-[14px]/[21px] box-border w-full text-[#737373] font-ds-sans font-normal tracking-[-0.2px] text-left"
                >
                  {item.answer}
                </div>
              </div>
            </div>
          </div>
        );
      })}
    </div>
  );
}

type BillingPeriod = "monthly" | "yearly";

// Per month. Yearly is the annual total (plans.ts yearlyPrice) divided by 12, unrounded.
const PLAN_PRICES = {
  indie: { monthly: "15", yearly: "12.50" },
  studio: { monthly: "39", yearly: "32.50" },
  business: { monthly: "149", yearly: "124" },
} as const;

const PRICING_CHECK_PATH =
  "M11.48096 2.95313q-0.07178 0.01367-0.12989 0.0581-0.05469 0.04102-3.07617 3.06592l-3.0249 3.00781-1.28857-1.28857q-1.28857-1.28516-1.38086-1.32618-0.08887-0.04443-0.22217-0.04443-0.1333 0-0.23242 0.0376-0.0957 0.03418-0.18799 0.11279-0.08887 0.0752-0.1333 0.1709-0.02734 0.07178-0.03418 0.11279-0.00684 0.04102-0.00684 0.14014l0 0.04102q-0.01367 0.11279 0.04102 0.19824 0.07178 0.10938 0.36572 0.40332 0.19482 0.21191 0.96729 0.98096l1.49707 1.48339q0.28027 0.2666 0.38964 0.33838 0.07178 0.05469 0.18457 0.04102l0.09571 0.01367q0.07178 0 0.14013-0.02734 0.08545-0.07178 0.32129-0.28711 0.23926-0.21875 0.79981-0.76221l2.2832-2.2832q2.08496-2.09863 2.7002-2.71387 0.61524-0.61865 0.64599-0.68701 0.04102-0.08545 0.04102-0.23926 0-0.09912-0.00684-0.14014-0.00684-0.04102-0.03418-0.11279-0.04443-0.08203-0.13672-0.16406-0.08887-0.08545-0.18115-0.11963-0.08887-0.0376-0.20849-0.0376-0.11963 0-0.18799 0.02734z";

type Early50Promo = {
  limit: number;
  claimed: number;
  remaining: number;
  available: boolean;
};

const API_BASE = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";

const PRICING_CARD_COPY: Record<
  PlanInfo["id"],
  { period: string; cta: string; badge?: string; dark?: boolean; comingSoon?: boolean }
> = {
  free: { period: "forever", cta: "Start free" },
  indie: {
    period: "/ month",
    cta: "Claim 3 months free",
    badge: "First 50 · 3 months free",
    dark: true,
  },
  studio: { period: "/ month", cta: "Coming soon", badge: "Coming soon", comingSoon: true },
  business: { period: "/ month and up", cta: "Talk to us" },
};

function PricingCard({
  plan,
  billingPeriod,
  promo,
  onCta,
}: {
  plan: PlanInfo;
  billingPeriod: BillingPeriod;
  promo: Early50Promo | null;
  onCta: () => void;
}) {
  const copy = PRICING_CARD_COPY[plan.id];
  const dark = Boolean(copy.dark);
  const comingSoon = Boolean(copy.comingSoon);
  const amount = plan.id === "free" ? "$0" : `$${PLAN_PRICES[plan.id][billingPeriod]}`;
  const isIndie = plan.id === "indie";
  const indiePromoOpen = isIndie && (promo === null || promo.available);
  const badgeText = isIndie
    ? indiePromoOpen
      ? promo
        ? `${promo.remaining}/${promo.limit} left · 3 mo free`
        : copy.badge
      : "Most popular"
    : copy.badge;
  const ctaLabel = isIndie
    ? indiePromoOpen
      ? "Claim 3 months free"
      : "Start Indie"
    : copy.cta;

  return (
    <div
      data-pencil-name={plan.name}
      className={`box-border [flex:1_1_0] h-auto flex flex-col gap-[24px] p-6 sm:p-[28px] justify-start items-start rounded-[16px] transition-all duration-200 ease-[cubic-bezier(0.23,1,0.32,1)] ${
        dark
          ? "[box-shadow:0px_16px_40px_#1717172E] bg-[#0A0A0A] [outline:1px_solid_#22C55E40] [outline-offset:-0.5px] hover:-translate-y-1.5"
          : comingSoon
            ? "[box-shadow:0px_4px_4px_#1717170A] bg-[#FAFAFA] [outline:1px_solid_#17171714] [outline-offset:-0.5px] opacity-85"
            : "[box-shadow:0px_4px_4px_#1717170A] bg-[#FFFFFF] [outline:1px_solid_#17171714] [outline-offset:-0.5px] hover:-translate-y-1"
      }`}
    >
      <div
        data-pencil-name="Head"
        className="box-border w-full h-fit shrink-0 flex flex-row gap-2 justify-between items-center"
      >
        <div
          data-pencil-name="Name"
          className={`text-[18px]/[normal] box-border font-ds-sans font-semibold tracking-[-0.36px] text-left [white-space:nowrap] ${
            dark ? "text-[#FFFFFF]" : "text-[#171717]"
          }`}
        >
          {plan.name}
        </div>
        {badgeText && (
          <div
            data-pencil-name="Badge"
            className={`box-border w-fit shrink-0 h-fit flex flex-row gap-1.5 p-[3px_8px] justify-start items-center rounded-[999px] ${
              dark && indiePromoOpen
                ? "bg-[#22C55E26]"
                : dark
                  ? "bg-[#FFFFFF1A]"
                  : "bg-[#F5F5F5] [outline:1px_solid_#17171714]"
            }`}
          >
            {dark && indiePromoOpen && (
              <span
                aria-hidden="true"
                className="w-[6px] h-[6px] rounded-full bg-[#22C55E] animate-status-pulse"
              />
            )}
            <span
              data-pencil-name="L"
              className={`text-[11px]/[normal] box-border font-ds-ui font-medium text-left [white-space:nowrap] ${
                dark && indiePromoOpen
                  ? "text-[#22C55E]"
                  : dark
                    ? "text-[#FFFFFF]"
                    : "text-[#737373]"
              }`}
            >
              {badgeText}
            </span>
          </div>
        )}
      </div>
      <div
        key={`${plan.id}-${billingPeriod}`}
        data-pencil-name="Price"
        className="box-border w-fit h-fit shrink-0 flex flex-row gap-[6px] justify-start items-end animate-terminal-step"
      >
        <div
          data-pencil-name="Amount"
          className={`text-[44px]/[44px] box-border font-ds-sans font-medium tracking-[-1.4px] text-left [white-space:nowrap] ${
            dark ? "text-[#FFFFFF]" : "text-[#171717]"
          }`}
        >
          {amount}
        </div>
        <div
          data-pencil-name="Period"
          className={`text-[13px]/[normal] box-border font-ds-ui font-normal text-left [white-space:nowrap] ${
            dark ? "text-[#FFFFFFB3]" : "text-[#737373]"
          }`}
        >
          {copy.period}
          {billingPeriod === "yearly" && plan.yearlyPrice && (
            <span className="block">{plan.yearlyPrice} / year</span>
          )}
        </div>
      </div>
      <div className="box-border w-full flex flex-col gap-[8px]">
        <div
          data-pencil-name="Desc"
          className={`text-[14px]/[normal] box-border font-ds-ui font-normal text-left [white-space:normal] ${
            dark ? "text-[#FFFFFFB3]" : "text-[#737373]"
          }`}
        >
          {plan.landing.desc}
        </div>
        <div
          data-pencil-name="Limits"
          className={`text-[11.5px]/[16px] box-border font-ds-ui font-normal text-left [white-space:normal] ${
            dark ? "text-[#FFFFFF80]" : "text-[#A3A3A3]"
          }`}
        >
          {plan.landing.limits}
        </div>
      </div>

      {comingSoon ? (
        <button
          type="button"
          disabled
          aria-disabled="true"
          data-pencil-name="CTA"
          className="cursor-not-allowed border-0 box-border w-full h-[40px] shrink-0 flex flex-row gap-[8px] p-[0px_16px] justify-center items-center bg-[#F5F5F5] [outline:1px_solid_#17171714] [outline-offset:-0.5px] rounded-[6px]"
        >
          <div
            data-pencil-name="Label"
            className="text-[14px]/[normal] box-border text-[#A3A3A3] font-ds-sans font-medium tracking-[-0.2px] text-left [white-space:nowrap]"
          >
            {ctaLabel}
          </div>
        </button>
      ) : plan.id === "free" || plan.id === "indie" ? (
        <a
          href="/signup"
          data-pencil-name="CTA"
          className={`cursor-pointer border-0 no-underline transition-all duration-150 ease-[cubic-bezier(0.23,1,0.32,1)] active:scale-[0.97] box-border w-full h-[40px] shrink-0 [box-shadow:0px_4px_4px_#1717170A] flex flex-row gap-[8px] p-[0px_16px] justify-center items-center rounded-[6px] ${
            dark
              ? "bg-[#FFFFFF] hover:bg-[#F5F5F5]"
              : "bg-[#FFFFFF] hover:bg-[#FAFAFA] [outline:1px_solid_#1717171F] [outline-offset:-0.5px]"
          }`}
        >
          <div
            data-pencil-name="Label"
            className="text-[14px]/[normal] box-border text-[#171717] font-ds-sans font-medium tracking-[-0.2px] text-left [white-space:nowrap]"
          >
            {ctaLabel}
          </div>
        </a>
      ) : (
        <button
          type="button"
          onClick={onCta}
          data-pencil-name="CTA"
          className={`cursor-pointer border-0 no-underline transition-transform duration-150 ease-[cubic-bezier(0.23,1,0.32,1)] active:scale-[0.97] box-border w-full h-[40px] shrink-0 [box-shadow:0px_4px_4px_#1717170A] flex flex-row gap-[8px] p-[0px_16px] justify-center items-center bg-[#FFFFFF] rounded-[6px] ${
            dark ? "" : "[outline:1px_solid_#1717171F] [outline-offset:-0.5px]"
          }`}
        >
          <div
            data-pencil-name="Label"
            className="text-[14px]/[normal] box-border text-[#171717] font-ds-sans font-medium tracking-[-0.2px] text-left [white-space:nowrap]"
          >
            {ctaLabel}
          </div>
        </button>
      )}
      <div
        data-pencil-name="Features"
        className={`box-border w-full h-fit shrink-0 flex flex-col gap-[12px] p-[24px_0px_0px_0px] justify-start items-start [border-width:1px_0px_0px_0px] [border-style:solid] [margin:-0.5px_0px_0px_0px] ${
          dark ? "[border-color:#FFFFFF1A]" : "[border-color:#17171714]"
        }`}
      >
        {plan.landing.features.map((feature) => (
          <div
            key={feature}
            data-pencil-name={feature}
            className="box-border w-full h-fit shrink-0 flex flex-row gap-[10px] justify-start items-start"
          >
            <svg
              data-pencil-name="Check"
              data-icon-name="check"
              data-icon-set="lucide"
              viewBox="0 0 13.99993896484375 14"
              preserveAspectRatio="xMidYMid meet"
              xmlns="http://www.w3.org/2000/svg"
              className="box-border w-[16px] shrink-0 h-[16px]"
            >
              <path d={PRICING_CHECK_PATH} fill={dark ? "#FFFFFF" : "#171717"} />
            </svg>
            <div
              data-pencil-name="T"
              className={`text-[13.5px]/[18px] box-border [flex:1_1_0] font-ds-ui font-normal text-left ${
                dark ? "text-[#FFFFFF]" : "text-[#171717]"
              }`}
            >
              {feature}
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}

export function LandingPageDesign({ onJoinWaitlist }: Props) {
  const openWaitlist = onJoinWaitlist ?? (() => {});
  const [billingPeriod, setBillingPeriod] = useState<BillingPeriod>("monthly");
  const [promo, setPromo] = useState<Early50Promo | null>(null);
  const isYearly = billingPeriod === "yearly";

  useEffect(() => {
    let cancelled = false;
    fetch(`${API_BASE}/api/promo/early50`)
      .then((res) => (res.ok ? res.json() : null))
      .then((data: Early50Promo | null) => {
        if (!cancelled && data && typeof data.remaining === "number") {
          setPromo(data);
        }
      })
      .catch(() => {});
    return () => {
      cancelled = true;
    };
  }, []);

  return (
    <>
<div
      data-pencil-name="S-01 Landing Page"
      className="box-border flex h-fit w-full flex-col items-start justify-start gap-0 overflow-x-hidden bg-[#F7F7F7]"
    >
      <button type="button" onClick={openWaitlist} id="announcement" data-pencil-name="Announcement" className="cursor-pointer border-0 no-underline transition-opacity duration-150 ease-[cubic-bezier(0.23,1,0.32,1)] hover:opacity-90 block w-full box-border min-h-[36px] h-auto shrink-0 flex flex-row gap-[8px] justify-center items-center bg-[#0A0A0A] px-4 py-2">
        <div
          data-pencil-name="Text"
          className="text-[12px] sm:text-[13px] box-border text-[#FFFFFF] font-ds-ui font-normal text-center sm:text-left [white-space:normal] sm:[white-space:nowrap]"
        >
          First 50 waitlist builders get Indie free for 3 months. Check your invite email for your code.
        </div>
        <svg
          data-pencil-name="Arrow"
          data-icon-name="arrow-right"
          data-icon-set="lucide"
          viewBox="0 0 13.99993896484375 14"
          preserveAspectRatio="xMidYMid meet"
          xmlns="http://www.w3.org/2000/svg"
          className="box-border w-[14px] shrink-0 h-[14px]"
        >
          <path
            d="M6.90088 2.35156q-0.18115 0.02734-0.32129 0.16748-0.11279 0.11279-0.14697 0.28028-0.03418 0.16748 0.02051 0.32129 0.02734 0.08545 0.25976 0.3247 0.23242 0.23584 1.36377 1.37061 1.58252 1.58252 1.58252 1.59619 0 0.01367-3.45557 0.01367l-3.44531 0-0.08545 0.04102q-0.22217 0.11279-0.30078 0.33838-0.0752 0.22217 0.00684 0.43408 0.05811 0.0957 0.14013 0.18115 0.08545 0.08203 0.16748 0.11963 0.08545 0.03418 0.53321 0.03418l3.01123 0q3.42822 0 3.42822 0.01367 0 0.01367-1.58252 1.59619-1.13135 1.13477-1.36377 1.37402-0.23242 0.23584-0.25976 0.3213-0.05469 0.15381-0.02051 0.32128 0.03418 0.16748 0.14697 0.28028 0.18115 0.18115 0.42041 0.18115l0.04102 0q0.11279 0 0.19824-0.05469 0.14014-0.09912 0.51611-0.46484l1.68164-1.67822q2.1123-2.10205 2.15332-2.18409 0.07178-0.12646 0.07178-0.28027 0-0.15381-0.07178-0.28027-0.04102-0.08203-2.1499-2.18067-2.10547-2.10205-2.17725-2.13623-0.06836-0.0376-0.23584-0.06494-0.04102 0-0.12646 0.01367z"
            fill="#FFFFFF"
           />
        </svg>
      </button>
      <LandingNav onJoinWaitlist={openWaitlist} />
      <section
        id="hero" data-pencil-name="Hero"
        aria-labelledby="hero-heading"
        className="box-border w-full h-fit shrink-0 flex flex-col gap-[28px] px-5 pt-12 sm:px-10 sm:pt-16 lg:px-[max(80px,calc((100%-1280px)/2))] lg:pt-[88px] justify-start items-center bg-[#FFFFFF]"
      >
        <div
          data-pencil-name="Beta Pill"
          className="box-border w-fit h-fit shrink-0 [box-shadow:0px_1px_2px_#0000000A] flex flex-row gap-[8px] p-[6px_12px] justify-start items-center bg-[#FFFFFF] [outline:1px_solid_#1717171F] [outline-offset:-0.5px] rounded-[999px]"
        >
          <div
            data-pencil-name="Dot"
            className="box-border w-[6px] shrink-0 h-[6px] bg-[#22C55E] rounded-[50%]"
          ></div>
          <div
            data-pencil-name="Label"
            className="text-[13px]/[normal] box-border text-[#171717] font-ds-sans font-medium tracking-[-0.13px] text-left [white-space:nowrap]"
          >
            MCP server for Cursor and Claude Code
          </div>
        </div>
        <h1
          id="hero-heading"
          data-pencil-name="Headline"
          className="m-0 box-border w-full max-w-[900px] h-fit shrink-0 flex flex-col gap-0 justify-start items-center font-ds-sans font-medium text-center"
        >
          <span
            data-pencil-name="Line 1"
            className="text-[34px]/[1.05] sm:text-[48px] lg:text-[68px] lg:leading-[69px] box-border text-[#171717] tracking-[-1.2px] sm:tracking-[-1.8px] lg:tracking-[-2.4px] text-center lg:text-left [white-space:normal] lg:[white-space:nowrap]"
          >
            Users report it. Your AI fixes it.
          </span>
          <span
            data-pencil-name="Line 2"
            className="text-[34px]/[1.05] sm:text-[48px] lg:text-[68px] lg:leading-[69px] box-border text-[#17171780] tracking-[-1.2px] sm:tracking-[-1.8px] lg:tracking-[-2.4px] text-center lg:text-left [white-space:normal] lg:[white-space:nowrap]"
          >
            Saidloop tells them it's done.
          </span>
        </h1>
        <div
          data-pencil-name="Subhead"
          className="text-[16px]/[24px] sm:text-[18px] sm:leading-[27px] box-border w-full max-w-[640px] text-[#737373] font-ds-sans font-normal tracking-[-0.3px] text-center"
        >
          Bug reports and ideas from inside your web and mobile app, with screenshots and context,
          ready for Cursor or Claude Code over MCP. When the fix ships, the person who reported it
          hears back.
        </div>
        <div
          data-pencil-name="Meta"
          className="box-border w-full max-w-[640px] h-fit shrink-0 flex flex-col sm:flex-row gap-3 sm:gap-[20px] justify-center items-center flex-wrap"
        >
          <div
            data-pencil-name="Free plan, no card"
            className="box-border w-fit shrink-0 h-fit flex flex-row gap-[6px] justify-start items-center"
          >
            <svg
              data-pencil-name="Icon"
              data-icon-name="check"
              data-icon-set="lucide"
              viewBox="0 0 13.99993896484375 14"
              preserveAspectRatio="xMidYMid meet"
              xmlns="http://www.w3.org/2000/svg"
              className="box-border w-[14px] shrink-0 h-[14px]"
            >
              <path
                d="M11.48096 2.95313q-0.07178 0.01367-0.12989 0.0581-0.05469 0.04102-3.07617 3.06592l-3.0249 3.00781-1.28857-1.28857q-1.28857-1.28516-1.38086-1.32618-0.08887-0.04443-0.22217-0.04443-0.1333 0-0.23242 0.0376-0.0957 0.03418-0.18799 0.11279-0.08887 0.0752-0.1333 0.1709-0.02734 0.07178-0.03418 0.11279-0.00684 0.04102-0.00684 0.14014l0 0.04102q-0.01367 0.11279 0.04102 0.19824 0.07178 0.10938 0.36572 0.40332 0.19482 0.21191 0.96729 0.98096l1.49707 1.48339q0.28027 0.2666 0.38964 0.33838 0.07178 0.05469 0.18457 0.04102l0.09571 0.01367q0.07178 0 0.14013-0.02734 0.08545-0.07178 0.32129-0.28711 0.23926-0.21875 0.79981-0.76221l2.2832-2.2832q2.08496-2.09863 2.7002-2.71387 0.61524-0.61865 0.64599-0.68701 0.04102-0.08545 0.04102-0.23926 0-0.09912-0.00684-0.14014-0.00684-0.04102-0.03418-0.11279-0.04443-0.08203-0.13672-0.16406-0.08887-0.08545-0.18115-0.11963-0.08887-0.0376-0.20849-0.0376-0.11963 0-0.18799 0.02734z"
                fill="#16A34A"
               />
            </svg>
            <div
              data-pencil-name="Text"
              className="text-[13px]/[normal] box-border text-[#737373] font-ds-ui font-normal text-left [white-space:nowrap]"
            >
              Free plan, no card
            </div>
          </div>
          <div
            data-pencil-name="5-minute install"
            className="box-border w-fit shrink-0 h-fit flex flex-row gap-[6px] justify-start items-center"
          >
            <svg
              data-pencil-name="Icon"
              data-icon-name="check"
              data-icon-set="lucide"
              viewBox="0 0 13.99993896484375 14"
              preserveAspectRatio="xMidYMid meet"
              xmlns="http://www.w3.org/2000/svg"
              className="box-border w-[14px] shrink-0 h-[14px]"
            >
              <path
                d="M11.48096 2.95313q-0.07178 0.01367-0.12989 0.0581-0.05469 0.04102-3.07617 3.06592l-3.0249 3.00781-1.28857-1.28857q-1.28857-1.28516-1.38086-1.32618-0.08887-0.04443-0.22217-0.04443-0.1333 0-0.23242 0.0376-0.0957 0.03418-0.18799 0.11279-0.08887 0.0752-0.1333 0.1709-0.02734 0.07178-0.03418 0.11279-0.00684 0.04102-0.00684 0.14014l0 0.04102q-0.01367 0.11279 0.04102 0.19824 0.07178 0.10938 0.36572 0.40332 0.19482 0.21191 0.96729 0.98096l1.49707 1.48339q0.28027 0.2666 0.38964 0.33838 0.07178 0.05469 0.18457 0.04102l0.09571 0.01367q0.07178 0 0.14013-0.02734 0.08545-0.07178 0.32129-0.28711 0.23926-0.21875 0.79981-0.76221l2.2832-2.2832q2.08496-2.09863 2.7002-2.71387 0.61524-0.61865 0.64599-0.68701 0.04102-0.08545 0.04102-0.23926 0-0.09912-0.00684-0.14014-0.00684-0.04102-0.03418-0.11279-0.04443-0.08203-0.13672-0.16406-0.08887-0.08545-0.18115-0.11963-0.08887-0.0376-0.20849-0.0376-0.11963 0-0.18799 0.02734z"
                fill="#16A34A"
               />
            </svg>
            <div
              data-pencil-name="Text"
              className="text-[13px]/[normal] box-border text-[#737373] font-ds-ui font-normal text-left [white-space:nowrap]"
            >
              5-minute install
            </div>
          </div>
          <div
            data-pencil-name="Web, Android, iOS"
            className="box-border w-fit shrink-0 h-fit flex flex-row gap-[6px] justify-start items-center"
          >
            <svg
              data-pencil-name="Icon"
              data-icon-name="check"
              data-icon-set="lucide"
              viewBox="0 0 13.99993896484375 14"
              preserveAspectRatio="xMidYMid meet"
              xmlns="http://www.w3.org/2000/svg"
              className="box-border w-[14px] shrink-0 h-[14px]"
            >
              <path
                d="M11.48096 2.95313q-0.07178 0.01367-0.12989 0.0581-0.05469 0.04102-3.07617 3.06592l-3.0249 3.00781-1.28857-1.28857q-1.28857-1.28516-1.38086-1.32618-0.08887-0.04443-0.22217-0.04443-0.1333 0-0.23242 0.0376-0.0957 0.03418-0.18799 0.11279-0.08887 0.0752-0.1333 0.1709-0.02734 0.07178-0.03418 0.11279-0.00684 0.04102-0.00684 0.14014l0 0.04102q-0.01367 0.11279 0.04102 0.19824 0.07178 0.10938 0.36572 0.40332 0.19482 0.21191 0.96729 0.98096l1.49707 1.48339q0.28027 0.2666 0.38964 0.33838 0.07178 0.05469 0.18457 0.04102l0.09571 0.01367q0.07178 0 0.14013-0.02734 0.08545-0.07178 0.32129-0.28711 0.23926-0.21875 0.79981-0.76221l2.2832-2.2832q2.08496-2.09863 2.7002-2.71387 0.61524-0.61865 0.64599-0.68701 0.04102-0.08545 0.04102-0.23926 0-0.09912-0.00684-0.14014-0.00684-0.04102-0.03418-0.11279-0.04443-0.08203-0.13672-0.16406-0.08887-0.08545-0.18115-0.11963-0.08887-0.0376-0.20849-0.0376-0.11963 0-0.18799 0.02734z"
                fill="#16A34A"
               />
            </svg>
            <div
              data-pencil-name="Text"
              className="text-[13px]/[normal] box-border text-[#737373] font-ds-ui font-normal text-left [white-space:nowrap]"
            >
              Web, Android, iOS
            </div>
          </div>
        </div>
        <div
          data-pencil-name="Product Visual"
          className="@container box-border relative w-full max-w-[1280px] aspect-[780/1128] sm:aspect-[1280/600] shrink-0 overflow-hidden"
        >
          {/* Fixed-size canvas scaled to its container (tan(atan2()) turns the length ratio into a number); panels stack on phones. */}
          <div className="absolute left-0 top-0 origin-top-left [--fit-width:100cqw] w-[780px] h-[1128px] [scale:tan(atan2(var(--fit-width),780px))] sm:w-[1280px] sm:h-[600px] sm:[scale:min(1,tan(atan2(var(--fit-width),1280px)))]">
            <HeroInteractiveDemo />
          </div>
        </div>
      </section>
      <section
        id="platforms" data-pencil-name="Platforms"
        aria-labelledby="platforms-heading"
        className="box-border w-full h-auto min-h-[104px] shrink-0 flex flex-col md:flex-row flex-wrap gap-6 md:gap-[48px] px-5 py-8 sm:px-10 lg:px-[max(80px,calc((100%-1280px)/2))] lg:py-10 justify-center items-center bg-[#FFFFFF] [border-width:1px_0px_1px_0px] [border-style:solid] [border-color:#17171714] [margin:-0.5px_0px_-0.5px_0px]"
      >
        <h2 id="platforms-heading" className="sr-only">
          Platforms
        </h2>
        <div
          data-pencil-name="Collect from"
          className="box-border w-full sm:w-fit shrink-0 h-fit flex flex-row flex-wrap gap-2 sm:gap-[12px] justify-center sm:justify-start items-center"
        >
          <div
            data-pencil-name="Label"
            className="text-[13px]/[normal] box-border text-[#A3A3A3] font-ds-ui font-normal text-left [white-space:nowrap]"
          >
            Collect from
          </div>
          <div
            data-pencil-name="Web"
            className="box-border w-fit shrink-0 h-fit flex flex-row gap-[6px] p-[4px_8px] justify-start items-center bg-[#FFFFFF] [outline:1px_solid_#1717171F] [outline-offset:-0.5px] rounded-[6px]"
          >
            <svg
              data-pencil-name="Icon"
              data-icon-name="globe"
              data-icon-set="lucide"
              viewBox="0 0 13.99993896484375 14"
              preserveAspectRatio="xMidYMid meet"
              xmlns="http://www.w3.org/2000/svg"
              className="box-border w-[14px] shrink-0 h-[14px]"
            >
              <path
                d="M6.76074 0.58789q-1.8457 0.09912-3.3291 1.09375-1.0083 0.66992-1.70215 1.65772-0.69385 0.98779-0.97412 2.16357-0.16748 0.71436-0.16748 1.49707 0 0.61523 0.0957 1.16895 0.09912 0.55371 0.32471 1.12793 0.4751 1.24414 1.43897 2.21826 0.96729 0.97412 2.21484 1.46289 0.58789 0.22559 1.1416 0.33154 0.55371 0.10254 1.19629 0.10254 0.75537 0 1.43213-0.15381 0.68018-0.15381 1.35351-0.4751 1.26123-0.61865 2.16358-1.70215 0.90234-1.0835 1.25097-2.43359 0.35205-1.35352 0.11963-2.72412-0.229-1.37402-1.01513-2.52246-0.81006-1.18945-2.05078-1.92432-1.2373-0.73486-2.66602-0.86133-0.48877-0.04102-0.82715-0.02734z m-1.14844 1.3877q-1.09033 1.62354-1.39794 3.52734-0.04102 0.16748-0.07178 0.44092-0.02734 0.27344-0.02735 0.34179l0 0.02735q0 0.07178-0.03418 0.08545-0.03418 0.01367-0.21875 0.02734l-2.08496 0 0.01368-0.09912q0.08545-0.64258 0.34179-1.28516 0.25977-0.646 0.65283-1.16211 1.0083-1.36035 2.64551-1.89013l0.19824-0.05811q0.01367 0-0.01709 0.04444z m3.25049 0.12304q1.03564 0.37939 1.84571 1.19287 0.81348 0.81006 1.20654 1.84571 0.22217 0.60156 0.29394 1.18945l0.01368 0.09912-2.08838 0q-0.18115-0.01367-0.21533-0.02734-0.03418-0.01367-0.03418-0.08545l0-0.02735q0-0.06836-0.03077-0.34179-0.02734-0.27344-0.06836-0.45459-0.30762-1.89014-1.38427-3.51367l-0.04444-0.04444 0.15381 0.04444q0.14014 0.04102 0.35205 0.12304z m-1.72265 0.14014q0.64258 0.82715 1.04931 1.85596 0.40674 1.02881 0.50586 2.02343l0.02735 0.30762-3.45899 0 0.04102-0.29394q0.08545-0.90918 0.42041-1.83204 0.33838-0.92627 0.88183-1.70898 0.11279-0.16748 0.2461-0.34863 0.1333-0.18457 0.14697-0.17774 0.01367 0.00684 0.14014 0.17432z m-3.03858 5.36279q0.01367 0.02734 0.01367 0.10596 0 0.0752 0.02735 0.34863 0.03076 0.27344 0.07178 0.44092 0.30762 1.90381 1.38427 3.52734l0.04444 0.04444-0.15381-0.04444q-1.66797-0.50244-2.70362-1.90381-0.39307-0.51611-0.65283-1.15869-0.25635-0.646-0.34179-1.28857l-0.01368-0.09912 2.1294 0.01367q0.18115 0 0.19482 0.01367z m4.6211 0.02735q-0.01367 0.05811-0.02735 0.23925-0.07178 0.75537-0.33154 1.55518-0.25635 0.79639-0.64941 1.4834-0.15381 0.2666-0.42041 0.64599-0.2666 0.37598-0.29395 0.37598-0.02734 0-0.29395-0.37598-0.2666-0.37939-0.42041-0.64599-0.39307-0.68701-0.65283-1.4834-0.25635-0.7998-0.32812-1.55518l-0.04102-0.29394 3.45899 0 0 0.05469z m3.48632 0.04443q-0.16748 1.32959-0.98779 2.44385-0.82031 1.11084-2.05078 1.67138-0.23926 0.09912-0.52637 0.19825-0.28711 0.0957-0.27343 0.06836l0.07177-0.09913q0.42041-0.64258 0.76221-1.45605 0.3418-0.81348 0.5127-1.62354 0.06836-0.28027 0.11621-0.64941 0.05127-0.37256 0.05127-0.51269l0-0.02735q0-0.07178 0.03418-0.08545 0.03418-0.01367 0.21533-0.02734l2.08838 0-0.01368 0.09912z"
                fill="#737373"
               />
            </svg>
            <div
              data-pencil-name="Label"
              className="text-[13px]/[normal] box-border text-[#171717] font-ds-sans font-medium tracking-[-0.2px] text-left [white-space:nowrap]"
            >
              Web
            </div>
          </div>
          <div
            data-pencil-name="Android"
            className="box-border w-fit shrink-0 h-fit flex flex-row gap-[6px] p-[4px_8px] justify-start items-center bg-[#FFFFFF] [outline:1px_solid_#1717171F] [outline-offset:-0.5px] rounded-[6px]"
          >
            <svg
              data-pencil-name="Icon"
              data-icon-name="smartphone"
              data-icon-set="lucide"
              viewBox="0 0 13.99993896484375 14"
              preserveAspectRatio="xMidYMid meet"
              xmlns="http://www.w3.org/2000/svg"
              className="box-border w-[14px] shrink-0 h-[14px]"
            >
              <path
                d="M3.90674 0.60156q-0.29395 0.02734-0.58789 0.16748-0.29395 0.14014-0.50586 0.36573-0.30762 0.33496-0.43408 0.81005l-0.04102 0.1709 0 9.79932 0.04102 0.16748q0.07178 0.25293 0.18115 0.44092 0.11279 0.18799 0.29394 0.37256 0.18457 0.18115 0.37256 0.29394 0.18799 0.10938 0.44092 0.18115l0.16748 0.04102 6.33008 0 0.16748-0.04102q0.25293-0.07178 0.44092-0.18115 0.18799-0.11279 0.36914-0.29394 0.18457-0.18457 0.29394-0.37256 0.11279-0.18799 0.18457-0.44092l0.04102-0.16748 0-9.83008-0.04102-0.16748q-0.12646-0.46143-0.43408-0.78271-0.44775-0.4751-1.13476-0.54688-0.16748-0.01367-3.06592-0.01367-2.89844 0-3.07959 0.02734z m6.24463 1.20313q0.19482 0.09912 0.29394 0.29394l0.04102 0.09912 0 9.6045-0.02735 0.08544q-0.12646 0.26318-0.37939 0.33497-0.08203 0.02734-3.07959 0.02734-2.99756 0-3.07959-0.02734-0.25293-0.07178-0.37939-0.33497l-0.02735-0.08544 0-9.6045 0.04102-0.09912q0.11279-0.24951 0.37939-0.32129 0.08545-0.02734 3.10694-0.02734l3.01123 0.01367 0.09912 0.04102z m-3.30518 8.13476q-0.25293 0.08545-0.37939 0.30762-0.04102 0.08545-0.04102 0.23926 0 0.15381 0.03418 0.23926 0.0376 0.08203 0.1333 0.18115 0.15381 0.15381 0.3999 0.16748 0.24609 0.01367 0.42041-0.16065 0.17432-0.17432 0.17432-0.41357 0-0.23926-0.16748-0.3999-0.16748-0.16064-0.39307-0.17432-0.14014 0-0.18115 0.01367z"
                fill="#737373"
               />
            </svg>
            <div
              data-pencil-name="Label"
              className="text-[13px]/[normal] box-border text-[#171717] font-ds-sans font-medium tracking-[-0.2px] text-left [white-space:nowrap]"
            >
              Android
            </div>
          </div>
          <div
            data-pencil-name="iOS"
            className="box-border w-fit shrink-0 h-fit flex flex-row gap-[6px] p-[4px_8px] justify-start items-center bg-[#FFFFFF] [outline:1px_solid_#1717171F] [outline-offset:-0.5px] rounded-[6px]"
          >
            <svg
              data-pencil-name="Icon"
              data-icon-name="tablet-smartphone"
              data-icon-set="lucide"
              viewBox="0 0 13.99993896484375 14"
              preserveAspectRatio="xMidYMid meet"
              xmlns="http://www.w3.org/2000/svg"
              className="box-border w-[14px] shrink-0 h-[14px]"
            >
              <path
                d="M3.90674 0.60156q-0.51953 0.04102-0.93311 0.38623-0.41016 0.3418-0.56396 0.86133-0.04443 0.15381-0.06494 0.31445-0.02051 0.16064-0.00684 0.25977 0.05469 0.24951 0.24268 0.38965 0.19141 0.14014 0.43066 0.08545 0.18115-0.02734 0.30762-0.15381 0.15381-0.15381 0.18115-0.42041 0.04102-0.37939 0.34863-0.51953l0.09912-0.04102 7.28028 0 0.09912 0.04102q0.28027 0.14014 0.33496 0.46484 0.01367 0.10938 0.01367 4.73047 0 4.62109-0.01367 4.74756-0.05469 0.30762-0.33496 0.44775l-0.09912 0.04102-1.58252 0.02734q-0.12646 0-0.18115 0.02735-0.16748 0.08545-0.26661 0.21191-0.11279 0.18115-0.09228 0.38623 0.02393 0.20166 0.17773 0.35547 0.08203 0.0957 0.16407 0.12646 0.08545 0.02734 0.29736 0.04102 0.16748 0.01367 0.65625 0.01367 0.71435 0 0.95019-0.03418 0.23926-0.03418 0.50586-0.16064 0.32471-0.15381 0.56055-0.44092 0.23926-0.28711 0.35205-0.65283l0.05469-0.15381 0-9.9668-0.05469-0.15381q-0.11279-0.36572-0.35205-0.64599-0.23584-0.28027-0.56055-0.44776-0.29395-0.14014-0.6289-0.16748-0.18115-0.02734-3.66065-0.02734-3.47949 0-3.66064 0.02734z m-1.16211 3.5q-0.30762 0.02734-0.60156 0.16748-0.32471 0.16748-0.56397 0.44776-0.23584 0.28027-0.34863 0.64599l-0.05469 0.15381 0 6.4668 0.05469 0.15381q0.11279 0.36572 0.34863 0.65283 0.23926 0.28711 0.56397 0.44092 0.28027 0.14014 0.60156 0.16748 0.16748 0.02734 2.04394 0.01367l1.87647 0 0.16748-0.04102q0.25293-0.07178 0.44092-0.18115 0.18799-0.11279 0.36914-0.29394 0.18457-0.18457 0.29394-0.37256 0.11279-0.18799 0.18457-0.44092l0.04102-0.16748 0-6.33008-0.04102-0.16748q-0.12646-0.46143-0.43408-0.78271-0.44775-0.4751-1.13476-0.54688-0.18115-0.01367-1.91065-0.00684-1.72949 0.00684-1.89697 0.02051z m3.90674 1.20313q0.19482 0.09912 0.29394 0.29394l0.04102 0.09912 0 6.1045-0.02735 0.08545q-0.12646 0.27686-0.39306 0.34863-0.08545 0.01367-1.93115 0.01367l-1.8628-0.01367-0.09912-0.04102q-0.28027-0.12646-0.32129-0.43408-0.02734-0.11279-0.02734-3.01123 0-2.89844 0.02734-3.01123 0.02734-0.16748 0.14698-0.30078 0.11963-0.1333 0.27343-0.17432 0.06836-0.01367 1.93115-0.01367l1.84913 0.01367 0.09912 0.04102z m-2.17041 4.64844q-0.18457 0.0581-0.29053 0.21191-0.10254 0.15381-0.10254 0.33496 0 0.23926 0.17432 0.41357 0.17432 0.17432 0.42041 0.16065 0.24609-0.01367 0.3999-0.16748 0.09912-0.09912 0.12646-0.18115 0.02734-0.08545 0.02735-0.23926 0-0.15381-0.04102-0.23926-0.08545-0.18115-0.2666-0.2666-0.08545-0.04102-0.23242-0.05469-0.14697-0.01367-0.21533 0.02735z"
                fill="#737373"
               />
            </svg>
            <div
              data-pencil-name="Label"
              className="text-[13px]/[normal] box-border text-[#171717] font-ds-sans font-medium tracking-[-0.2px] text-left [white-space:nowrap]"
            >
              iOS
            </div>
          </div>
          <div
            data-pencil-name="Flutter"
            className="box-border w-fit shrink-0 h-fit flex flex-row gap-[6px] p-[4px_8px] justify-start items-center bg-[#FFFFFF] [outline:1px_solid_#1717171F] [outline-offset:-0.5px] rounded-[6px]"
          >
            <svg
              data-pencil-name="Icon"
              data-icon-name="layers"
              data-icon-set="lucide"
              viewBox="0 0 13.99993896484375 14"
              preserveAspectRatio="xMidYMid meet"
              xmlns="http://www.w3.org/2000/svg"
              className="box-border w-[14px] shrink-0 h-[14px]"
            >
              <path
                d="M6.84619 0.60156q-0.2666 0.01367-0.50586 0.1128-0.13672 0.05469-2.57373 1.16894-2.43701 1.11426-2.55664 1.16895-0.11963 0.05469-0.25976 0.19482-0.13672 0.14014-0.2085 0.25293-0.23926 0.43408-0.09912 0.91943 0.14014 0.48193 0.57422 0.69043 0.15381 0.08545 2.625 1.20655 2.47119 1.11768 2.57031 1.15869 0.2666 0.09912 0.56738 0.10595 0.30078 0.00684 0.58106-0.09228 0.08203-0.02734 2.52588-1.13135 2.44385-1.10742 2.66601-1.22021 0.2666-0.12646 0.40674-0.32129 0.2666-0.33496 0.2666-0.73487 0-0.3999-0.2666-0.73486-0.14014-0.18115-0.37598-0.29394l-2.5498-1.17579-2.57373-1.1621q-0.22559-0.09912-0.45117-0.1128l-0.16748-0.01367q-0.05469 0-0.19483 0.01367z m0.32129 1.17578q0.05811 0.02734 2.48486 1.12793 2.43018 1.09717 2.55664 1.16895 0.02734 0.01367-0.36572 0.19824-0.38965 0.18115-2.1123 0.96387-2.53613 1.14844-2.63526 1.16894-0.0957 0.02051-0.20166-0.00683-0.10254-0.02734-2.61816-1.16895-2.51221-1.1416-2.49854-1.15527 0.01367-0.01367 2.4917-1.1416 2.47803-1.12793 2.56348-1.15528 0.16748-0.05469 0.33496 0z m-6.18652 4.67579q-0.16748 0.05811-0.2666 0.18457-0.12646 0.16748-0.12647 0.37597 0 0.32129 0.16748 0.59473 0.16748 0.27344 0.44775 0.42724 0.18457 0.08545 2.66944 1.21338 2.48486 1.12451 2.58056 1.15186 0.54688 0.18457 1.09375 0.01367 0.06836-0.02734 2.51905-1.13135 2.45068-1.10742 2.68652-1.23388 0.31104-0.14014 0.48535-0.42041 0.17432-0.28027 0.17432-0.61524 0-0.14014-0.04102-0.25293-0.09912-0.19482-0.29394-0.29394-0.08545-0.04102-0.21875-0.04102-0.1333 0-0.229 0.02735-0.14014 0.05811-0.2461 0.1914-0.10596 0.12988-0.1333 0.27002l0 0.09912-2.50537 1.13477q-2.4917 1.12109-2.56348 1.14844-0.18115 0.06836-0.37597 0-0.08545-0.02734-2.56348-1.16211l-2.47803-1.1211-0.02734-0.11279q-0.04102-0.22217-0.20508-0.34863-0.16064-0.12646-0.36914-0.12647-0.11279 0-0.18115 0.02735z m0.0957 2.89843q-0.12305 0.01367-0.24268 0.09912-0.11963 0.08203-0.1914 0.19483-0.08203 0.18115-0.04102 0.42041 0.02734 0.2085 0.10254 0.36572 0.07861 0.15381 0.23242 0.30762 0.15381 0.15381 0.31104 0.22217 0.37598 0.19824 2.77539 1.2749 2.40283 1.07666 2.48828 1.104 0.55713 0.1709 1.11768-0.04101 0.15381-0.05469 2.65918-1.20313 2.50879-1.14844 2.57714-1.18945 0.21191-0.12647 0.35889-0.34864 0.14697-0.22558 0.18115-0.47851 0.03418-0.25293-0.0581-0.42725-0.08887-0.17432-0.27002-0.25976-0.09912-0.04102-0.22559-0.04785-0.12646-0.00684-0.20849 0.0205-0.15381 0.05811-0.25977 0.19141-0.10596 0.12988-0.1333 0.28369l-0.01367 0.08545-2.4917 1.13477q-2.4917 1.13476-2.57715 1.16211-0.16748 0.05469-0.3623-0.01368-0.09912-0.04443-2.57715-1.1621l-2.47803-1.13477 0-0.04102q0-0.05811-0.04443-0.16064-0.04102-0.10596-0.08203-0.14697-0.2085-0.2666-0.54688-0.21192z"
                fill="#737373"
               />
            </svg>
            <div
              data-pencil-name="Label"
              className="text-[13px]/[normal] box-border text-[#171717] font-ds-sans font-medium tracking-[-0.2px] text-left [white-space:nowrap]"
            >
              Flutter
            </div>
          </div>
          <div
            data-pencil-name="React Native"
            className="box-border w-fit shrink-0 h-fit flex flex-row gap-[6px] p-[4px_8px] justify-start items-center bg-[#FFFFFF] [outline:1px_solid_#1717171F] [outline-offset:-0.5px] rounded-[6px]"
          >
            <svg
              data-pencil-name="Icon"
              data-icon-name="atom"
              data-icon-set="lucide"
              viewBox="0 0 13.99993896484375 14"
              preserveAspectRatio="xMidYMid meet"
              xmlns="http://www.w3.org/2000/svg"
              className="box-border w-[14px] shrink-0 h-[14px]"
            >
              <path
                d="M3.15137 1.18945q-0.65967 0.07178-1.14502 0.44434-0.48193 0.36914-0.69043 0.95703-0.23926 0.66992-0.09912 1.55176 0.14014 0.88184 0.64599 1.9209 0.23584 0.50244 0.46143 0.8374l0.05469 0.09912-0.02735 0.04102q-0.04102 0.05811-0.18115 0.32128-0.62891 1.09375-0.86816 2.06788-0.23926 0.9707-0.05469 1.72949 0.14014 0.61523 0.5708 1.04248 0.43408 0.42725 1.05273 0.56738 0.66992 0.14014 1.51075-0.03418 0.84082-0.17774 1.79101-0.65283 0.15381-0.07178 0.43408-0.23242 0.28027-0.16064 0.35205-0.20166 0.02734-0.02734 0.04102-0.02735 0.01367 0 0.05469 0.03418 0.04443 0.03418 0.30761 0.17432 1.09375 0.62891 2.06446 0.86133 0.97412 0.23242 1.73291 0.06152 0.93652-0.2085 1.38428-1.03564 0.2085-0.38965 0.26318-0.91602 0.0581-0.52637-0.06836-1.12793-0.2085-1.06299-0.86817-2.25244-0.14014-0.25293-0.19482-0.33496l-0.05469-0.08545 0.02735-0.05469q0.06836-0.08545 0.229-0.37939 0.16406-0.29395 0.2461-0.48877 0.70068-1.44238 0.70068-2.53613 0-1.28857-0.86817-1.93116-0.44775-0.33496-1.11425-0.41015-0.66309-0.07861-1.46289 0.11621-0.50244 0.12646-1.09034 0.38623-0.58789 0.25635-1.13476 0.58105l-0.15381 0.09571-0.15381-0.09571q-0.65967-0.39307-1.34668-0.6665-0.68359-0.27344-1.27148-0.38623-0.56055-0.0957-1.07666-0.04102z m0.78271 1.17578q0.51953 0.08545 1.09033 0.30762 0.19824 0.08545 0.46143 0.21192 0.2666 0.12646 0.37939 0.18115l0.07178 0.04101-0.12646 0.09912q-0.71436 0.56055-1.40821 1.26124-0.69385 0.69727-1.20996 1.35693l-0.08545 0.11279-0.04101-0.07178q-0.12646-0.22217-0.30762-0.65625-0.18115-0.43408-0.2666-0.71435-0.08203-0.30762-0.11279-0.48193-0.02734-0.17773-0.02735-0.47168 0-0.34863 0.02735-0.46143 0.16748-0.58789 0.77246-0.71436 0.10938-0.01367 0.36914-0.01367 0.25977 0 0.41357 0.01367z m7 0.01368q0.5332 0.15381 0.68701 0.70068 0.02734 0.11279 0.02735 0.46143 0 0.23926-0.00684 0.33154-0.00684 0.08887-0.05127 0.24267-0.08203 0.40674-0.2666 0.89893-0.18115 0.48877-0.38965 0.85107l-0.04101 0.07178-0.08545-0.11279q-0.50244-0.64258-1.17578-1.32276-0.67334-0.68018-1.35694-1.22705l-0.21191-0.16748 0.08545-0.04101q0.09912-0.05469 0.3623-0.18115 0.2666-0.12646 0.46485-0.19825 0.55713-0.23584 1.07666-0.32129 0.15381-0.01367 0.46142-0.01367 0.30762 0 0.42041 0.02735z m-3.75293 1.52783q0.63232 0.46143 1.26807 1.06299 0.63574 0.60156 1.16894 1.23388 0.12646 0.16748 0.36231 0.4751 0.23926 0.30762 0.23926 0.32129 0 0.01367-0.23926 0.32129-0.23584 0.30762-0.36231 0.4751-0.85449 1.02197-1.89013 1.87646-0.15381 0.11279-0.43408 0.33155-0.28027 0.21533-0.29395 0.21533-0.01367 0-0.29395-0.2085-0.28027-0.21191-0.42041-0.33838-1.39795-1.14844-2.36523-2.4917l-0.14014-0.18115 0.12647-0.18115q0.4751-0.646 1.09717-1.29541 0.62549-0.65283 1.26806-1.19629 0.14014-0.09912 0.42725-0.32129 0.28711-0.22559 0.30078-0.22559l0.18115 0.12647z m-0.30761 1.94482q-0.2085 0.01367-0.37598 0.09912-0.23926 0.11279-0.3999 0.31446-0.16064 0.20166-0.23243 0.44091-0.02734 0.11279-0.02734 0.29395 0 0.18115 0.02734 0.29395 0.08545 0.30762 0.30762 0.5332 0.22559 0.22217 0.5332 0.30762 0.11279 0.02734 0.29395 0.02734 0.18115 0 0.29395-0.02734 0.30762-0.08545 0.52978-0.30762 0.22559-0.22559 0.31104-0.5332 0.02734-0.11279 0.02734-0.29395 0-0.18115-0.02734-0.29395-0.07178-0.23926-0.23243-0.44091-0.16064-0.20166-0.3999-0.31446-0.26318-0.14014-0.6289-0.09912z m-3.68116 2.32422q0.50244 0.65967 1.23731 1.39453 0.73486 0.73486 1.39453 1.23731 0.11279 0.08545 0.08545 0.09912l-0.22559 0.12646q-0.78271 0.38965-1.46972 0.54346-0.68701 0.15381-1.14844 0.03076-0.5332-0.14014-0.68701-0.68701-0.02734-0.14014-0.02735-0.4751 0-0.33838 0.04102-0.5332 0.14014-0.71436 0.54687-1.52441 0.15381-0.32471 0.16065-0.32471 0.00684 0 0.09228 0.11279z m7.8545 0.16748q0.38965 0.7998 0.54345 1.54151 0.04443 0.15381 0.05127 0.24609 0.00684 0.08887 0.00684 0.32812 0 0.29395-0.02051 0.41358-0.02051 0.11621-0.10596 0.27002-0.23926 0.50586-1.00146 0.51953-0.76221 0.01367-1.8252-0.46143l-0.35205-0.15381q-0.22217-0.11279-0.25293-0.1333-0.02734-0.02051 0.08545-0.10595 0.65967-0.50244 1.39453-1.23731 0.73486-0.73486 1.23731-1.39453l0.08545-0.11279 0.15381 0.28027z"
                fill="#737373"
               />
            </svg>
            <div
              data-pencil-name="Label"
              className="text-[13px]/[normal] box-border text-[#171717] font-ds-sans font-medium tracking-[-0.2px] text-left [white-space:nowrap]"
            >
              React Native
            </div>
          </div>
          <div
            data-pencil-name="Expo"
            className="box-border w-fit shrink-0 h-fit flex flex-row gap-[6px] p-[4px_8px] justify-start items-center bg-[#FFFFFF] [outline:1px_solid_#1717171F] [outline-offset:-0.5px] rounded-[6px]"
          >
            <svg
              data-pencil-name="Icon"
              data-icon-name="zap"
              data-icon-set="lucide"
              viewBox="0 0 13.99993896484375 14"
              preserveAspectRatio="xMidYMid meet"
              xmlns="http://www.w3.org/2000/svg"
              className="box-border w-[14px] shrink-0 h-[14px]"
            >
              <path
                d="M7.7417 0.60156q-0.16748 0.02734-0.33496 0.1128-0.09912 0.06836-2.81641 2.87109l-2.88135 2.98047q-0.35205 0.36572-0.39306 0.44775l-0.01367 0.01367q-0.09912 0.21191-0.12647 0.44776-0.04102 0.37939 0.14014 0.68701 0.18115 0.30762 0.50244 0.46143l0.04443 0.02734q0.0957 0.04443 0.19483 0.0581 0.12646 0.02734 0.51953 0.02735l3.83496 0.02734-0.57422 1.79102q-0.57422 1.79443-0.57422 1.89013-0.04102 0.25293 0.09912 0.50586 0.14014 0.25293 0.37598 0.37598 0.39307 0.18457 0.77246 0 0.12646-0.06836 0.32129-0.24951l5.59863-5.7832q0.22559-0.22559 0.30762-0.42041 0.08545-0.19482 0.08545-0.4751 0-0.32129-0.16748-0.59473-0.16748-0.27344-0.46143-0.42725l-0.04443-0.01367q-0.0957-0.05811-0.19483-0.07177-0.14014-0.02734-0.51953-0.02735l-3.84863-0.02734 0.57422-1.79102q0.57422-1.79443 0.57422-1.89013 0.04102-0.25293-0.09912-0.50586-0.14014-0.25293-0.39307-0.37598-0.24951-0.12646-0.50244-0.07178z m-0.92285 3.19239q-0.37939 1.20313-0.39307 1.32959-0.02734 0.19482 0.02051 0.3999 0.05127 0.20166 0.16064 0.36914 0.07178 0.09912 0.20508 0.21875 0.1333 0.11963 0.24268 0.17431l0.04443 0.02735q0.10938 0.05811 0.2085 0.07178 0.14014 0.01367 0.51953 0.02734l3.82129 0.01367-2.42334 2.50537q-2.41992 2.4917-2.42676 2.4917-0.00684 0 0.37598-1.20996 0.38623-1.20996 0.3999-1.33643 0.02734-0.19482-0.02393-0.39648-0.04785-0.20508-0.15722-0.35889-0.05811-0.08545-0.16407-0.19482-0.10254-0.11279-0.18798-0.15723-0.16748-0.10938-0.37598-0.16748-0.07178-0.01367-2.19775-0.02734l-2.11573 0 2.42334-2.50537q2.41992-2.4917 2.42676-2.4917 0.00684 0-0.38281 1.2168z"
                fill="#737373"
               />
            </svg>
            <div
              data-pencil-name="Label"
              className="text-[13px]/[normal] box-border text-[#171717] font-ds-sans font-medium tracking-[-0.2px] text-left [white-space:nowrap]"
            >
              Expo
            </div>
          </div>
        </div>
        <div
          data-pencil-name="Divider"
          className="box-border w-[1px] shrink-0 h-[24px] bg-[#1717171F]"
        ></div>
        <div
          data-pencil-name="Fix with"
          className="box-border w-full sm:w-fit shrink-0 h-fit flex flex-row flex-wrap gap-2 sm:gap-[12px] justify-center sm:justify-start items-center"
        >
          <div
            data-pencil-name="Label"
            className="text-[13px]/[normal] box-border text-[#A3A3A3] font-ds-ui font-normal text-left [white-space:nowrap]"
          >
            Fix with
          </div>
          <div
            data-pencil-name="Cursor"
            className="box-border w-fit shrink-0 h-fit flex flex-row gap-[6px] p-[4px_8px] justify-start items-center bg-[#FFFFFF] [outline:1px_solid_#1717171F] [outline-offset:-0.5px] rounded-[6px]"
          >
            <svg
              data-pencil-name="Icon"
              data-icon-name="mouse-pointer-2"
              data-icon-set="lucide"
              viewBox="0 0 13.99993896484375 14"
              preserveAspectRatio="xMidYMid meet"
              xmlns="http://www.w3.org/2000/svg"
              className="box-border w-[14px] shrink-0 h-[14px]"
            >
              <path
                d="M2.40967 1.77734q-0.33838 0.08545-0.52637 0.39991-0.18799 0.31445-0.10596 0.64941 0.02734 0.09912 1.93116 4.79541 1.90381 4.69629 1.96191 4.78174 0.06836 0.14014 0.229 0.25293 0.16406 0.11279 0.31788 0.15381 0.08203 0.01367 0.20849 0.01367 0.12646 0 0.21192-0.02734 0.18115-0.04443 0.33496-0.16748 0.15381-0.12647 0.22216-0.29395 0.07178-0.12647 0.53321-1.94483 0.46143-1.82178 0.50244-1.90722 0.08545-0.16748 0.25293-0.25293 0.08545-0.04102 1.90381-0.50928 1.82178-0.46826 1.94824-0.52637 0.16748-0.06836 0.29053-0.22216 0.12646-0.15381 0.17089-0.33496 0.08203-0.29736-0.04443-0.56739-0.12305-0.27344-0.38965-0.41357-0.12646-0.07178-4.79541-1.96875-4.66895-1.89697-4.75439-1.91065-0.19482-0.05469-0.40332 0z m4.70312 2.98389q3.88965 1.5791 3.88965 1.58936 0 0.00684-1.3501 0.35546-1.3501 0.34863-1.44922 0.39307-0.34863 0.0957-0.6289 0.35547-0.28027 0.25977-0.43408 0.59473-0.05469 0.14014-0.42041 1.54834-0.3623 1.40478-0.37256 1.40478-0.00684 0-1.56885-3.83496-1.55859-3.83496-1.59961-3.9751-0.01367-0.02734 0.01367-0.01367l3.92041 1.58252z"
                fill="#737373"
               />
            </svg>
            <div
              data-pencil-name="Label"
              className="text-[13px]/[normal] box-border text-[#171717] font-ds-sans font-medium tracking-[-0.2px] text-left [white-space:nowrap]"
            >
              Cursor
            </div>
          </div>
          <div
            data-pencil-name="Claude Code"
            className="box-border w-fit shrink-0 h-fit flex flex-row gap-[6px] p-[4px_8px] justify-start items-center bg-[#FFFFFF] [outline:1px_solid_#1717171F] [outline-offset:-0.5px] rounded-[6px]"
          >
            <svg
              data-pencil-name="Icon"
              data-icon-name="square-terminal"
              data-icon-set="lucide"
              viewBox="0 0 13.99993896484375 14"
              preserveAspectRatio="xMidYMid meet"
              xmlns="http://www.w3.org/2000/svg"
              className="box-border w-[14px] shrink-0 h-[14px]"
            >
              <path
                d="M2.60449 1.20313q-0.50586 0.08545-0.87842 0.43749-0.36914 0.34863-0.50927 0.86475-0.02734 0.08545-0.02735 0.71436l-0.01367 3.78027 0.01367 3.78027q0 0.62891 0.02735 0.71436 0.14014 0.48877 0.46826 0.82031 0.33154 0.32813 0.82031 0.46826 0.08545 0.02734 0.71436 0.02735l3.78027 0.01367 3.78027-0.01367q0.62891 0 0.71436-0.02735 0.48877-0.14014 0.81689-0.46826 0.33154-0.33154 0.47168-0.82031 0.02734-0.08545 0.02735-0.71436l0.01367-3.78027-0.01367-3.78027q0-0.62891-0.02735-0.71436-0.12646-0.48877-0.458-0.81689-0.32813-0.33154-0.80323-0.47168l-0.14013-0.04102-4.32715 0q-4.3374 0-4.4502 0.02734z m8.70899 1.17578q0.2085 0.09912 0.30761 0.30761l0.04102 0.09912 0 8.42871-0.04102 0.09913q-0.14014 0.27685-0.43408 0.33496-0.09912 0.02734-4.18701 0.02734-4.08789 0-4.18701-0.02734-0.29395-0.05811-0.43408-0.33496l-0.04102-0.09913 0-8.42871 0.04102-0.09912q0.07178-0.14014 0.18798-0.229 0.11963-0.09229 0.25977-0.11963 0.08545 0 4.22803 0l4.15967 0 0.09912 0.04102z m-7.36573 1.13476q-0.19482 0.05469-0.32812 0.23242-0.1333 0.17432-0.11963 0.36914 0.01367 0.15381 0.08887 0.27344 0.07861 0.11963 0.41357 0.45459l0.40674 0.40674-0.38965 0.40674q-0.2666 0.25293-0.35205 0.35205-0.08203 0.0957-0.11279 0.16406-0.10938 0.23926-0.01367 0.46485 0.09912 0.22217 0.32128 0.32128 0.22559 0.0957 0.46485-0.01367 0.06836-0.03076 0.20166-0.15381 0.1333-0.12646 0.55371-0.54687l0.04102-0.04102q0.39307-0.39307 0.48876-0.50586 0.14014-0.15381 0.17432-0.22216 0.0376-0.07178 0.0376-0.21192l0-0.02734q0-0.14014-0.0376-0.2085-0.03418-0.07178-0.17432-0.22558-0.0957-0.11279-0.48876-0.50586l-0.04102-0.04102q-0.40674-0.42041-0.54688-0.54346-0.14014-0.12646-0.21191-0.1538-0.06836-0.03076-0.18115-0.04444-0.10938-0.01367-0.19483 0z m2.32422 3.5q-0.14014 0.04102-0.2666 0.16748-0.16748 0.15381-0.17432 0.37256-0.00684 0.21533 0.12647 0.39307 0.1333 0.17432 0.36914 0.21533 0.09912 0.01367 1.31592 0l1.23388 0 0.1128-0.04102q0.2085-0.11279 0.29053-0.32129 0.08545-0.21191 0.00683-0.42041-0.0752-0.21191-0.28369-0.3247l-0.09912-0.04102-1.28858-0.01367q-1.2749 0-1.34326 0.01367z"
                fill="#737373"
               />
            </svg>
            <div
              data-pencil-name="Label"
              className="text-[13px]/[normal] box-border text-[#171717] font-ds-sans font-medium tracking-[-0.2px] text-left [white-space:nowrap]"
            >
              Claude Code
            </div>
          </div>
          <div
            data-pencil-name="Any MCP client"
            className="box-border w-fit shrink-0 h-fit flex flex-row gap-[6px] p-[4px_8px] justify-start items-center bg-[#FFFFFF] [outline:1px_solid_#1717171F] [outline-offset:-0.5px] rounded-[6px]"
          >
            <svg
              data-pencil-name="Icon"
              data-icon-name="plug-zap"
              data-icon-set="lucide"
              viewBox="0 0 13.99993896484375 14"
              preserveAspectRatio="xMidYMid meet"
              xmlns="http://www.w3.org/2000/svg"
              className="box-border w-[14px] shrink-0 h-[14px]"
            >
              <path
                d="M10.34619 1.18945q-0.11279 0.04102-0.32471 0.23243-0.2085 0.18799-1.104 1.08349-1.23047 1.23389-1.25781 1.30225-0.12646 0.22559-0.04444 0.46484 0.08545 0.23584 0.32129 0.34863l0.09912 0.04102 2.21143 0.01367-0.70068 0.70068q-0.44775 0.44775-0.58106 0.5879-0.12988 0.14014-0.16064 0.20849-0.10938 0.23926-0.01367 0.46485 0.09912 0.22217 0.32128 0.32128 0.22559 0.0957 0.46485-0.01367 0.06836-0.03076 0.29053-0.23926 0.22559-0.2085 1.04248-1.03564 0.82031-0.82715 1.0288-1.04932 0.21191-0.22559 0.25635-0.28027 0.0957-0.23926 0.01026-0.46143-0.08203-0.22559-0.32129-0.33837-0.05469-0.02734-0.2085-0.02735l-2.08496-0.01367 0.70068-0.70068q0.68359-0.71436 0.73145-0.79639 0.05127-0.08545 0.05127-0.23926 0-0.15381-0.0376-0.23584-0.03418-0.08545-0.12988-0.18457-0.15381-0.15381-0.3794-0.16748-0.14014 0-0.18115 0.01367z m-4.62109 4.66211q-0.0957 0.01367-0.17432 0.05811-0.0752 0.04102-0.62207 0.58789l-0.54687 0.54346-0.26661-0.24952q-0.25293-0.25293-0.35205-0.30761-0.0957-0.05811-0.26318-0.05811l-0.01367 0q-0.14014 0-0.21875 0.0376-0.0752 0.03418-0.25635 0.20166-0.12646 0.10938-0.56055 0.56055l-0.0581 0.05468q-0.7417 0.7417-0.83399 0.86817-0.08887 0.12646-0.18798 0.32129-0.0957 0.19482-0.14014 0.34863-0.0957 0.35205-0.05469 0.71777 0.04102 0.3623 0.19483 0.6836 0.14014 0.2666 0.46484 0.60156l0.24951 0.25293-0.69726 0.71435q-0.70068 0.70068-0.72803 0.76905-0.14014 0.2666-0.01709 0.5332 0.12646 0.2666 0.42041 0.32129 0.19824 0.02734 0.37939-0.07178 0.06836-0.02734 0.76905-0.72803l0.71435-0.69726 0.25293 0.24951q0.33496 0.32471 0.60156 0.46485 0.30762 0.15381 0.67676 0.18798 0.37256 0.03418 0.72461-0.04785 0.15381-0.04443 0.34863-0.14013 0.19482-0.09912 0.32129-0.18799 0.12646-0.09229 0.875-0.84766 0.74854-0.75879 0.79639-0.84082 0.05127-0.08545 0.05127-0.25293 0-0.16748-0.05811-0.26318-0.05469-0.09912-0.29052-0.33838l-0.26661-0.28028 0.56055-0.54687q0.54346-0.56055 0.58789-0.62891 0.0957-0.21191 0.02393-0.44775-0.06836-0.23926-0.27686-0.33496-0.12646-0.07178-0.28711-0.07178-0.16064 0-0.27343 0.07178-0.06836 0.04102-0.61524 0.58789l-0.56055 0.54346-0.90918-0.90918 0.54346-0.56055q0.56055-0.56055 0.58789-0.62891 0.09912-0.18115 0.07178-0.37939-0.05469-0.23584-0.24609-0.36914-0.18799-0.1333-0.44092-0.09229z m-0.88184 3.31885l1.32959 1.32959-0.52978 0.51953q-0.42041 0.43408-0.54004 0.51953-0.11963 0.08203-0.28028 0.11621-0.16064 0.03418-0.32129 0-0.16064-0.03418-0.2871-0.11962-0.07178-0.05469-0.90918-0.89551-0.58789-0.58789-0.72803-0.73487-0.14014-0.14697-0.16748-0.23242-0.09912-0.22217-0.07178-0.46142 0.02734-0.14014 0.06152-0.21534 0.0376-0.07861 0.16407-0.21875 0.0957-0.0957 0.40332-0.42041 0.51953-0.51611 0.5332-0.51611 0.01367 0 1.34326 1.32959z"
                fill="#737373"
               />
            </svg>
            <div
              data-pencil-name="Label"
              className="text-[13px]/[normal] box-border text-[#171717] font-ds-sans font-medium tracking-[-0.2px] text-left [white-space:nowrap]"
            >
              Any MCP client
            </div>
          </div>
        </div>
      </section>
      <section
        id="how" data-pencil-name="How It Works"
        aria-labelledby="how-heading"
        className="box-border w-full h-fit shrink-0 flex flex-col gap-[56px] px-5 py-16 sm:px-10 lg:px-[max(80px,calc((100%-1280px)/2))] lg:py-[112px] justify-start items-start"
      >
        <div
          data-pencil-name="Section Header"
          className="box-border w-full h-fit shrink-0 flex flex-col gap-6 lg:flex-row lg:gap-[80px] justify-between lg:items-end"
        >
          <div
            data-pencil-name="Title Group"
            className="box-border w-fit shrink-0 h-fit flex flex-col gap-[20px] justify-start items-start"
          >
            <div
              data-pencil-name="Eyebrow"
              className="box-border w-fit h-fit shrink-0 [box-shadow:0px_1px_2px_#0000000A] flex flex-row gap-[6px] p-[5px_10px] justify-start items-center bg-[#FFFFFF] [outline:1px_solid_#1717171F] [outline-offset:-0.5px] rounded-[6px]"
            >
              <svg
                data-pencil-name="Icon"
                data-icon-name="refresh-cw"
                data-icon-set="lucide"
                viewBox="0 0 13.99993896484375 14"
                preserveAspectRatio="xMidYMid meet"
                xmlns="http://www.w3.org/2000/svg"
                className="box-border w-[14px] shrink-0 h-[14px]"
              >
                <path
                  d="M6.56592 1.18945q-1.12109 0.08545-2.1294 0.57422-0.9502 0.46143-1.66455 1.22022-0.71436 0.75537-1.13476 1.71924-0.22217 0.54688-0.34864 1.13476-0.12646 0.58789-0.11279 1.10742 0 0.19482 0.03418 0.28028 0.0376 0.08203 0.1333 0.18115 0.09912 0.0957 0.18115 0.1333 0.08545 0.03418 0.22559 0.03418 0.14014 0 0.22217-0.03418 0.08545-0.0376 0.1914-0.1333 0.10596-0.09912 0.14014-0.23926 0.03418-0.14014 0.03418-0.39307 0.01367-0.30762 0.0957-0.71777 0.08545-0.41357 0.22559-0.75195 0.42041-1.09033 1.31592-1.85254 0.89551-0.76563 2.04394-1.01514 0.30762-0.07178 0.72803-0.09228 0.42041-0.02051 0.75537 0.0205 1.76709 0.18115 3.11035 1.4834l0.22217 0.22559-0.7417 0q-0.7417 0-0.85449 0.02734-0.24951 0.02734-0.38281 0.23242-0.1333 0.20166-0.09912 0.43409 0.03418 0.229 0.24609 0.36914l0.01367 0.01367q0.08203 0.05811 0.15381 0.07178 0.11279 0.01367 0.43408 0.02734l2.79932-0.01367 0.09912-0.04102q0.18115-0.08545 0.28027-0.28027l0.04102-0.07178 0-3.26074-0.04102-0.08545q-0.09912-0.16748-0.28027-0.2666-0.05811-0.02734-0.09912-0.04102-0.04102-0.01367-0.15381-0.01367-0.11279 0-0.15381 0.01367-0.04101 0.01367-0.09912 0.04102-0.18115 0.09912-0.28027 0.2666l-0.04102 0.08545 0 1.67822-0.28027-0.26318q-0.3623-0.36572-0.72119-0.62207-0.35547-0.25977-0.78955-0.48535-1.10742-0.58789-2.38233-0.70069-0.15381-0.01367-0.4751-0.01367-0.32129 0-0.46142 0.01367z m5.53027 5.25q-0.11279 0.04102-0.21875 0.12647-0.10254 0.08545-0.14697 0.18115-0.04102 0.05811-0.04102 0.15381l-0.05468 0.54687q-0.04443 0.65967-0.30762 1.28858-0.47851 1.18945-1.47998 1.96191-0.99805 0.76904-2.24561 0.93653-0.7417 0.08203-1.5039-0.05811-0.76221-0.14014-1.43555-0.48877-0.72803-0.39307-1.3877-1.03564l-0.10937-0.12647 0.75537 0q0.50244 0 0.66992-0.01367 0.22559-0.01367 0.30762-0.04102 0.08545-0.03076 0.1709-0.12646 0.22217-0.22559 0.16748-0.51953-0.05469-0.29395-0.34863-0.43408l-0.08545-0.02735-3.20606 0-0.08545 0.04102q-0.19482 0.08545-0.29394 0.28027l-0.04102 0.07178 0 3.26074 0.04102 0.08545q0.04443 0.06836 0.12646 0.15381 0.08545 0.08203 0.16065 0.12646 0.07861 0.04102 0.24609 0.04102 0.16748 0 0.24268-0.04102 0.07861-0.04443 0.16064-0.12646 0.08545-0.08545 0.12988-0.15381l0.04102-0.08545 0-1.67822 0.25293 0.24951q0.24951 0.23926 0.43408 0.39307 1.37061 1.14844 3.20606 1.40136 0.2085 0.02734 0.63574 0.03418 0.42725 0.00684 0.64941-0.00683 1.3877-0.12646 2.57715-0.8545 1.14844-0.72803 1.87646-1.87646 0.72803-1.17578 0.8545-2.57715 0.02734-0.22217 0.01367-0.44775 0-0.19482-0.0376-0.27686-0.03418-0.08545-0.11621-0.18457-0.16748-0.15381-0.39307-0.16748-0.14014 0-0.18115 0.01367z"
                  fill="#737373"
                 />
              </svg>
              <div
                data-pencil-name="Label"
                className="text-[13px]/[normal] box-border text-[#171717] font-ds-sans font-medium tracking-[-0.13px] text-left [white-space:nowrap]"
              >
                How it works
              </div>
            </div>
            <h2
              id="how-heading"
              data-pencil-name="Title"
              className="m-0 box-border w-fit h-fit shrink-0 flex flex-col gap-0 justify-start items-start font-ds-sans font-medium"
            >
              <span
                data-pencil-name="Line 1"
                className="text-[28px]/[1.1] sm:text-[36px] lg:text-[44px] lg:leading-[48px] box-border text-[#171717] tracking-[-0.8px] lg:tracking-[-1.2px] text-left [white-space:normal] lg:[white-space:nowrap]"
              >
                One loop,
              </span>
              <span
                data-pencil-name="Line 2"
                className="text-[28px]/[1.1] sm:text-[36px] lg:text-[44px] lg:leading-[48px] box-border text-[#17171780] tracking-[-0.8px] lg:tracking-[-1.2px] text-left [white-space:normal] lg:[white-space:nowrap]"
              >
                from report to reply
              </span>
            </h2>
          </div>
          <div
            data-pencil-name="Description"
            className="box-border w-full max-w-[420px] shrink-0 lg:shrink lg:min-w-0 h-auto flex flex-row gap-0 pt-0 pb-1.5 pl-0 lg:pl-5 justify-start items-start border-0 lg:border-l lg:border-solid lg:border-[#1717171F]"
          >
            <div
              data-pencil-name="Text"
              className="text-[16px]/[24px] box-border [flex:1_1_0] text-[#737373] font-ds-sans font-normal tracking-[-0.2px] text-left"
            >
              No more SSH into prod, copying rows into a markdown file, and pasting them into your
              agent. The report is the prompt.
            </div>
          </div>
        </div>
        <HowItWorksLoop />
      </section>
      <section
        id="features" data-pencil-name="Features"
        aria-labelledby="features-heading"
        className="box-border w-full h-fit shrink-0 flex flex-col gap-[56px] px-5 py-16 sm:px-10 lg:px-[max(80px,calc((100%-1280px)/2))] lg:py-[112px] justify-start items-start bg-[#FFFFFF] [border-width:1px_0px_0px_0px] [border-style:solid] [border-color:#17171714] [margin:-0.5px_0px_0px_0px]"
      >
        <div
          data-pencil-name="Section Header"
          className="box-border w-full h-fit shrink-0 flex flex-col gap-6 lg:flex-row lg:gap-[80px] justify-between lg:items-end"
        >
          <div
            data-pencil-name="Title Group"
            className="box-border w-fit shrink-0 h-fit flex flex-col gap-[20px] justify-start items-start"
          >
            <div
              data-pencil-name="Eyebrow"
              className="box-border w-fit h-fit shrink-0 [box-shadow:0px_1px_2px_#0000000A] flex flex-row gap-[6px] p-[5px_10px] justify-start items-center bg-[#FFFFFF] [outline:1px_solid_#1717171F] [outline-offset:-0.5px] rounded-[6px]"
            >
              <svg
                data-pencil-name="Icon"
                data-icon-name="key-round"
                data-icon-set="lucide"
                viewBox="0 0 13.99993896484375 14"
                preserveAspectRatio="xMidYMid meet"
                xmlns="http://www.w3.org/2000/svg"
                className="box-border w-[14px] shrink-0 h-[14px]"
              >
                <path
                  d="M8.68164 0.57422q-0.60498 0.05469-1.13476 0.25293-0.32129 0.12646-0.67334 0.32812-0.34863 0.20166-0.62891 0.44092-0.40674 0.34863-0.72803 0.79639-0.32129 0.44775-0.51953 0.93994-0.15381 0.39307-0.22559 0.72803-0.06836 0.33496-0.08203 0.75537-0.01367 0.51953 0.09912 1.02197l0.04102 0.18115-1.89014 1.89014q-1.89014 1.87646-2.00293 2.0166-0.19482 0.2666-0.29394 0.58789-0.04102 0.16748-0.05469 0.39307-0.01367 0.22217 0 0.81006l0 0.61865q0.01367 0.15381 0.02734 0.22217 0.09912 0.29394 0.31446 0.51953 0.21875 0.22217 0.52636 0.30762 0.06836 0.01367 0.25293 0.02734l0.90918 0 0.92286 0q0.18457-0.01367 0.25293-0.02734 0.23926-0.07178 0.44091-0.23243 0.20166-0.16064 0.31446-0.38281 0.07178-0.15723 0.09228-0.27344 0.02051-0.11963 0.02051-0.42724l0.01367-0.39307 0.39307-0.01367q0.30762 0 0.42383-0.02051 0.11963-0.02051 0.27685-0.09228 0.22217-0.11279 0.38281-0.30762 0.16064-0.19482 0.23243-0.43408 0.02734-0.11279 0.02734-0.48877l0.01367-0.39307 0.21192-0.01367q0.3623-0.04102 0.64941-0.18115 0.28711-0.14014 0.55371-0.42041l0.14014-0.14014 0.19482 0.04102q0.50586 0.11279 1.06983 0.09228 0.56738-0.02051 1.07324-0.17432 0.90918-0.28027 1.62353-0.91259 0.75537-0.65625 1.14844-1.56543 0.34863-0.84082 0.3418-1.74317-0.00684-0.90576-0.36914-1.75683-0.28027-0.63232-0.7793-1.16895-0.49561-0.54004-1.1416-0.89209-0.2085-0.10937-0.51612-0.229-0.30762-0.11963-0.56054-0.17432-0.30762-0.07178-0.70752-0.10596-0.3999-0.03418-0.67676-0.00683z m0.79639 1.18945q0.79639 0.09912 1.43896 0.56055 0.646 0.46143 1.01172 1.16211 0.15381 0.33496 0.23584 0.6289 0.05811 0.23926 0.07861 0.39307 0.02051 0.15381 0.02051 0.44775-0.01367 0.25293-0.02051 0.35206-0.00684 0.0957-0.03418 0.24951-0.11279 0.5332-0.36572 0.96728-0.42041 0.75537-1.16894 1.18262-0.74853 0.42725-1.60303 0.42725-0.28027 0-0.48535-0.02735-0.20166-0.03076-0.47852-0.11279-0.32471-0.09912-0.51953-0.01367-0.08545 0.04102-0.39307 0.34179-0.30762 0.30078-0.41357 0.35889-0.10254 0.05469-0.35547 0.06836-0.19482 0.01367-0.30762 0.04102-0.11279 0.02734-0.24609 0.09228-0.1333 0.06152-0.28711 0.21533-0.15381 0.15381-0.2085 0.28028-0.08545 0.16748-0.09912 0.27343-0.01367 0.10596-0.02734 0.44092l0 0.40674-0.40674 0q-0.33496 0.01367-0.44775 0.03418-0.11279 0.02051-0.28028 0.10596-0.12646 0.05469-0.28027 0.20849-0.15381 0.15381-0.2085 0.28028-0.08545 0.16748-0.09912 0.27343-0.01367 0.10596-0.02734 0.44092l0 0.40674-1.75 0 0-0.70068q0.01367-0.52978 0.01367-0.62891 0-0.09912 0.03418-0.16748 0.0376-0.07178 0.38623-0.43408 0.34863-0.36572 1.73633-1.75 1.42871-1.44238 1.75684-1.77735 0.32813-0.33838 0.34179-0.39306 0.04443-0.11279 0.04444-0.18799 0-0.07861-0.03077-0.20508l-0.08203-0.29394q-0.08545-0.3623-0.08545-0.77588 0-0.41357 0.09913-0.79297 0.2085-0.86816 0.85107-1.49707 0.646-0.62891 1.52783-0.82715 0.54688-0.13672 1.13477-0.05469z m-0.08545 1.76367q-0.22217 0.05811-0.38965 0.23243-0.16748 0.17432-0.22559 0.3999-0.08203 0.32129 0.07178 0.6289 0.04102 0.08203 0.16065 0.20166 0.11963 0.11963 0.20166 0.16065 0.19824 0.09912 0.41357 0.09912 0.21533 0 0.41357-0.09912 0.08203-0.04102 0.20166-0.16065 0.11963-0.11963 0.16065-0.20166 0.12646-0.25293 0.09228-0.52636-0.03418-0.27344-0.23242-0.46826-0.26318-0.29395-0.64258-0.29395-0.09912 0-0.22558 0.02734z"
                  fill="#737373"
                 />
              </svg>
              <div
                data-pencil-name="Label"
                className="text-[13px]/[normal] box-border text-[#171717] font-ds-sans font-medium tracking-[-0.13px] text-left [white-space:nowrap]"
              >
                Features
              </div>
            </div>
            <h2
              id="features-heading"
              data-pencil-name="Title"
              className="m-0 box-border w-fit h-fit shrink-0 flex flex-col gap-0 justify-start items-start font-ds-sans font-medium"
            >
              <span
                data-pencil-name="Line 1"
                className="text-[28px]/[1.1] sm:text-[36px] lg:text-[44px] lg:leading-[48px] box-border text-[#171717] tracking-[-0.8px] lg:tracking-[-1.2px] text-left [white-space:normal] lg:[white-space:nowrap]"
              >
                Everything a report needs
              </span>
              <span
                data-pencil-name="Line 2"
                className="text-[28px]/[1.1] sm:text-[36px] lg:text-[44px] lg:leading-[48px] box-border text-[#17171780] tracking-[-0.8px] lg:tracking-[-1.2px] text-left [white-space:normal] lg:[white-space:nowrap]"
              >
                to become a fix
              </span>
            </h2>
          </div>
          <div
            data-pencil-name="Description"
            className="box-border w-full max-w-[420px] shrink-0 lg:shrink lg:min-w-0 h-auto flex flex-row gap-0 pt-0 pb-1.5 pl-0 lg:pl-5 justify-start items-start border-0 lg:border-l lg:border-solid lg:border-[#1717171F]"
          >
            <div
              data-pencil-name="Text"
              className="text-[16px]/[24px] box-border [flex:1_1_0] text-[#737373] font-ds-sans font-normal tracking-[-0.2px] text-left"
            >
              Built for solo builders and small studios who already ship with AI. Cheap to run, five
              minutes to install.
            </div>
          </div>
        </div>
        <FeaturesBentoSlideshow />
      </section>
      <section
        id="mcp" data-pencil-name="MCP Section"
        aria-labelledby="mcp-heading"
        className="box-border w-full h-fit shrink-0 flex flex-col xl:flex-row gap-10 xl:gap-[80px] px-5 py-16 sm:px-10 lg:px-[max(80px,calc((100%-1280px)/2))] lg:py-[112px] justify-start items-start bg-[#0A0A0A]"
      >
        <div
          data-pencil-name="Left"
          className="box-border w-full xl:w-auto [flex:1_1_0] h-fit flex flex-col gap-[28px] justify-start items-start"
        >
          <div
            data-pencil-name="Eyebrow Dark"
            className="box-border w-fit h-fit shrink-0 flex flex-row gap-[6px] p-[5px_10px] justify-start items-center bg-[#262626] [outline:1px_solid_#FFFFFF1A] [outline-offset:-0.5px] rounded-[6px]"
          >
            <svg
              data-pencil-name="Icon"
              data-icon-name="plug-zap"
              data-icon-set="lucide"
              viewBox="0 0 13.99993896484375 14"
              preserveAspectRatio="xMidYMid meet"
              xmlns="http://www.w3.org/2000/svg"
              className="box-border w-[14px] shrink-0 h-[14px]"
            >
              <path
                d="M10.34619 1.18945q-0.11279 0.04102-0.32471 0.23243-0.2085 0.18799-1.104 1.08349-1.23047 1.23389-1.25781 1.30225-0.12646 0.22559-0.04444 0.46484 0.08545 0.23584 0.32129 0.34863l0.09912 0.04102 2.21143 0.01367-0.70068 0.70068q-0.44775 0.44775-0.58106 0.5879-0.12988 0.14014-0.16064 0.20849-0.10938 0.23926-0.01367 0.46485 0.09912 0.22217 0.32128 0.32128 0.22559 0.0957 0.46485-0.01367 0.06836-0.03076 0.29053-0.23926 0.22559-0.2085 1.04248-1.03564 0.82031-0.82715 1.0288-1.04932 0.21191-0.22559 0.25635-0.28027 0.0957-0.23926 0.01026-0.46143-0.08203-0.22559-0.32129-0.33837-0.05469-0.02734-0.2085-0.02735l-2.08496-0.01367 0.70068-0.70068q0.68359-0.71436 0.73145-0.79639 0.05127-0.08545 0.05127-0.23926 0-0.15381-0.0376-0.23584-0.03418-0.08545-0.12988-0.18457-0.15381-0.15381-0.3794-0.16748-0.14014 0-0.18115 0.01367z m-4.62109 4.66211q-0.0957 0.01367-0.17432 0.05811-0.0752 0.04102-0.62207 0.58789l-0.54687 0.54346-0.26661-0.24952q-0.25293-0.25293-0.35205-0.30761-0.0957-0.05811-0.26318-0.05811l-0.01367 0q-0.14014 0-0.21875 0.0376-0.0752 0.03418-0.25635 0.20166-0.12646 0.10938-0.56055 0.56055l-0.0581 0.05468q-0.7417 0.7417-0.83399 0.86817-0.08887 0.12646-0.18798 0.32129-0.0957 0.19482-0.14014 0.34863-0.0957 0.35205-0.05469 0.71777 0.04102 0.3623 0.19483 0.6836 0.14014 0.2666 0.46484 0.60156l0.24951 0.25293-0.69726 0.71435q-0.70068 0.70068-0.72803 0.76905-0.14014 0.2666-0.01709 0.5332 0.12646 0.2666 0.42041 0.32129 0.19824 0.02734 0.37939-0.07178 0.06836-0.02734 0.76905-0.72803l0.71435-0.69726 0.25293 0.24951q0.33496 0.32471 0.60156 0.46485 0.30762 0.15381 0.67676 0.18798 0.37256 0.03418 0.72461-0.04785 0.15381-0.04443 0.34863-0.14013 0.19482-0.09912 0.32129-0.18799 0.12646-0.09229 0.875-0.84766 0.74854-0.75879 0.79639-0.84082 0.05127-0.08545 0.05127-0.25293 0-0.16748-0.05811-0.26318-0.05469-0.09912-0.29052-0.33838l-0.26661-0.28028 0.56055-0.54687q0.54346-0.56055 0.58789-0.62891 0.0957-0.21191 0.02393-0.44775-0.06836-0.23926-0.27686-0.33496-0.12646-0.07178-0.28711-0.07178-0.16064 0-0.27343 0.07178-0.06836 0.04102-0.61524 0.58789l-0.56055 0.54346-0.90918-0.90918 0.54346-0.56055q0.56055-0.56055 0.58789-0.62891 0.09912-0.18115 0.07178-0.37939-0.05469-0.23584-0.24609-0.36914-0.18799-0.1333-0.44092-0.09229z m-0.88184 3.31885l1.32959 1.32959-0.52978 0.51953q-0.42041 0.43408-0.54004 0.51953-0.11963 0.08203-0.28028 0.11621-0.16064 0.03418-0.32129 0-0.16064-0.03418-0.2871-0.11962-0.07178-0.05469-0.90918-0.89551-0.58789-0.58789-0.72803-0.73487-0.14014-0.14697-0.16748-0.23242-0.09912-0.22217-0.07178-0.46142 0.02734-0.14014 0.06152-0.21534 0.0376-0.07861 0.16407-0.21875 0.0957-0.0957 0.40332-0.42041 0.51953-0.51611 0.5332-0.51611 0.01367 0 1.34326 1.32959z"
                fill="#FFFFFFB3"
               />
            </svg>
            <div
              data-pencil-name="Label"
              className="text-[13px]/[normal] box-border text-[#FFFFFF] font-ds-sans font-medium text-left [white-space:nowrap]"
            >
              MCP server
            </div>
          </div>
          <h2
            id="mcp-heading"
            data-pencil-name="Title"
            className="m-0 box-border w-fit h-fit shrink-0 flex flex-col gap-0 justify-start items-start font-ds-sans font-medium"
          >
            <span
              data-pencil-name="L1"
              className="text-[28px]/[1.1] sm:text-[36px] lg:text-[44px] lg:leading-[48px] box-border text-[#FFFFFF] tracking-[-0.8px] lg:tracking-[-1.2px] text-left [white-space:normal] lg:[white-space:nowrap]"
            >
              Your agent reads the report
            </span>
            <span
              data-pencil-name="L2"
              className="text-[28px]/[1.1] sm:text-[36px] lg:text-[44px] lg:leading-[48px] box-border text-[#FFFFFF80] tracking-[-0.8px] lg:tracking-[-1.2px] text-left [white-space:normal] lg:[white-space:nowrap]"
            >
              and closes the ticket.
            </span>
          </h2>
          <div
            data-pencil-name="Desc"
            className="text-[16px]/[24px] box-border w-full max-w-[480px] text-[#FFFFFFB3] font-ds-sans font-normal tracking-[-0.2px] text-left"
          >
            A remote MCP endpoint with a token per project. Add it to Cursor or Claude Code in one
            step. Tokens are hashed, shown once, and revocable any time.
          </div>
          <McpSnippetBox />
        </div>
        <McpToolsShowcase />
      </section>
      <section
        id="before-after" data-pencil-name="Before After"
        aria-labelledby="before-after-heading"
        className="box-border w-full h-fit shrink-0 flex flex-col gap-[48px] px-5 py-16 sm:px-10 lg:px-[max(80px,calc((100%-1280px)/2))] lg:py-[112px] justify-start items-start"
      >
        <div
          data-pencil-name="Header"
          className="box-border w-full h-fit shrink-0 flex flex-col gap-[20px] justify-start items-center"
        >
          <div
            data-pencil-name="Eyebrow"
            className="box-border w-fit h-fit shrink-0 [box-shadow:0px_1px_2px_#0000000A] flex flex-row gap-[6px] p-[5px_10px] justify-start items-center bg-[#FFFFFF] [outline:1px_solid_#1717171F] [outline-offset:-0.5px] rounded-[6px]"
          >
            <svg
              data-pencil-name="Icon"
              data-icon-name="history"
              data-icon-set="lucide"
              viewBox="0 0 13.99993896484375 14"
              preserveAspectRatio="xMidYMid meet"
              xmlns="http://www.w3.org/2000/svg"
              className="box-border w-[14px] shrink-0 h-[14px]"
            >
              <path
                d="M1.59619 1.18945q-0.25293 0.08545-0.37939 0.30762l-0.04102 0.08545 0 3.26074 0.04102 0.07178q0.09912 0.19482 0.29394 0.28027l0.08545 0.04102 2.81299 0.01367q0.32129-0.01367 0.43408-0.02734 0.07178-0.01367 0.15381-0.07178l0.01367-0.01367q0.1709-0.12646 0.21875-0.31446 0.04785-0.18799-0.03076-0.37597-0.0752-0.19141-0.25635-0.28711-0.08545-0.05811-0.2666-0.07178-0.18115-0.01367-0.76904-0.01367l-0.7417 0 0.23584-0.22559q0.7417-0.72803 1.58252-1.09033 0.96729-0.42041 2.03027-0.42041 0.93994 0 1.76367 0.34863 1.17578 0.49219 1.93799 1.49366 0.76563 1.00146 0.91944 2.2456 0.02734 0.22559 0.02734 0.56738 0 0.3418-0.02734 0.56739-0.15381 1.2749-0.93995 2.29004-0.78271 1.01172-1.97216 1.49023-0.81348 0.32129-1.72266 0.32129-0.28027 0-0.46143-0.01367-0.18115-0.01367-0.46142-0.07178-0.88184-0.18115-1.64746-0.68359-0.76221-0.50586-1.28174-1.2544-0.51611-0.74854-0.71094-1.64404-0.08545-0.44775-0.09228-0.77588-0.00684-0.33154-0.0752-0.47168-0.08545-0.16748-0.2666-0.2666-0.05811-0.02734-0.09912-0.04102-0.04102-0.01367-0.15381-0.01367-0.11279 0-0.15381 0.01367-0.04102 0.01367-0.09912 0.04102-0.18115 0.09912-0.28027 0.2666-0.06836 0.15381-0.03418 0.65283 0.03418 0.49561 0.14697 0.9878 0.29395 1.18945 1.03564 2.15673 0.7417 0.96387 1.80469 1.5586 1.06641 0.59473 2.29688 0.70752 0.18457 0.01367 0.5332 0.01367 0.34863 0 0.5332-0.01367 1.38428-0.12646 2.54639-0.86817 1.14844-0.71436 1.86279-1.86279 0.7417-1.16211 0.86817-2.54639 0.01367-0.18457 0.01367-0.5332 0-0.34863-0.01367-0.5332-0.14014-1.52441-1.01514-2.78223-0.875-1.26123-2.2627-1.93457-0.58789-0.28027-1.14843-0.42041-0.55713-0.14014-1.2168-0.15381-1.09033-0.02734-2.1123 0.30762-0.71436 0.23926-1.30225 0.60498-0.58789 0.3623-1.14844 0.90918l-0.28027 0.26318 0-1.67822-0.04102-0.08545q-0.09912-0.18115-0.28027-0.2666-0.08545-0.04102-0.22559-0.04785-0.14014-0.00684-0.18115 0.00683z m5.26367 2.32422q-0.12646 0.02734-0.23925 0.1333-0.10938 0.10596-0.16749 0.23242l-0.02734 0.09571 0 3.19238 0.04102 0.08545q0.05811 0.0957 0.12646 0.15381 0.08545 0.06836 0.36572 0.22217l0.90918 0.46142q1.20312 0.60498 1.30225 0.63233 0.23926 0.06836 0.45459-0.05469 0.21533-0.12646 0.27344-0.3794 0.04102-0.18115-0.04102-0.37939-0.04443-0.0957-0.11621-0.15039-0.06836-0.05811-0.31787-0.18457l-1.83545-0.93652-0.01367-2.70362-0.04102-0.09912q-0.04443-0.08203-0.12304-0.15723-0.0752-0.07861-0.15381-0.11279-0.0752-0.0376-0.19483-0.05127-0.11621-0.01367-0.20166 0z"
                fill="#737373"
               />
            </svg>
            <div
              data-pencil-name="Label"
              className="text-[13px]/[normal] box-border text-[#171717] font-ds-sans font-medium tracking-[-0.13px] text-left [white-space:nowrap]"
            >
              Built from a real workflow
            </div>
          </div>
          <h2
            id="before-after-heading"
            data-pencil-name="Title"
            className="m-0 box-border w-full max-w-[900px] h-fit shrink-0 flex flex-col gap-0 justify-start items-center font-ds-sans font-medium text-center"
          >
            <span
              data-pencil-name="L1"
              className="text-[28px]/[1.1] sm:text-[36px] lg:text-[44px] lg:leading-[48px] box-border text-[#171717] tracking-[-0.8px] lg:tracking-[-1.2px] text-left [white-space:normal] lg:[white-space:nowrap]"
            >
              How your SaaS handled feedback,
            </span>
            <span
              data-pencil-name="L2"
              className="text-[28px]/[1.1] sm:text-[36px] lg:text-[44px] lg:leading-[48px] box-border text-[#17171780] tracking-[-0.8px] lg:tracking-[-1.2px] text-left [white-space:normal] lg:[white-space:nowrap]"
            >
              before and after Saidloop
            </span>
          </h2>
        </div>
        <BeforeAfterWorkflow />
      </section>
      <section
        id="pricing" data-pencil-name="Pricing"
        aria-labelledby="pricing-heading"
        className="box-border w-full h-fit shrink-0 flex flex-col gap-[48px] px-5 py-16 sm:px-10 lg:px-[max(80px,calc((100%-1280px)/2))] lg:py-[112px] justify-start items-start bg-[#FFFFFF] [border-width:1px_0px_1px_0px] [border-style:solid] [border-color:#17171714] [margin:-0.5px_0px_-0.5px_0px]"
      >
        <div
          data-pencil-name="Header"
          className="box-border w-full h-fit shrink-0 flex flex-col gap-[20px] justify-start items-center"
        >
          <div
            data-pencil-name="Eyebrow"
            className="box-border w-fit h-fit shrink-0 [box-shadow:0px_1px_2px_#0000000A] flex flex-row gap-[6px] p-[5px_10px] justify-start items-center bg-[#FFFFFF] [outline:1px_solid_#1717171F] [outline-offset:-0.5px] rounded-[6px]"
          >
            <svg
              data-pencil-name="Icon"
              data-icon-name="credit-card"
              data-icon-set="lucide"
              viewBox="0 0 13.99993896484375 14"
              preserveAspectRatio="xMidYMid meet"
              xmlns="http://www.w3.org/2000/svg"
              className="box-border w-[14px] shrink-0 h-[14px]"
            >
              <path
                d="M2.15674 2.35156q-0.29395 0.02734-0.58789 0.16748-0.29395 0.14014-0.50586 0.3794-0.30762 0.32129-0.43408 0.79638l-0.04102 0.1709 0 6.29932 0.04102 0.16748q0.07178 0.25293 0.18115 0.44092 0.11279 0.18799 0.29394 0.37256 0.18457 0.18115 0.37256 0.29394 0.18799 0.10938 0.44092 0.18115l0.16748 0.04102 9.83008 0 0.16748-0.04102q0.25293-0.07178 0.44092-0.18115 0.18799-0.11279 0.36914-0.29394 0.18457-0.18457 0.29394-0.37256 0.11279-0.18799 0.18457-0.44092l0.04102-0.16748 0-6.33008-0.04102-0.16748q-0.12646-0.46143-0.43408-0.76904-0.44775-0.48877-1.13476-0.56055-0.16748-0.01367-4.81592-0.01367-4.64844 0-4.82959 0.02734z m9.74463 1.20313q0.19482 0.09912 0.29394 0.29394l0.04102 0.09912 0.01367 1.30225-10.5 0 0.01367-1.30225 0.04102-0.09912q0.11279-0.24951 0.37939-0.32129 0.08545-0.02734 4.85694-0.02734l4.76123 0.01367 0.09912 0.04102z m0.34863 4.67578l-0.01367 1.82178-0.02735 0.08545q-0.12646 0.26318-0.37939 0.33496-0.08203 0.02734-4.82959 0.02734-4.74756 0-4.82959-0.02734-0.25293-0.07178-0.37939-0.33496l-0.02735-0.08545-0.01367-3.62647 10.5 0 0 1.80469z"
                fill="#737373"
               />
            </svg>
            <div
              data-pencil-name="Label"
              className="text-[13px]/[normal] box-border text-[#171717] font-ds-sans font-medium tracking-[-0.13px] text-left [white-space:nowrap]"
            >
              Pricing
            </div>
          </div>
          <h2
            id="pricing-heading"
            data-pencil-name="Title"
            className="m-0 box-border w-full max-w-[900px] h-fit shrink-0 flex flex-col gap-0 justify-start items-center font-ds-sans font-medium text-center"
          >
            <span
              data-pencil-name="L1"
              className="text-[28px]/[1.1] sm:text-[36px] lg:text-[44px] lg:leading-[48px] box-border text-[#171717] tracking-[-0.8px] lg:tracking-[-1.2px] text-left [white-space:normal] lg:[white-space:nowrap]"
            >
              Priced for solo builders,
            </span>
            <span
              data-pencil-name="L2"
              className="text-[28px]/[1.1] sm:text-[36px] lg:text-[44px] lg:leading-[48px] box-border text-[#17171780] tracking-[-0.8px] lg:tracking-[-1.2px] text-left [white-space:normal] lg:[white-space:nowrap]"
            >
              not QA departments
            </span>
          </h2>
          <div
            data-pencil-name="Billing Toggle"
            role="group"
            aria-label="Billing period"
            className="box-border w-fit h-fit shrink-0 flex flex-row gap-[2px] p-[3px] justify-start items-start bg-[#F5F5F5] [outline:1px_solid_#17171714] [outline-offset:-0.5px] rounded-[10px]"
          >
            <button
              type="button"
              data-pencil-name="Monthly"
              aria-pressed={!isYearly}
              onClick={() => setBillingPeriod("monthly")}
              className={`cursor-pointer border-0 box-border w-fit shrink-0 h-[28px] flex flex-row gap-[6px] p-[0px_10px] justify-start items-center rounded-[6px] transition-[background-color,box-shadow,color] duration-150 ease-[cubic-bezier(0.23,1,0.32,1)] ${
                isYearly
                  ? "bg-[#FFFFFF00] [box-shadow:none]"
                  : "bg-[#FFFFFF] [box-shadow:0px_1px_2px_#0000000F]"
              }`}
            >
              <span
                data-pencil-name="Label"
                className={`text-[12px]/[normal] box-border font-ds-ui font-medium text-left [white-space:nowrap] ${
                  isYearly ? "text-[#737373]" : "text-[#171717]"
                }`}
              >
                Monthly
              </span>
            </button>
            <button
              type="button"
              data-pencil-name="Yearly"
              aria-pressed={isYearly}
              onClick={() => setBillingPeriod("yearly")}
              className={`cursor-pointer border-0 box-border w-fit shrink-0 h-[28px] flex flex-row gap-[6px] p-[0px_10px] justify-start items-center rounded-[6px] transition-[background-color,box-shadow,color] duration-150 ease-[cubic-bezier(0.23,1,0.32,1)] ${
                isYearly
                  ? "bg-[#FFFFFF] [box-shadow:0px_1px_2px_#0000000F]"
                  : "bg-[#FFFFFF00] [box-shadow:none]"
              }`}
            >
              <span
                data-pencil-name="Label"
                className={`text-[12px]/[normal] box-border font-ds-ui font-medium text-left [white-space:nowrap] ${
                  isYearly ? "text-[#171717]" : "text-[#737373]"
                }`}
              >
                Yearly · 2 months free
              </span>
            </button>
          </div>
        </div>
        <div
          data-pencil-name="Plans"
          className={`box-border w-full h-fit shrink-0 flex flex-col gap-4 justify-center items-stretch lg:flex-row lg:gap-[16px] ${
            visiblePlans().length === 3 ? "lg:mx-auto lg:max-w-[1040px]" : ""
          }`}
        >
          {visiblePlans().map((plan) => (
            <PricingCard
              key={plan.id}
              plan={plan}
              billingPeriod={billingPeriod}
              promo={promo}
              onCta={openWaitlist}
            />
          ))}
        </div>
        <div
          data-pencil-name="Add-on"
          className="box-border w-full lg:mx-auto lg:max-w-[1040px] h-fit shrink-0 flex flex-col md:flex-row gap-4 md:gap-6 p-5 sm:p-6 justify-between items-start md:items-center bg-[#FAFAFA] [outline:1px_dashed_#17171726] [outline-offset:-0.5px] rounded-[16px]"
        >
          <div className="box-border min-w-0 w-full [flex:1_1_0] flex flex-row gap-3.5 items-start">
            <div
              data-pencil-name="Icon"
              className="box-border w-[40px] shrink-0 h-[40px] flex flex-row gap-0 justify-center items-center bg-[#FFFFFF] [box-shadow:0px_1px_2px_#0000000A] [outline:1px_solid_#17171714] [outline-offset:-0.5px] rounded-[10px]"
            >
              <svg
                data-pencil-name="I"
                data-icon-name="git-pull-request"
                data-icon-set="lucide"
                viewBox="0 0 13.99993896484375 14"
                preserveAspectRatio="xMidYMid meet"
                xmlns="http://www.w3.org/2000/svg"
                className="box-border w-[18px] shrink-0 h-[18px]"
              >
                <path
                  d="M3.1377 1.20313q-0.89893 0.15381-1.44239 0.82714-0.18457 0.22217-0.29052 0.44776-0.10254 0.22559-0.18799 0.51953-0.02734 0.10938-0.03418 0.19482-0.00684 0.08203-0.00684 0.30762 0 0.28027 0.02734 0.43408 0.02734 0.15381 0.1128 0.3794 0.18115 0.48877 0.55713 0.86132 0.37939 0.36914 0.88525 0.53663l0.16748 0.0581 0 6.64795 0.04102 0.08545q0.04443 0.06836 0.12646 0.15381 0.08545 0.08203 0.16065 0.12646 0.07861 0.04102 0.24609 0.04102 0.16748 0 0.24268-0.04102 0.07861-0.04443 0.16064-0.12646 0.08545-0.08545 0.12988-0.15381l0.04102-0.08545 0-6.64795 0.16748-0.0581q0.50586-0.16748 0.88184-0.53663 0.37939-0.37256 0.56054-0.86132 0.08545-0.22559 0.11279-0.3794 0.02734-0.15381 0.02735-0.43408 0-0.28027-0.02735-0.43408-0.02734-0.15381-0.11279-0.3794-0.2085-0.55713-0.6665-0.95019-0.45459-0.39307-1.04248-0.51953-0.14014-0.02734-0.42725-0.03418-0.28711-0.00684-0.41015 0.02051z m0.65625 1.1621q0.28027 0.07178 0.52294 0.31788 0.24609 0.24268 0.31788 0.52294 0.02734 0.12646 0.02734 0.29395 0 0.16748-0.02734 0.28027-0.07178 0.29395-0.3042 0.53321-0.229 0.23584-0.53662 0.32129-0.11279 0.02734-0.29395 0.02734-0.18115 0-0.29395-0.02734-0.30762-0.08545-0.54003-0.32129-0.229-0.23926-0.30079-0.53321-0.02734-0.11279-0.02734-0.28027 0-0.16748 0.02734-0.29395 0.05811-0.22559 0.22559-0.43408 0.16748-0.2085 0.40674-0.32129 0.34863-0.18115 0.79639-0.08545z m3.58544 0.5879q-0.09912 0.04443-0.1914 0.12988-0.08887 0.08203-0.1333 0.17431-0.04102 0.08887-0.04785 0.23584-0.00684 0.14697 0.03418 0.23926 0.04443 0.08887 0.12646 0.17432 0.08545 0.08203 0.16748 0.12646l0.09912 0.04102 2.03028 0.01367 0.09912 0.04102q0.2085 0.09912 0.30761 0.30761l0.04102 0.09912 0.01367 3.69483-0.16748 0.0581q-0.50586 0.16748-0.88525 0.54004-0.37598 0.36914-0.55713 0.85791-0.08545 0.22559-0.1128 0.3794-0.02734 0.15381-0.02734 0.43408 0 0.28027 0.02734 0.43408 0.02734 0.15381 0.1128 0.3794 0.16748 0.4751 0.52978 0.84082 0.36572 0.36231 0.84082 0.52978 0.22559 0.08545 0.3794 0.11279 0.15381 0.02734 0.43408 0.02735 0.28027 0 0.43408-0.02735 0.15381-0.02734 0.3794-0.11279 0.4751-0.16748 0.8374-0.52978 0.36572-0.36572 0.5332-0.84082 0.08545-0.22559 0.11279-0.3794 0.02734-0.15381 0.02735-0.43408 0-0.28027-0.02735-0.43408-0.02734-0.15381-0.11279-0.3794-0.18115-0.48877-0.56054-0.85791-0.37598-0.37256-0.88184-0.54004l-0.16748-0.0581-0.01367-3.65381q0-0.26318-0.02735-0.34863-0.25293-0.81348-0.96728-1.14844-0.15381-0.06836-0.29395-0.11279-0.09912-0.02734-0.25976-0.03418-0.16064-0.00684-0.95703-0.00684l-0.95362 0q-0.16748 0-0.22217 0.02734z m3.41456 6.4121q0.28027 0.07178 0.52295 0.31788 0.24609 0.24268 0.31787 0.52294 0.02734 0.12647 0.02734 0.29395 0 0.16748-0.02734 0.28027-0.07178 0.29395-0.3042 0.53321-0.229 0.23584-0.53662 0.32129-0.11279 0.02734-0.29395 0.02734-0.18115 0-0.29395-0.02734-0.30762-0.08545-0.54003-0.32129-0.229-0.23926-0.30079-0.53321-0.02734-0.11279-0.02734-0.28027 0-0.16748 0.02734-0.29395 0.05811-0.22559 0.22559-0.43408 0.16748-0.2085 0.40674-0.32129 0.34863-0.18115 0.79639-0.08545z"
                  fill="#171717"
                 />
              </svg>
            </div>
            <div
              data-pencil-name="Text"
              className="box-border min-w-0 w-full [flex:1_1_0] h-fit flex flex-col gap-1.5 justify-start items-start"
            >
              <div className="flex flex-wrap items-center gap-2">
                <div
                  data-pencil-name="T"
                  className="text-[15px]/[normal] box-border text-[#171717] font-ds-sans font-semibold tracking-[-0.2px] text-left"
                >
                  {AUTO_PR_VISIBLE ? "AI auto PR credits" : "AI auto PR"}
                </div>
                <span className="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-[999px] bg-[#FFFFFF] [outline:1px_solid_#17171714] text-[11px] font-ds-mono text-[#737373]">
                  <span className="w-[5px] h-[5px] rounded-full bg-[#EA6C0C]" aria-hidden="true" />
                  {AUTO_PR_VISIBLE ? "Paid add-on" : "Coming soon"}
                </span>
              </div>
              <div
                data-pencil-name="D"
                className="text-[13px]/[1.45] box-border w-full text-[#737373] font-ds-ui font-normal text-left [white-space:normal]"
              >
                {AUTO_PR_VISIBLE
                  ? "Add-on for any paid plan. One credit runs one sandboxed agent that opens a pull request. Pricing set once per-run model cost is measured."
                  : "Not part of any plan yet. When the agent ships it will be a paid add-on, with pricing set once per-run cost is measured."}
              </div>
            </div>
          </div>
          <div className="flex flex-wrap items-center gap-1.5 shrink-0">
            {["Sandboxed runner", "Opens PR for review", "Never auto-merges"].map((chip) => (
              <span
                key={chip}
                className="px-2.5 py-1 rounded-[6px] bg-[#FFFFFF] [outline:1px_solid_#17171714] text-[11px] font-ds-mono text-[#737373] whitespace-nowrap"
              >
                {chip}
              </span>
            ))}
          </div>
        </div>
      </section>
      <section
        id="faq" data-pencil-name="FAQ"
        aria-labelledby="faq-heading"
        className="box-border w-full h-fit shrink-0 flex flex-col lg:flex-row gap-10 lg:gap-[80px] px-5 py-16 sm:px-10 lg:px-[max(80px,calc((100%-1280px)/2))] lg:py-[112px] justify-start items-start"
      >
        <div
          data-pencil-name="Left"
          className="box-border w-full max-w-[400px] shrink-0 h-fit flex flex-col gap-[16px] justify-start items-start"
        >
          <h2
            id="faq-heading"
            data-pencil-name="Title"
            className="m-0 text-[28px] sm:text-[36px] lg:text-[44px] box-border text-[#171717] font-ds-sans font-medium tracking-[-0.8px] lg:tracking-[-1.2px] text-left [white-space:normal]"
          >
            Questions
          </h2>
          <div
            data-pencil-name="Desc"
            className="text-[16px]/[24px] box-border w-full text-[#737373] font-ds-sans font-normal text-left"
          >
            Anything else? Reply to your waitlist email and it reaches the builder directly.
          </div>
        </div>
        <FaqList />
      </section>
      <section
        id="cta" data-pencil-name="CTA"
        aria-labelledby="cta-heading"
        className="box-border w-full h-fit shrink-0 flex flex-row gap-0 px-5 pb-16 sm:px-10 lg:px-[max(80px,calc((100%-1280px)/2))] lg:pb-[112px] justify-start items-start"
      >
        <div
          data-pencil-name="CTA Card"
          className="box-border [flex:1_1_0] h-fit flex flex-col gap-[28px] px-6 py-12 sm:px-10 sm:py-14 lg:px-16 lg:py-[72px] justify-start items-center bg-[#0A0A0A] rounded-[24px] overflow-hidden"
        >
          <h2
            id="cta-heading"
            data-pencil-name="Title"
            className="m-0 box-border w-full max-w-[900px] h-fit shrink-0 flex flex-col gap-0 justify-start items-center font-ds-sans font-medium text-center"
          >
            <span
              data-pencil-name="L1"
              className="text-[32px]/[1.1] sm:text-[44px] lg:text-[56px] lg:leading-[59px] box-border text-[#FFFFFF] tracking-[-1px] lg:tracking-[-1.8px] text-center [white-space:normal] lg:[white-space:nowrap]"
            >
              Close the loop
            </span>
            <span
              data-pencil-name="L2"
              className="text-[32px]/[1.1] sm:text-[44px] lg:text-[56px] lg:leading-[59px] box-border text-[#FFFFFF80] tracking-[-1px] lg:tracking-[-1.8px] text-center [white-space:normal] lg:[white-space:nowrap]"
            >
              with every user who reports
            </span>
          </h2>
          <div
            data-pencil-name="Desc"
            className="text-[15px] sm:text-[16px] box-border text-[#FFFFFFB3] font-ds-ui font-normal text-center [white-space:normal] max-w-[28rem]"
          >
            First 50 builders who sign up get Indie free for 3 months. Your coupon arrives by email.
          </div>
          <WaitlistForm variant="footer" />
        </div>
      </section>
      <MarketingFooter />
    </div>
    </>
  );
}
