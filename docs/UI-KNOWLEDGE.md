# Saidloop UI & Code Knowledge Map

Canonical bridge between **`closeloop.pen`** (Pencil / pen.dev), **project knowledge (`docs/`)**, and **live code** (indexed by **CodeGraph**). Read this whenever prompting to add, design, or modify UI — either in `closeloop.pen` or in `project/frontend/`.

---

## 1. Workflows

### A. Adding or changing UI in `closeloop.pen` (pen.dev)
1. **Query CodeGraph first** (`codegraph_explore`) for the target route, components, API types (`project/frontend/src/lib/api.ts`), and domain rules (`src/lib/plans.ts`, `repos.ts`, `seats.ts`, `sentry-enrich.ts`, etc.) so the design reflects real data, states, and plan limits.
2. **Check product specs** in `docs/` (see §5) for business rules (e.g. Free-only branding, multi-repo routing, seat limits).
3. **Reuse existing tokens & components** from `closeloop.pen` (see §2–§3) — never invent ad-hoc colors, radii, fonts, or sidebar chrome.
4. **Follow frame conventions**: name screens `S-XX <Name>` (or `S-XX v2 <Name>` for revisions). Desktop app frames are `1440×900` (or `height: auto` for long settings/marketing pages) with the `248px` `App Sidebar` (`ZZxb2`).

### B. Implementing or changing UI in code (`project/frontend/`)
1. **Locate the frame** in §4 (`closeloop.pen` is the UI source of truth; latest `v2` frame wins over `v1`, and `closeloop.pen` wins over `src/design-screens/*`).
2. **Inspect the frame** via Pencil MCP (`get_app_state` → `execute` `Get` / `TakeScreenshot`). If Pencil MCP is unavailable, inspect `closeloop.pen` JSON directly by frame ID.
3. **Query CodeGraph** (`codegraph_explore`) on the target route, shared components, and API client to get current source and caller blast radius in one call.
4. **Preserve designed shell**: match sections, order, copy, and empty/loading states. Keep unwired features visible as `Coming soon` / `Upgrade` / disabled stubs — never drop designed chrome.
5. **Widget branding rule**: `.fab-sub` (`"Feedback by Saidloop"`) and all `"Powered by Saidloop"` badges are **Free plan only**, gated by `badge.on`. Paid plans show no Saidloop branding.

---

## 2. Design System Tokens (`closeloop.pen` ↔ `project/frontend/src/app/globals.css`)

`closeloop.pen` defines 67 variables that map 1:1 to CSS custom properties in `project/frontend/src/app/globals.css` (`@theme inline`):

| Category | Key Tokens | Values |
|---|---|---|
| Surfaces | `--bg-page`, `--surface`, `--surface-subtle`, `--surface-muted`, `--surface-inverse` | `#F7F7F7`, `#FFFFFF`, `#FAFAFA`, `#F5F5F5`, `#171717` |
| Text | `--text-primary` (`text-ink`), `--text-secondary` (`text-muted`), `--text-tertiary` (`text-faint`), `--text-inverse` | `#171717`, `#737373`, `#A3A3A3`, `#FFFFFF` |
| Borders | `--border-subtle` (`border-line-subtle`), `--border-default` (`border-line`), `--border-strong` (`border-line-strong`) | `#17171714`, `#1717171F`, `#D4D4D4` |
| Semantic | `--success`, `--danger`, `--info`, `--warning`, `--purple` (+ `-subtle` variants) | `#16A34A`, `#DA314A`, `#266DF0`, `#EA6C0C`, `#9333EA` |
| Radii | `--radius-xs` … `--radius-2xl`, `--radius-full` | `4px`, `6px`, `10px`, `12px`, `16px`, `24px`, `999px` |
| Fonts | `.font-ds-sans` (headings), `.font-ds-ui` (UI/body), `.font-ds-mono` (code/keys/shortcuts) | `Geist`, `Inter`, `Geist Mono` |

---

## 3. Reusable Components (`closeloop.pen` ↔ Code)

| Pencil Component (`closeloop.pen`) | Frame / ID | Code Implementation (`project/frontend/src/`) |
|---|---|---|
| Saidloop Logo | `TQYXQ` (`kKCiJ`) | `components/SaidloopLogo.tsx` |
| App Sidebar | `ZZxb2` (`kKCiJ`) | `components/AppSidebar.tsx` |
| Project Switcher Menu | `qjj48` (`kKCiJ`) | `components/ProjectSwitcher.tsx` |
| Status Badge / Status Pill | `YNCoA` / `sJSmH` | `StatusPill` in `components/ui.tsx` |
| Button (Primary / Secondary / Ghost) | `dBdtd` / `VHfpn` / `a9wUw` | `Button` in `components/ui.tsx` |
| Input / Textarea / Card / Skeleton | `AKN3k` (`OuBz2`) | `components/ui.tsx`, `InboxSkeleton.tsx`, `ReportDetailSkeleton.tsx` |
| Coach Mark | `LVCwL` (`kKCiJ`) | `components/coach/CoachMark.tsx`, `Tour.tsx` |
| Sentry Issue Card | `br5Eq` | `components/SentryIssueCard.tsx` |
| Session Replay Player | `Lxmso` | `components/SessionReplayPlayer.tsx` |
| Multi-repo UI | `ho9Yy`, `HMFLR` | `components/repos/RepositoriesSection.tsx`, `RepoAgentHint.tsx` |
| Mobile SDK Section | `Qvh11`, `a9FlC` | `components/integrations/MobileSdkSection.tsx` |
| Brand Guidelines | `r8tLc` | `app/design-system/page.tsx` |

---

## 4. Screen ↔ Route ↔ Frame ID Map

| Screen | `closeloop.pen` Frame ID(s) | Next.js Route / Package | Notes |
|---|---|---|---|
| **S-01** Landing Page | `p4Rhi` | `/` (`app/page.tsx`, `app/LandingPage.tsx`) | Marketing shell + `LandingNav`, `MarketingFooter` |
| **S-02** Sign Up / Log In | `Z4o79` | `/login`, `/signup` (`components/AuthForm.tsx`, `AuthStory.tsx`) | Includes Google One Tap |
| **S-03** Create Project | `ta8n0` | `/app/onboarding` | Onboarding step 1 |
| **S-04** Install Widget | `o1TJBV` | `/app/install`, `/app/onboarding/install` | Web + mobile SDK snippets |
| **S-05** Connect MCP | `HcHA7`, **v2:** `G05BeG` | `/app/mcp`, `/app/onboarding/mcp` | v2 adds repo-aware MCP config |
| **S-06** Inbox | `KTEN5`, Empty: `PN6mj`, **v2:** `z9TjRd` | `/app/inbox`, `/app/inbox/empty` | v2 adds repo filter |
| **S-07** Report Detail | `mxSU2`, **v2:** `HMFLR`, No repo: `ajZz9`, Sentry: `br5Eq` | `/app/tickets/[id]` | v2 adds repo/reroute + Sentry card |
| **S-08** Merge Duplicates | `PGxbA` | `/app/inbox/merge` | Duplicate merge flow |
| **S-09** Mark Fixed & Notify | `fdt3t`, **v2:** `Mixlu` | `/app/tickets/[id]/fixed` | v2 handles uncovered platform |
| **S-10** Auto PR Runs | `aDGPC`, **v2:** `aHJCX` | `/app/auto-pr` | v2 adds "Needs reroute" state |
| **S-11** Manage Public Board | `wzwAQ` | `/app/board` | Admin view of public board |
| **S-12** Project Settings | `DZHRA` | `/app/settings` | Keys, widget config, general |
| **S-13** Integrations | `wAub0`, **v2:** `ho9Yy`, Conflict: `DMYRO`, Free limits: `dmcSk`, Downgrade: `vZyTd` | `/app/settings/integrations` | GitHub multi-repo + Sentry + Slack/Linear |
| **S-14** Team & Roles | `k4JbSl`, **v2:** `APr9x` | `/app/settings/team` | v2 adds Indie seat limit state |
| **S-15** Billing & Credits | `jRMCb` | `/app/settings/billing`, `/pricing` | Plans & usage limits |
| **S-16** SSO & Audit Log | `o2XU2F` | `/app/settings/sso` | Enterprise SSO & audit trail |
| **S-17** Self-host License | `dCW7L` | `/app/settings/self-host` | License key management |
| **S-18..22** Widget & Mobile | Launcher `p6yPO`, Form `Z0n10`, Sent `skxsQ`, Fixed `QkmxJ`, Mobile `TmTzZ` | `packages/widget/src/index.tsx`, `/preview/widget/*`, `project/sdks/*` | Preact/TS web widget + Android/iOS/Flutter/RN SDKs |
| **S-23, S-27** Emails | Fixed `cXJSw`, Vote `ztvpN`, Waitlist `yG6BP` | `packages/emails/`, `/preview/email/*` | Transactional emails |
| **S-24..26** Public Board | Ideas `McGCV`, Detail `vI1RK`, Roadmap `FgnMs` | `/board/[slug]`, `/board/[slug]/ideas/[id]`, `/board/[slug]/roadmap` | Also `/board/*` preview routes |
| **S-28a..d** Join Waitlist | `dBcSs`, `owTA7`, `mWTt7`, `jEGiX` | `components/WaitlistModal.tsx`, `WaitlistForm.tsx`, `/preview/waitlist` | 4 validation/status states |
| **S-30** Coach Marks (F1–F13) | `s4aWY`..`K7PX3g` (35 frames) | `components/coach/`, `lib/tours.ts` | Guided onboarding tours |
| **S-31** Free Plan Badge | `s67yG` | `packages/widget/`, `packages/emails/`, `/board/[slug]` | Free-only `"Powered by Saidloop"` rules |

---

## 5. Project Knowledge & CodeGraph Entrypoints

| Topic | Primary Doc / Spec | CodeGraph Query / Key Paths |
|---|---|---|
| Architecture & MVP | `docs/PRD Closeloop MVP.md`, `docs/Tech Plan Closeloop MVP.md` | `project/backend/internal/`, `project/backend/api-spec/openapi.yaml` |
| User Stories & Screens | `docs/Closeloop User Stories dan Screens.md`, `docs/Brief Penyesuaian Kode ke Desain.md` | `codegraph_explore("AppSidebar ProjectSwitcher")` |
| Multi-repo Routing | `docs/PRD Multi-repo per Project.md` | `codegraph_explore("RepositoriesSection repos.ts reroute")` |
| Pricing & Plan Limits | `docs/PRD Update Pricing dan Batas Fitur.md` | `codegraph_explore("plans.ts seats.ts billing.ts usage.ts")` |
| Sentry Enrichment | `docs/Spec Enrich Sentry.md` | `codegraph_explore("SentryIssueCard sentry-enrich.ts sentry-integration.ts")` |
| Web Widget & Branding | `AGENTS.md` (Widget Launcher Hover Branding) | `codegraph_explore("widget index.tsx badge.on")` |
| Report & UI Tests | `docs/AI Report Testing Plan.md`, `project/AGENTS.md` | `pnpm test:reports`, `pnpm test:reports:ui` |

