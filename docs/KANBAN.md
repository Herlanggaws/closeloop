# Saidloop Kanban

Nov 19, 2026 (audited against code on `dev` @ `746656d`) · Status against [PRD Closeloop MVP](./PRD%20Closeloop%20MVP.md), [PRD Multi-repo per Project](./PRD%20Multi-repo%20per%20Project.md), [PRD Update Pricing dan Batas Fitur](./PRD%20Update%20Pricing%20dan%20Batas%20Fitur.md), [User Stories & Screens](./Closeloop%20User%20Stories%20dan%20Screens.md), and [Tech Plan](./Tech%20Plan%20Closeloop%20MVP.md).

Legend: **Done** = shipped and usable · **Wired** = screen built from `closeloop.pen` and connected to the API · **Partial** = some of it wired · **UI only** = screen exists, nothing behind it · **Todo** = not started.

Design source: `closeloop.pen`, read via Pencil MCP. **Code work to match the Nov 19 design update: see [Brief penyesuaian kode ke desain](#brief-penyesuaian-kode-ke-desain).** Frame node IDs per screen: [User Stories & Screens → Referensi desain](./Closeloop%20User%20Stories%20dan%20Screens.md#referensi-desain-closelooppen).

---

## Board

### Done

| ID | Item | Notes |
| --- | --- | --- |
| DES | Design system foundations | Tokens + `/design-system` review page |
| DES | S-01…S-28 screens | Built from pen → routes under `/app/*`, `/board/*`, `/preview/*` |
| DES | S-30 coach-mark tours | First-visit tours per feature (`components/coach/Tour.tsx`, `CoachMark.tsx`) |
| DES | Landing (S-01) | Pixel match, waitlist CTAs open S-28 modal |
| F1 | Email register / login (S-02) | JWT session; Google OAuth live |
| F1 | Create project API | `POST /api/projects`, public key issued, project cap by plan |
| F1 | MCP token create / list / revoke | Shown once; hashed storage |
| F2 | Ingest API | `POST /v1/ingest/reports`, upload, complete, identify, updates |
| F2 | Web widget package | `frontend/packages/widget` (Preact), "Powered by Saidloop" footer |
| F4 | Tickets API | List, get, patch status, notes, merge |
| F5 | MCP tools | `list_open_feedback`, `get_feedback_context`, `update_status`, `add_note`, `mark_fixed` |
| F6 | mark_fixed → notify path | Worker emails S-23 via Resend (or `.mail` log); in-app banner wired |
| TECH | Monorepo skeleton | Go API + Next frontend + `widget` / `emails` / `js-sdk` packages |
| TECH | Preview index | `/preview` lists all design screens |
| TECH | Report test automation | `pnpm test:reports` / `:ui` / `:all`; CI `report-tests.yml`. Last UI run Nov 17: 5/5 pass ([Report UI Issues](./Report%20UI%20Issues.md)) |
| OPS | GitHub App production guide | [GitHub App Production Setup](./GitHub%20App%20Production%20Setup.md) |
| OPS | Deploy failure alert | Timeout koneksi SSH 60s + retry sekali di rollout production. Deploy yang gagal buka GitHub issue berlabel `deploy-failed` (nama commit, link run, step yang gagal); kalau issue open dengan label itu sudah ada, tambah comment. Deploy yang sukses nutup issue tersebut (1 Dec). 2 Dec: konflik sama perubahan devops di-resolve, kedua step SSH (termasuk retry) pakai `secrets.SSH_PORT || 22`. Merged ke dev 2 Dec (PR #77) |
| OPS | govulncheck fix | Go toolchain 1.27.5 + `golang.org/x/net` v0.64.0 (GO-2026-7052/7051/7049/7038) |

### Screens (UI + wiring status)

| Screen | Route | Status |
| --- | --- | --- |
| S-03 Create project | `/app/onboarding` | **Wired** name + platforms → POST /api/projects → install |
| S-04 Install widget | `/app/onboarding/install` | **Wired** public key + snippet + demo + first-report poll. npm tab hidden until the package is publishable |
| S-04b Install status | `/app/install` | **Wired** two-column guide, snippet, first-report, demo link. Tabs per project platform; mobile projects also get Flutter and React Native tabs (Nov 20), and every SDK snippet passes the API host. Snippets point at packages that are not published yet |
| S-05 Connect MCP | `/app/onboarding/mcp` | **Wired** token + scopes + Cursor/Claude copy + test connection. Footer "Every plan includes all MCP tools, mark_fixed too." (D-01) |
| S-05b MCP status | `/app/mcp` | **Wired** status, multi-client install, token list, revoke, generate |
| S-06 Inbox (+ empty) | `/app/inbox`, `/app/inbox/empty` | **Wired** list + type/status/platform filters + empty + test report; multi-select → S-08. Empty checklist 5 steps by plan (D-02). Repo filter + column (D-15). Skeleton loader on initial load and tab changes, subtle top progress bar on revalidation (#53) |
| S-07 Report detail | `/app/tickets/[id]` | **Wired** screenshot, context, status, Reporters panel (name/email/platform), notes, activity oldest → newest, Sentry/PostHog links, header: issue button by plan + Run auto PR + Mark fixed (D-03). Repo property + reroute picker + "No repo yet" (D-16). Skeleton loader while loading (#53) |
| S-08 Merge duplicates | `/app/inbox/merge` | **Wired** pick parent + merge API |
| S-09 Mark fixed + notify | `/app/tickets/[id]/fixed` | **Wired** release note + preview + Email/In-app toggles + cross-platform warning (D-18, US-55) |
| S-10 Auto PR runs | `/app/auto-pr` | **Coming soon** (D-24): page shows a Coming soon panel while `AUTO_PR_VISIBLE` is off; API refuses runs unless `AUTOPR_ENABLED=true`. Runs list + credits code stays. Runner is a stub (opens a context PR) |
| S-11 Manage public board | `/app/board` | **Wired** slug + publish + vote counts + comment moderation + roadmap DnD |
| S-12 Project settings | `/app/settings` | **Partial** name, platforms, notify kill switches, public key, mask text inputs, soft-delete live. Widget section live (Nov 20): button label + position (Bottom right / Bottom left / Hidden) on every plan, accent colour on Studio (`PATCH /api/projects/:id/widget`, migration `024`). Board custom domain still "Coming soon" |
| S-13 Integrations | `/app/settings/integrations` | **Wired** Sentry, PostHog, Slack, Webhooks, GitHub App, GitHub Issues, Linear/Jira. Plan badges + `Upgrade to Indie/Studio` on locked cards, backend `PREMIUM_REQUIRED`, old connections grandfathered (D-04, D-08). Repositories section live (D-12). **Mobile SDK** section (Nov 26): tabs iOS, Android, Flutter, React Native; 3 steps each (install, init with the project public key, `show()`), copy per code block, GitHub link per SDK. Snippets in `lib/mobile-sdk.ts` follow each SDK README. React Native shows Soon with no install command until `@saidloop/react-native` is on npm (`REACT_NATIVE_PUBLISHED`). No pen frame yet; test `mobile-sdk.test.ts` |
| S-14 Team & roles | `/app/settings/team` | **Wired** invite/accept/resend/revoke + role change; seat caps by plan (`SEAT_LIMIT`) |
| S-15 Billing & credits | `/app/settings/billing` | **Partial** plan + usage (Reports, Projects, Auto PR credits, Seats, Repos) + credit balance. Change plan: Free/Indie/Studio cards with limit line from `lib/plans.ts` (D-05). Monthly/Yearly toggle → hosted checkout; subscribers change or cancel in the customer portal; plan follows the billing webhook (Nov 22, needs env, see "Billing go-live"). Manual `PATCH /api/org/plan` can only reach paid plans while no billing token is set. Buy credits is a stub. No invoices list in the app (portal only) |
| S-16 SSO & audit | `/app/settings/sso` | **Partial** audit log list/export wired (Business only, `PLAN_REQUIRED`); SSO SAML/OIDC is UI only. **Hidden until M6** (D-22) |
| S-17 Self-host license | `/app/settings/self-host` | **UI only** route redirects to inbox; stays hidden until M6 |
| S-18…S-20 Widget UX | `/preview/widget/*` + widget package | **Wired** launcher, annotate, Retake, Report #, `Saidloop.show()`, CDN-ready snippet |
| S-21 Fixed banner | `/preview/widget/fixed` + widget package | **Wired** ingest updates → banner; identify refetch |
| S-22 Mobile report sheet | `/preview/widget/mobile` + Android/iOS SDK | **Done** native sheet, offline state and drawing on the screenshot on Android and iOS |
| S-23 / S-27 Emails | `/preview/email/*` | **Wired** S-23 fixed, waitlist confirmation, S-27 vote verify + released-to-voters |
| S-24…S-26 Public board | `/board/[slug]` | **Wired** list/detail/roadmap + votes/comments + suggest an idea |
| S-28 Join Waitlist | `/` modal + `/preview/waitlist` | **Wired** enter / invalid / joined / already + resend; `?join=1` |
| S-30 Coach marks | in-app | **Done** F1…F12 tours |

---

## Todo by milestone

#### M0 · Validasi
- [x] Landing waitlist capture (email → Postgres + confirmation email), hero + footer forms
- [x] S-28 Join Waitlist modal
- [ ] Interview 5–10 builders; log “mau coba minggu ini”
- [x] Final name: Saidloop (domain TBD)
- [x] MoR: [Polar](https://polar.sh/) (code done Nov 22; not live until env + webhook are set up)

#### M1 · Inti web (F1, F2, F4, F5, F6)
- [x] **F1** Google OAuth
- [x] **F1** Create project (S-03) + install (S-04) + `/demo.html` widget host
- [x] **F1** Log out (revoke refresh + clear session)
- [x] **F1** Multi-project UI + project limit by plan
- [x] **F1** MCP token list / revoke / generate UI (`/app/mcp`)
- [x] **F1** Team invite + roles (US-05)
- [x] **F2** Widget: shadow DOM launcher, auto screenshot, masking, confirm (S-18…S-20)
- [x] **F2** Sensitive selectors + mask all text inputs applied before capture
- [x] **F4** Inbox wired (list, type/status/platform filters, empty, test report)
- [x] **F4** Report detail (S-07) + mark fixed (S-09) wired
- [x] **F4** Merge duplicates (S-08)
- [x] **F4** Sentry / PostHog deep links
- [x] **F5** Connect MCP (S-05) wired
- [x] **F5** ~~Free-plan read-only MCP~~ superseded by Pricing update P1: Free gets all tools (D-07, migration `021_free_mcp_write.sql`)
- [x] **F6** Resend email on fixed (S-23)
- [x] **F6** In-app fixed banner (S-21)
- [x] **F6** Per-project notify kill switches (S-12)
- [x] **F6** Mark-fixed Email / In-app channel toggles (S-09)
- [x] Dogfood: Bear Budget Web loop verified via demo host and R-UI-01

#### M2 · Mobile (F3, F7) + Multi-repo routing
- [x] **F3** Android Kotlin SDK (shake / `show()`, offline queue, masking) — `project/sdks/android` (Nov 20). Dites di emulator API 33: lapor online + offline queue terkirim otomatis, view `closeloopMask` ketutup di screenshot. Belum: publish ke Maven Central, coret-coret di screenshot, shake belum dites di HP asli (logika shake dites unit)
- [x] **F3** iOS Swift Package — `project/sdks/ios` (Nov 20). Dites di Simulator iPhone 16 (iOS 18.4): lapor masuk ke API lokal, screenshot keupload dengan view `closeloopMask` ketutup, context `screen_name` benar; core 8/8 unit test. Coret-coret di screenshot done (S-22). Belum: offline belum dites di Simulator (queue dites unit)
- [x] **F3** iOS SDK punya repo rilis sendiri: [XERV-Project/saidloop-ios](https://github.com/XERV-Project/saidloop-ios) (23 Nov). History `project/sdks/ios` dibawa lewat `git subtree split`, lisensi MIT (dipilih Herlangga), `Package.swift` di root (SPM) + `Saidloop.podspec` nunjuk ke repo itu dengan tag semver polos (`0.1.0`). Snippet install iOS di app/docs udah nunjuk ke repo baru. Properti mask iOS di-rename `closeloopMask` → `saidloopMask` sebelum tag (yang lama tetap ada, deprecated); Android masih `closeloopMask`. Monorepo tetap sumber kode; sync ke repo rilis = copy file `project/sdks/ios` lalu commit di main saidloop-ios (cek `diff -r -x .git`)
- [x] Tag + release `0.1.0` di saidloop-ios (23 Nov, commit bac8d31)
- [ ] Publish pod `Saidloop` ke CocoaPods trunk (`pod trunk push`, butuh akun trunk). 2 Des: 0.1.1 (fix warning Swift 6 `defaultAPI`, PR #91) build 0 warning, 8/8 test, `pod lib lint` lolos tanpa `--allow-warnings`. Sisa: sync ke saidloop-ios, tag + release `0.1.1`, baru trunk push
- [ ] **F3** Dogfood on Bear Budget KMP
- [x] **F3** Android SDK punya repo rilis sendiri: [XERV-Project/saidloop-android](https://github.com/XERV-Project/saidloop-android) (23 Nov). History `project/sdks/android` dibawa lewat `git subtree split`, lisensi MIT, build Gradle standalone di root. Koordinat Maven jadi `com.saidloop:android` (dulu `ai.closeloop:sdk`), package Kotlin `ai.closeloop.sdk` → `com.saidloop.sdk`, mask `closeloopMask` → `saidloopMask` (yang lama tetap ada, deprecated). Publish pakai plugin `com.vanniktech.maven.publish` (`./gradlew :sdk:publishAndReleaseToMavenCentral`). Wrapper Flutter/RN + snippet install di app udah ikut koordinat baru. Monorepo tetap sumber kode; sync = copy file `project/sdks/android` lalu commit di main saidloop-android (cek `diff -r -x .git`)
- [x] Rilis Android `0.1.0` (26 Nov): namespace `com.saidloop` verified di Central Portal (TXT DNS saidloop.com), key GPG `AE6BDACD` (Saidloop Release) di keyserver.ubuntu.com, `publishAndReleaseToMavenCentral` sukses, release/tag [0.1.0](https://github.com/XERV-Project/saidloop-android/releases/tag/0.1.0). Token Central + passphrase GPG disimpan Herlangga di password manager (token expired ~Mei 2027)
- [x] **F7** Flutter package — `project/sdks/flutter` (Nov 20). Dites di emulator Android dan Simulator iOS: lapor masuk, `SaidloopMask` ketutup di screenshot. 4/4 test Dart. Repo rilis publik [XERV-Project/saidloop-flutter](https://github.com/XERV-Project/saidloop-flutter) (Nov 23, MIT, history dari `git subtree split`), nama package `saidloop_flutter`, `dart pub publish --dry-run` lolos. Monorepo tetap sumber utama; sync = copy `project/sdks/flutter` ke repo rilis. Android: `com.saidloop:android` udah di Maven Central (Nov 26), README Flutter diupdate. Publish ke pub.dev [saidloop_flutter 0.1.0](https://pub.dev/packages/saidloop_flutter) (26 Nov), publisher `saidloop.com`, release/tag [0.1.0](https://github.com/XERV-Project/saidloop-flutter/releases/tag/0.1.0). Belum: iOS butuh `Saidloop` di CocoaPods trunk (sementara pakai baris `pod` git di Podfile)
- [x] **F7** React Native + Expo config plugin — `project/sdks/react-native` (Nov 20). Dites di emulator Android dan Simulator iOS (RN 0.76): lapor + mask + antrean offline jalan; plugin Expo dites lewat `expo prebuild` (minSdk 24, gak nurunin target iOS); JS 7/7. Belum: publish ke npm
- [x] **F7** React Native SDK punya repo rilis sendiri: [XERV-Project/saidloop-react-native](https://github.com/XERV-Project/saidloop-react-native) (23 Nov). History `project/sdks/react-native` dibawa lewat `git subtree split`, lisensi MIT. Nama npm jadi `@saidloop/react-native` (dulu `@closeloop/react-native`), podspec jadi `saidloop-react-native` dengan tag semver polos. Snippet install RN di app/docs udah pakai nama baru. Monorepo tetap sumber kode; sync = copy file `project/sdks/react-native` lalu commit di main repo rilis (cek `diff -r -x .git -x node_modules`). Wrapper Android ikut nama baru SDK Android: `com.saidloop:android:0.1.0`, import `com.saidloop.sdk.Saidloop` (namespace modul RN sendiri tetap `ai.closeloop.reactnative`)
- [ ] Publish `@saidloop/react-native` ke npm (butuh akun/org npm `saidloop`) + tag `0.1.0` (nunggu Herlangga). Catatan: tanpa SDK Android di Maven Central dan pod `Saidloop` di trunk, user luar harus pasang native SDK manual (udah ditulis di README)
- [x] **Multi-repo** see section below (R1–R3 merged to dev Nov 20; freeze routing on downgrade tanpa harus milih dulu menyusul 26 Nov)

#### M3 · Tool tim & publik (F8, F9, F11)
- [x] **F8** Slack via Incoming Webhook: new report, status, event filters
- [x] **F8** Slack OAuth channel picker — "Add to Slack" (scope `incoming-webhook`, Slack's own channel picker), keeps events, paste URL still works. Needs `SLACK_CLIENT_ID`/`SLACK_CLIENT_SECRET` from a real Slack app before it shows
- [x] **F8** Outbound Webhooks (HTTPS + HMAC)
- [x] **F8** GitHub Issues one-way create from ticket (via GitHub App)
- [x] **F8** Linear / Jira create (API key) + inbound webhook status → fixed
- [x] **F9** Public board: publish controls, ideas list, email-verified votes, comments + replies + moderation, roadmap DnD, live vote counts, voter release emails + kill switch, suggest an idea
- [x] **F11** rrweb replay, attach to ticket, default masking; gated Studio 7d / Business 30d (`ReplayAllowed`)

#### M4 · AI (F10)
- [x] **F10** GitHub App connect (S-13)
- [x] **F10** Stub runner + credits ledger + never-merge policy + flat cost (S-10, S-15). Starter credits: Free 0, paid 10
- [ ] **F10** Real agent runner (Agent SDK / Fly sandbox)

#### M5 · Beta publik
- [x] Polar billing code (Indie / Studio) + set `usage.subscribed` from Polar (22 Nov, udah di dev + prod)
  - [x] Checkout + customer portal (`POST /api/billing/checkout`, `/portal`), toggle Monthly/Yearly di Billing, switch manual ke plan berbayar ketutup begitu `POLAR_ACCESS_TOKEN` diisi (22 Nov)
  - [x] Webhook `POST /api/webhooks/billing` → plan org + `usage.subscribed` (migrasi `026_billing_subscriptions.sql`, 22 Nov)
- [ ] Polar credit packs (buy credits is a stub)
- [x] Annual pricing: Indie $150, Studio $390 (22 Nov)
- [x] Early-access Indie 3 months (30 Nov): landing copy + Billing `?code=` (auth `?next=` keeps code through login/signup, Google One Tap, and onboarding for new users with no project yet: after creating the first project they return to `billing?code=`, 1 Dec) + Polar `allow_discount_codes`/`discount_id` (log when `discounts:read` missing) + badge "Early access code applied on Indie monthly" + invite `go run ./cmd/send-early-access-invite` (`--limit` default 50, oldest first). Email invite EARLY50 udah dikirim ke waitlist di production (2 Des)
- [x] **Billing go-live**: live di production sejak 26 Nov (checkout asli sukses). Sisa di bawah:
  - [x] Review + merge branch ke `dev` lewat PR (ada migrasi `026`)
  - [x] Isi env backend di sandbox: `POLAR_ACCESS_TOKEN` (scope `checkouts:write`, `customer_sessions:write`), `POLAR_WEBHOOK_SECRET`, `POLAR_SERVER`, `POLAR_PRODUCT_INDIE_MONTHLY`, `POLAR_PRODUCT_INDIE_YEARLY`, `POLAR_PRODUCT_STUDIO_MONTHLY`, `POLAR_PRODUCT_STUDIO_YEARLY`
  - [x] Daftarin webhook sandbox `<API_URL>/api/webhooks/billing` (format Raw, API version 2026-10), event `subscription.created`, `.active`, `.updated`, `.uncanceled`, `.canceled`, `.revoked`
  - [x] (30 Nov) Di dashboard Polar: nyalain Customer Portal "Enable subscription plan changes" (tanpa ini Switch plan buntu); biarin "Allow multiple subscriptions" mati
  - [x] Tes di sandbox asli 22 Nov: beli Indie, ganti ke Studio, cancel (plan tetap), uncancel, revoke (balik Free). Keempat produk dicek harga + interval-nya lewat checkout
  - [x] (30 Nov) Production: reset secret webhook (sempat ke-screenshot), API version 2026-10, cek interval produk Yearly
  - [x] (30 Nov) Setting provider: proration "Prorate and charge now" + grace period
  - [ ] Putusin tax behavior: default location-based bikin harga udah termasuk pajak di luar US/Canada/India
  - [ ] Sebelum April 2027: pindah webhook ke API version 2027-01 dan tes ulang
  - [x] (26 Nov) Ulang untuk production (token, secret dan product ID beda; `POLAR_SERVER=production`), taroh di `project/backend/.env` server karena `project/.env` ikut kebaca container frontend. Selama token kosong, owner masih bisa pindah ke plan berbayar gratis lewat `PATCH /api/org/plan`
  - [x] Putusin org yang sudah Indie/Studio manual: **harus subscribe** (30 Nov). Script `go run ./cmd/require-manual-subscribe` (dry-run list; `--notify` = email dulu baru deadline +7d, Indie dapat EARLY50 / Studio tidak, skip no-owner-email; `--enforce` = overdue → Free via freeze). Migrasi `029_org_subscribe_deadline`. Exempt: `ADMIN_EXEMPT_ORG_IDS`. **Sisa:** jalankan `--notify` lalu nanti `--enforce` (jangan di prod dari PR ini). early-access-promo (#67) udah masuk dev 1 Dec, jadi link /pricing di email udah ada
- [x] Billing, bug dari tes sandbox 22 Nov:
  - [x] Email akun yang ditolak provider (domain tanpa mail server) bikin checkout 502: sekarang checkout tetap kebuka, email diisi di sana
  - [x] "Payment received" nyangkut selamanya kalau webhook gak dateng: setelah 30 detik bilang jangan bayar lagi + contact support, terus ngecek sampai 10 menit, dan `?checkout=success` dibuang setelah plan nyala
  - [x] Setelah cancel, Billing nunjukin "Ends on <tanggal>" (`usage.billing_ends_at`) dan gak nawarin cancel lagi
- [ ] Billing, batasan yang diketahui:
  - [ ] Satu email untuk dua workspace: checkout kedua ditolak provider, dan portal tidak bisa dibuka untuk workspace yang customer-nya milik workspace lain
  - [x] Kirim ulang invite yang expired sekarang cek batas seat (26 Nov): `SEAT_LIMIT` + banner seat di Team, test `TestTeam_ResendExpiredInviteChecksSeats`
  - [x] Copy S-15 diganti (26 Nov): pill "Not billed" cuma buat plan berbayar tanpa subscription; Free: "Upgrading opens a secure checkout. Cancel anytime from this page." Pen belum ikut diubah
- [x] Quota soft-block when over plan
- [x] Pricing update P1 + P2 gating (D-07, D-08, D-09). Seat Indie = 2 (D-21, diubah 22 Nov) dan badge cuma di Free (D-20) done
- [ ] Open waitlist → paid; target 10 paying builders / 90 days

#### M6 · Business (F12)

> **Plan Business disembunyikan sampai M6.** Selama itu, user hanya melihat Free, Indie dan Studio. Kode Business yang sudah ada (audit log, gating `business`) tetap di repo, tapi tidak boleh terlihat atau bisa dipilih. Task penyembunyian: **D-22** di [brief](./Brief%20Penyesuaian%20Kode%20ke%20Desain.md).
- [x] **D-22** Sembunyikan plan Business dari semua UI (landing, Billing, sidebar, FAQ, JSON-LD, copy upsell). Flag `BUSINESS_PLAN_VISIBLE` di `frontend/src/lib/plans.ts`
- [ ] **F12** SAML / OIDC SSO + force-SSO (S-16)
- [x] **F12** Audit log + export — sudah dibangun, disembunyikan sampai M6 bersama S-16
- [ ] **F12** Docker / Helm self-host + license activation (S-17)
- [x] Session replay 30 hari (retensi Business; Studio 7 hari tetap jalan) — udah ada: `ReplayRetentionDays` + purge di worker, dites `TestR_REPLAY_03`
- [ ] Kuota laporan sesuai kontrak + harga mulai $149
- [ ] Billing Business (kontrak / invoice tahunan, lisensi self-host)
- [ ] Tampilkan lagi plan Business di landing, Billing, sidebar (balikkan D-22)

---

## PRD Update Pricing dan Batas Fitur (Nov 19)

Updated Nov 19 after D-01…D-09, D-22. Indie seats (D-21) and the badge (D-20) are done. D-10 (`usage.subscribed`) done Nov 22; billing go-live is open, see M5.

| ID | Item | Status | Story |
| --- | --- | --- | --- |
| P1 | Free gets all MCP tools | **Done** token always `read`+`write`, `mcp.go` checks scope only | US-60 |
| P1 | Migrate active Free tokens to `read`+`write`, log in audit + changelog | **Done** `021_free_mcp_write.sql`, one `mcp.token.scope_upgraded` audit row per org | US-61 |
| P1 | Notify reporters on Free | **Done** MCP `mark_fixed` works on Free | US-62 |
| P1 | `QUOTA_LOCKED` error with reset date + upgrade link on MCP | **Done** MCP + `GET /api/tickets/:id` return `QUOTA_LOCKED` with `reset_at`, `upgrade_url` | US-63 |
| P2 | Slack + GitHub Issues require Indie (`PREMIUM_REQUIRED`), S-13 Indie label + Upgrade | **Done** connect + create-issue gated; connections that existed before the gate are grandfathered (`022_integration_grandfathered.sql`) | US-64 |
| P2 | Linear + Jira require Studio | **Done** same mechanism | US-69 |
| P2 | Public board requires Indie | **Done** publishing an idea (`is_public: true`) needs Indie; unpublish always allowed; already-public ideas stay | US-69 |
| P2 | Badge "Powered by Saidloop" only on Free | **Done** Nov 19 (D-20), Herlangga approved | US-65, US-66 |
| P2 | `MaxReposPerProject` (3 / 5 / 10 / ∞) | **Done** `entitlements.go` + `usage.repos` via `/api/me?project_id=` (counts `project_repos`, D-11) | US-68 |
| P3 | Indie seats: `MaxSeats: 3` → 1 → 2 | **Done** Nov 22: 2 seats and $15 (competitor check). Was 1 seat from Nov 19 (D-21). Existing members keep access; new invites get `SEAT_LIMIT` and the S-14 v2 banner | US-67 |
| UI | Billing Change plan cards with limit line | **Done** (D-05) | US-68 |
| UI | Landing pricing cards | **Done** (D-06), 3 cards until M6 | US-68 |
| UI | Remove "read-only / mark_fixed needs Indie" copy | **Done** (D-01, D-02) | US-60 |
| TEST | Entitlement test per plan for every feature on a plan card | **Done** `TestIntegrationAndBoardGatingPerPlan` + `TestPlan_*` HTTP tests | US-69 |

## PRD Multi-repo per Project (Nov 19) — merged to dev Nov 20

R1–R5 merged to dev on Nov 20 (migration `023_project_repos.sql`; old `repo_full_name` becomes the fallback repo). Not done yet: the runner never actually returns `needs_reroute` (it is still the stub that opens a context PR). Connecting the GitHub App no longer picks one repo: a single-repo install is added for you, otherwise the Add repository modal opens (Nov 20).

| ID | Item | Milestone | Story |
| --- | --- | --- | --- |
| R1 | `project_repos` + `project_repo_routes` tables, migrate existing `repo_full_name` as fallback | M2 | US-45…US-47 |
| R1 | S-13 repo list: platform + path per repo, fallback flag, "x of y repos", disabled add at limit | M2 | US-45…US-48 |
| R1 | Downgrade over limit: pick active repos, freeze routing for the rest | M2 | US-48 |
| R2 | Route new tickets by platform → `tickets.repo_id` / `repo_path`; `ticket_routed` event | M2 | US-49 |
| R2 | Inbox Repo filter + "No repo yet" | M2 | US-50 |
| R2 | Change ticket repo in S-07, log in history, `ticket_rerouted` | M2 | US-51 |
| R3 | `list_open_feedback(repo)`, `get_feedback_context` returns repo/path/platform | M2 | US-52, US-53 |
| R3 | `reroute_feedback(ticket_id, repo, reason)` MCP tool | M2 | US-54 |
| R3 | S-05 guide: fill `repo` from `git remote get-url origin` | M2 | US-52 |
| X | Cross-platform warning on mark fixed (MCP `confirm: true` + S-09 block with reporters per platform) | M2 | US-55 |
| R5 | GitHub Issues created in the ticket's repo | M3 | US-59 |
| R4 | Auto PR uses ticket repo; `needs_reroute` + `suggested_repo` + credit refund; "Run in suggested repo" in S-10 | M4 | US-56, US-57 |
| R4 | Opt-in read access to other repos in the project | M4 | US-58 |

## Design in `closeloop.pen` (re-audit Nov 19)

Every story in both new PRDs now has a design: v2 frames, S-31 badge, and the coverage map in frame `SimGS`. Node IDs per story: [User Stories & Screens → Referensi desain](./Closeloop%20User%20Stories%20dan%20Screens.md#referensi-desain-closelooppen). Score 8.5/10 (was 6/10).

Fixed since the first audit: Saidloop copy on landing, waitlist, widget, emails and snippets; Free "full MCP loop" copy on S-01, S-05 and S-06 empty; Linear/Jira labelled Studio; S-15 Change plan with the limit line, seats and repos; S-09 cross-platform warning; S-13 repo list; S-06 repo filter; S-07 repo + reroute; S-10 `needs_reroute`; S-07 timeline order; S-06 empty Free gating.

Still open:
- [x] Coach mark F5 footer now "Every plan includes all MCP tools, mark_fixed too." (fixed in pen Nov 20)
- [x] S-14 v2 switcher now "Pixel Studio · Indie"; S-14 Studio quota already 312 / 10,000 (fixed Nov 20)
- [x] S-10 v2 Needs reroute row PR now `—` (fixed Nov 20)
- [x] S-09 v2 banner card now "2 reporters on Web" (fixed Nov 20)
- [x] GitHub Issues card now "Create issues from tickets" in every S-13 frame (fixed Nov 20)
- [x] Domain mix: semua URL dan email From pakai `saidloop.com` / `api.saidloop.com` (1 Dec; Resend verified di saidloop.com)
  - [x] leftover old-domain text in closeloop.pen mocks and changelog fixed (7 Dec)
- [x] S-15 Change plan: Studio "· 5 seats", Business "· Unlimited seats" in pen and `lib/plans.ts` (fixed Nov 20)

## Brief penyesuaian kode ke desain

**Agent: baca [Brief Penyesuaian Kode ke Desain](./Brief%20Penyesuaian%20Kode%20ke%20Desain.md) sebelum mengerjakan item di bawah.** Tiap ID (D-xx) punya frame + node ID, file yang diubah, copy persis, perubahan backend, kriteria selesai, dan bagian desain yang harus diabaikan. Centang di sini setelah selesai.

Fase A · samakan screen yang sudah ada (frontend saja)
- [x] D-01 S-05 Connect MCP: hapus copy read-only, footer "Every plan includes all MCP tools" (`HcHA7`)
- [x] D-02 S-06 Inbox empty: checklist sesuai plan (`PN6mj`)
- [x] D-03 S-07 Report detail: panel Reporters, tombol issue per plan, timeline lama → baru (`mxSU2`)
- [x] D-04 S-13 Integrations: Linear dan Jira berlabel Studio (`wAub0`)
- [x] D-05 S-15 Billing: Change plan dengan baris limit, usage Seats + Repos (`jRMCb`)
- [x] D-06 S-01 Landing pricing: isi kartu baru (`BPPVw`)
- [x] D-22 Sembunyikan plan Business sampai M6 (landing, Billing, sidebar SSO, FAQ, JSON-LD, copy upsell)

Fase B · pricing di backend
- [x] D-07 Free dapat semua tools MCP + migrasi token + `QUOTA_LOCKED` (US-60, US-61, US-63)
- [x] D-08 Gating Slack / GitHub Issues → Indie, Linear / Jira → Studio, board → Indie + UI `dmcSk` (US-64, US-69)
- [x] D-09 `MaxReposPerProject` + `usage.repos`
- [x] D-10 `usage.subscribed` dari penyedia pembayaran (22 Nov): `/api/me` kirim `subscribed` + `billing_interval` dari subscription aktif. Butuh env asli + webhook terdaftar, lihat Billing go-live di M5

Fase C · multi-repo — udah di-merge ke dev 20 Nov (migrasi `023`). Yang masih kurang: runner auto PR masih stub (gak pernah balikin `needs_reroute` sendiri) Connect GitHub App udah gak maksa pilih 1 repo lagi (20 Nov).
- [x] D-11 Tabel `project_repos` / `project_repo_routes`, kolom tiket, migrasi `repo_full_name`. — `023_project_repos.sql` + migrasi repo lama jadi fallback
- [x] D-12 S-13 v2 Repositories (`ho9Yy`, `dmcSk`). — S-13 Repositories section, counter, limit copy, read-access toggle
- [x] D-13 Add repository modal + `PLATFORM_CONFLICT` (`DMYRO`). — modal Add repository + `PLATFORM_CONFLICT` / `REPO_LIMIT`
- [x] D-14 Downgrade: pilih repo yang tetap routing (`vZyTd`). — modal pilih repo + `POST /repos/active`, repo lain `routing_paused`
- [x] D-15 Routing tiket + filter/kolom Repo di inbox (`z9TjRd`). — routing saat ingest + `ticket_routed`, filter `?repo=` + kolom Repo di inbox
- [x] D-16 S-07 repo, reroute, "No repo yet" (`HMFLR`, `ajZz9`). — properti Repo + picker reroute + "No repo yet" di S-07, issue di repo tiket
- [x] D-17 MCP `repo` param + `reroute_feedback` + panduan S-05 v2 (`G05BeG`). — `list_open_feedback(repo)`, `reroute_feedback`, konteks repo/path/platform, panduan S-05
- [x] D-18 Peringatan lintas platform di mark fixed (`Mixlu`). — peringatan lintas platform di S-09 + MCP `confirm: true`, `notify_platforms[]`
- [x] D-19 Auto PR `needs_reroute` + refund (`aHJCX`). — auto PR pakai repo tiket, `needs_reroute` + refund, kartu Run in <repo> di S-10

Fase D · menunggu keputusan (jangan dikerjakan dulu)
Status Nov 22: D-10, D-20 dan D-21 done di kode. Go-live billing masih open (M5).
- [x] D-20 Badge "Powered by Saidloop" di form/sent/banner/email, hover `"Feedback by Saidloop"` di tombol launcher widget (`button.fab`), dan footer "Powered by Saidloop" di public board **cuma di Free**. `/v1/ingest/config` kirim `badge` + `badge_url` (UTM `utm_source=badge&utm_medium={surface}&utm_campaign={project_id}`), `/api/public/boards/:slug` kirim `project.badge` + `badge_url` (`utm_medium=board`). Diputusin ulang Herlangga 23 Nov (sebelumnya 22 Nov: hover launcher tampil di semua plan). Dijaga `R-UI-24` + `TestPlan_BoardBadgeFreeOnly`
- [x] D-21 Seat Indie = 2 sejak 22 Nov (awalnya 1, detail berikut dari 19 Nov) + S-14 v2 (`APr9x`): subjudul `x of 1 seat used`, banner merah `Invite not sent. Indie includes 1 seat.` + `Upgrade to Studio`, header Members `over the Indie seat limit`. Diputusin Herlangga 19 Nov
- [x] D-23 Landing full-width di layar lebar (22 Nov): banner, nav, background section dan footer full-bleed, konten tetap max 1280px di tengah; tombol hero `Join the waitlist` nggak abu-abu/disabled lagi waktu email kosong (validasi pakai `required` + `type=email`). Belum di-deploy ke prod.
- [x] D-24 Auto PR jadi "Coming soon" sebelum rilis Indie (23 Nov). Runner sekarang cuma commit file catatan `.saidloop/autopr-*.md`, belum ada fix dari AI, jadi gak boleh dijanjiin ke plan berbayar. Flag frontend `AUTO_PR_VISIBLE=false` (`lib/plans.ts`): item "Auto PR starter credits" dihapus dari Indie, landing (kartu AI auto PR + strip credits) jadi Coming soon dan contoh root cause jadi "Preview", nav Auto PR runs jadi Soon, `/app/auto-pr` nampilin Coming soon, tombol Run auto PR disabled, baris credits di sidebar + Billing diumpetin, tour auto-pr mati, toggle read access repo disabled, copy GitHub App/GitLab di Integrations gak nyebut Auto PR. Backend: `POST /api/tickets/:id/autopr` balikin 409 `AUTOPR_UNAVAILABLE` kecuali `AUTOPR_ENABLED=true`, dan worker gak dapet executor (run nyangkut = failed + refund). Starter 10 credits tetep ke-seed diam-diam. Terms gak nyebut nama payment provider lagi. Test: `TestAutopr_DisabledByDefault`, `plans.test.ts`, R-UI-06 + R-UI-22. Susulan 7 Dec: kartu Auto PR di Linked sidebar halaman tiket gak ada tombol Run lagi, cuma "Auto PR · Coming soon" (ticket Linked card Run button hidden as Soon, `lib/autopr-linked.ts` + `autopr-linked.test.ts`)
- [x] D-25 Akses workspace ikut plan owner, bukan plan invitee (25 Nov). Bug: (1) invitee yang udah punya akun Free gak bisa buka project owner karena `PrimaryOrg` selalu milih org yang dia owner-in duluan; (2) invitee baru yang signup lewat invite kelihatan "Studio" karena org pribadinya yang kosong dihapus pas accept, jadi satu-satunya workspace dia ya workspace owner. Bukan bocor billing (billing tetep owner-only, seat dihitung di org owner), tapi plan pribadinya ilang. Fix: kolom `users.active_org_id` (migrasi 027), accept invite pindahin user ke workspace yang ngundang dan gak hapus workspace pribadinya lagi, `GET /api/orgs` + `POST /api/orgs/active` + `orgs` di `/api/me`, project switcher punya bagian "Workspaces" (cuma muncul kalau >1) dan subjudulnya nyebut nama workspace kalau bukan punya sendiri. Test: `TestTeam_InvitedFreeUserOpensOwnerProject`, `TestTeam_NewSignupFromInviteKeepsOwnFreePlan`, `TestTeam_CannotSwitchToForeignWorkspace`, `workspaces.test.ts`. Belum dicek ke frame pen (Mac offline pas dikerjain)
- [x] D-25 backfill invitee tanpa org pribadi (1 Dec, rework): CLI `go run ./cmd/repair-active-org` (dry-run baca saja, tanpa `db.Migrate`; wajib migrasi `027`; print host/dbname). **Jangan** ubah `active_org_id` yang null (normal signup). `--apply` (satu transaksi, idempotent): (1) user punya membership tapi bukan owner di org mana pun → buat org Free + membership owner seperti signup; (2) `active_org_id` terisi tapi tidak ada row membership → set NULL; (3) user tanpa membership cuma di-list. Test: `TestRepairActiveOrg_*` di `repair_active_org_test.go`
- [x] Frame pen `Project Switcher Menu` (`qjj48`, di Saidloop — Components sebelah App Sidebar) buat dropdown project switcher + bagian "Workspaces" (D-25), kode disamain (27 Nov). Frame ditambah langsung di file .pen karena Pencil MCP gak bisa baca dokumen yang kebuka
- [ ] Nyalain lagi Auto PR (balikin D-24) setelah runner beneran nulis fix: `AUTO_PR_VISIBLE=true` + `AUTOPR_ENABLED=true`
- [x] Downgrade Indie → Free (audit 23 Nov, disetujui Herlangga): Slack berhenti posting (worker `notifySlack` cek plan, koneksi sebelum gating tetep jalan), public board + vote/komentar/suggest jadi 404 di bawah Indie. Data dan koneksi tetep, nyala lagi pas upgrade. Test: `TestR_SLACK_07_DowngradePausesSlack`, `TestPlan_DowngradeHidesBoard`
- [x] Downgrade freeze (26 Nov, dipilih Herlangga "Bekuin semua yang lebih"): yang lebih dari limit plan baru dibekuin, data gak dihapus, nyala lagi pas upgrade. Project paling baru di atas limit nolak laporan baru (402 `PROJECT_FROZEN`, juga suggest board), tag "Paused" di project switcher. Member yang join paling akhir di atas limit seat jadi read-only (role efektif viewer, `seat_locked` di `/api/org/members`, label di Team). Invite lama gak bisa di-accept kalau seat udah penuh (`SEAT_LIMIT`). Repo di atas limit otomatis berhenti routing ke repo itu (fallback + repo paling lama tetep jalan) tanpa nunggu owner buka modal. Semua dihitung dari plan sekarang (`application/plan_freeze.go`). Test: `TestDowngrade_*`
- [x] Free: link "Open" board di Project settings dan "View board"/"Copy link" di Public board diumpetin di bawah Indie (board-nya 404) (26 Nov)
- [ ] Downgrade freeze lanjutan: owner belum bisa milih project mana yang tetep aktif (sekarang yang paling lama); widget di project beku cuma nampilin error kirim biasa
- [x] Tombol "Log in" balik lagi di nav landing (desktop + menu mobile) ke `/login`, buat jualan Indie (23 Nov). Test: `landing nav has a Log in link` di `e2e/marketing.spec.ts`
- [x] Section Mobile SDK di Integrations (26 Nov): iOS (SPM + CocoaPods), Android (Maven Central), Flutter (pub.dev), React Native (Soon). Test `mobile-sdk.test.ts`
- [x] Copy kartu Sentry di Integrations dijujurin (2 Des): "Link each report to the Sentry error the user just hit". Kodenya cuma nyambungin lewat Sentry event ID terakhir di browser, gak ada match by user/release. Pen ikut diubah. Integrasi ini nempelin konteks ke laporan, bukan bikin tiket dari error Sentry (Sentry → Inbox belum ada)
- [x] Copy semua kartu Integrations dijujurin (2 Des): GitHub Issues "auto-close coming soon" (event `issues` belum di-handle), Linear "two-way sync coming soon" (cuma Linear Done → fixed), Jira "close tickets on Done", Webhooks "new reports and status changes". Tour integrations ikut. Pen + changelog diupdate
- [x] SECURITY (2 Des): `/webhooks/linear` cek `Linear-Signature` (HMAC-SHA256) + `webhookTimestamp` maks 5 menit, `/webhooks/jira` cek `X-Hub-Signature: sha256=…`, pakai `webhook_secret` per project (field baru di modal Linear/Jira, ke-redact, re-save tanpa ngetik ulang gak ngapus). Tanpa secret = 401, sync mati. Key Jira yang sama di project lain cuma kena kalau secret-nya cocok. Linear canceled dan Jira Won't Do/Duplicate/Cannot Reproduce gak dianggap fixed. Test `TestR_TRACK_04`…`11`. **Koneksi lama harus isi secret** atau sync Done → fixed berhenti. Pen belum punya frame modal Linear/Jira
- [x] GitHub Issues auto-close (2 Des, PR #87): event `issues` closed → tiket fixed, cocokin repo + nomor issue, `not_planned` di-skip. **Sisa:** centang event "Issues" di setting GitHub App, tanpa itu event gak pernah dikirim
- [x] Fix GitHub issue dobel (7 Des): di prod klik "Create issue" dapet "Failed to fetch" padahal issue udah kebuat, klik ulang bikin issue kedua (#100 + #101 di closeloop). Backend: create issue dikunci per tiket (`pg_advisory_xact_lock`) dan jalan di context yang gak ikut batal kalau browser putus (maks 45 detik, di bawah timeout nginx 60 detik), jadi link issue tetap kesimpen. Frontend: kalau request gagal, cek ulang tiket dulu dan tampilin link issue-nya kalau ternyata udah ada. Test `TestR_GHISSUE_07` (2 klik barengan = 1 issue) + `TestR_GHISSUE_08` (browser putus, retry dapet issue yang sama). **Sisa:** penyebab "Failed to fetch"-nya sendiri belum kebukti (dugaan nginx 504 karena request lambat), perlu cek log nginx + backend prod 7 Des 03:40-03:44 UTC
- [x] GitHub issue di panel Linked ReportDetail (7 Des): create/open pindah dari header ke baris Linked (sebelum Auto PR); helper `githubIssueFromEvents` + unit test. Perilaku POST `/api/tickets/:id/github-issue` dan gating plan tetap sama
- [ ] Opsi auto-create GitHub issue per project (belum ada)
- [x] Tutup GitHub issue saat tiket Saidloop di-mark fixed (7 Des): begitu tiket yang punya issue GitHub terhubung pindah ke `fixed` (dashboard PATCH status, MCP `mark_fixed`/`update_status`, webhook Linear/Jira, PR merge), backend ikut nutup issue-nya lewat `PATCH /repos/{owner}/{repo}/issues/{n}` dengan `state=closed` + `state_reason=completed` pakai installation token GitHub App. Hook-nya di `Store.UpdateTicketStatus` (satu jalur status), cuma jalan di transisi beneran ke fixed, di goroutine terpisah (timeout 30 detik) jadi gagal/403/404/timeout gak pernah ngeblok perubahan status; hasilnya masuk catatan tiket ("GitHub issue #N closed" / "Could not close GitHub issue #N"). Loop guard: webhook GitHub issue closed → fixed lewat `SyncTicketFixedFromGitHubIssue` yang gak pernah manggil GitHub balik; issue yang udah closed (422) dianggap no-op. Dilewati diam-diam kalau org belum Indie+, GitHub App belum connect, atau tiket gak punya issue. Test `TestR_GHISSUE_09` (API nutup issue, assert body PATCH) + `_10` (MCP) + `_11` (loop guard webhook) + `_12` (sudah closed = no-op) + `_13` (500/403/404 tetap fixed) + `_14` (org non-Indie gak manggil GitHub) + `_15` (hanya transisi beneran + tiket tanpa issue). **Sisa:** reopen tiket (fixed → open) belum buka lagi issue GitHub-nya; kalau close gagal gak ada retry otomatis (cuma catatan di tiket + log); belum diverifikasi manual ke GitHub App asli di prod
- [x] Fix widget nyangkut "Capturing…" selamanya di in-app browser iOS (Threads/Instagram) (10 Des): `domToCanvas` gak ada timeout total, dan `cloneVideo` modern-screenshot nunggu `loadMedia` + event `seeked` tanpa batas, jadi satu `<video>` di halaman bisa bikin promise gantung (filter blur di node sensitif juga gak pernah dikembaliin). Sekarang: `withTimeout` bungkus seluruh capture (config fetch + render) 10 detik untuk Visible area dan Snip, fetch config dibatasi 4 detik (fallback `NO_CONFIG`, config fallback gak di-cache), filter blur selalu dikembaliin pas timeout lewat `AbortSignal`, capture yang telat selesai diabaikan (capture id), elemen `VIDEO` dikeluarkan dari render. Kalau gagal: flag `captureUnavailable` selama sesi halaman, preview nampilin "Screenshot unavailable — we will send your report without one.", tombol Snip diumpetin, Visible area tetap jadi retry. Screenshot sekarang opsional: Send aktif asal ada pesan, upload PUT dilewati, `context.screenshot_unavailable` nyimpen alasannya. Backend gak perlu diubah (attachment tetap `uploaded=false`, detail tiket + MCP cuma kasih `url` kalau uploaded). Test: `capture.test.ts`, `report.test.ts`, `TestR_ING_10`, `TestR_MCP_05`. Belum dites di perangkat iOS asli. Frame pen S-18…S-20 gak dicek (Pencil MCP gak tersedia)
- [ ] Widget: capture cuma viewport, bukan seluruh `document.body`, di mobile. Sekarang `domToCanvas(document.body)` render seluruh halaman lalu di-crop, mahal di halaman panjang dan webview iOS
- [ ] Widget "Report a problem" di saidloop.com gagal kirim dari browser Claude (7 Des): POST `/v1/ingest/reports` ditolak CORS (gak ada `Access-Control-Allow-Origin`). Belum dicek apakah kena di browser lain juga
- [ ] Linear two-way sync: push status Saidloop ke Linear
- [ ] React Native (ditunda, keputusan Herlangga 26 Nov: tetap "Soon"): publish `@saidloop/react-native` ke npm, lalu set `REACT_NATIVE_PUBLISHED=true` di `lib/mobile-sdk.ts` (juga install page S-04/S-04b masih nampilin `npm install` RN)
- [x] Flutter: `saidloop_flutter` 0.1.0 di pub.dev udah di-un-retract lagi (26 Nov), `^0.1.0` resolve
- [ ] Tambah frame Mobile SDK ke S-13 di `closeloop.pen`
- [x] "3 months free for early access" → diskon EARLY50 di payment dashboard + checkout wiring (30 Nov). Sisa ops: kirim email invite ke waitlist (`--send`)
- [x] D-26 Sentry + PostHog (1 Des). Sentry: project `saidloop-api` (Go: panic + respon 5xx per route) dan `saidloop-web` (Next.js browser/server/edge + `global-error`) di org `xerv-project`. PostHog: org baru "Saidloop" (free plan cuma 1 project/org, org Xerv dipake Bear Budget), project id 780183. Frontend: pageview, `checkout_started`, `project_created`, identify pakai user id + org id + plan (tanpa email/nama), replay mask semua input + semua teks di `/app` dan `/invite`, posthog-js di-lazy-load. Backend: `user_signed_up` (password/google/one-tap) + `org_plan_changed` dari webhook billing. Semua mati kalau env kosong. Privacy page nyebut Sentry + PostHog. Test: `observability_test.go`, `analytics.test.ts`, `sentry-options.test.ts`
- [x] (2 Des, dicek live) Nyalain Sentry + PostHog di prod: repo variables `NEXT_PUBLIC_SENTRY_DSN` + `NEXT_PUBLIC_POSTHOG_KEY` (build frontend), dan `SENTRY_DSN`, `SENTRY_ENVIRONMENT=production`, `POSTHOG_KEY` di `project/backend/.env` VM
- [x] Upload source map ke Sentry (2 Des, PR #88): `SENTRY_AUTH_TOKEN` lewat BuildKit secret, map dihapus abis upload, token kosong = warning (deploy tetep jalan). **Sisa:** bikin secret `SENTRY_AUTH_TOKEN` di GitHub, cek log upload di deploy pertama
- [x] Dogfood: widget di saidloop.com bisa nyambungin report ke error Sentry + replay PostHog kita sendiri (1 Des). SDK npm gak bikin global, jadi `exposeForWidget` cuma expose `window.Sentry.lastEventId()` + `window.posthog.get_session_id()`. Test: `analytics.test.ts`
- [ ] Isi integrasi Sentry (`xerv-project` / `saidloop-web`) + PostHog (`https://us.posthog.com` / `780183`) di Integrations project dogfood (yang dipakai widget `pk_3e71e4db…`)
- [x] **Enrich laporan user pakai data Sentry** (diputusin Herlangga 2 Des: "enrich, bukan ingest", Free di semua plan, v1 komplit). Spec: [Spec Enrich Sentry](./Spec%20Enrich%20Sentry.md). Kerjain setelah fix SECURITY webhook Jira/Linear di atas
  - [ ] E-0 Cek data prod: % report yang punya `context.sentry_event_id` dan `user_id`; tes endpoint Sentry (eventids, issue detail, latest event, search `user.id` + start/end) pakai token read-only di org `xerv-project`
  - [x] E-1 Sentry client Go (base URL US/EU/custom, handle 429) + field Auth token & Region di modal Sentry, validasi token pas save (`GET /api/0/organizations/{org}/`). Token di `config.token` (udah kena enkripsi + redact). Pen: frame modal Sentry token/region belum ditambah.
  - [x] E-2 Migrasi `ticket_sentry_links` + job enrich async: Match A by event ID, Match B by user ID + jendela −10/+2 menit (maks 3, label "kemungkinan"), retry +1/+5/+30 menit, refresh angka kalau `fetched_at` > 1 jam. Jangan simpan `vars`, data breadcrumb, email/IP — migrasi `030`, job `sentry_enrich` + store/list/count/refresh, tes `R_SENTRY_01`…`08`
  - [x] E-3 MCP: field `sentry` di `get_feedback_context` (frame in-app maks 20, breadcrumb maks 10, `note` buat Match B) + `sentry_users` di `list_open_feedback`
  - [x] E-4 Frame pen kartu Sentry dulu, lalu UI: kartu di tab Sentry ReportDetail (judul, culprit, event/user, release pertama, cara cocok, top 5 frame, "N laporan lain nyambung"), subtitle sidebar, badge "Sentry · N" di Inbox
  - [x] E-5 Test backend + e2e; docs setup: `user.id` harus sama di Saidloop `identify()` dan `Sentry.setUser()`
- [ ] Fase 2 enrich Sentry (setelah v1 jalan dan kelihatan seberapa sering Match B meleset): `Saidloop.setContext(key, value)` di SDK Android, iOS, Flutter biar app mobile bisa kirim `sentry_event_id` (Match A buat mobile). Butuh rilis versi baru tiap SDK

---

## Open questions

- [x] Nama final: Saidloop (domain TBD)
- [x] MoR: Polar (https://polar.sh/) — bukan Lemon Squeezy / Paddle
- [x] Domain final: `saidloop.com` (API `api.saidloop.com`)
- [x] Seat Indie: 2, harga $15 (diputusin 22 Nov; sebelumnya 1 seat dan $12)
- [ ] `closeloop.pen` belum ikut: S-01 pricing, S-06 checklist, S-14 v2, S-15 masih $12 / 1 seat
- [x] Badge Saidloop (form/sent/banner/email, hover launcher, footer public board) cuma di Free; Indie ke atas bersih (diputusin ulang Herlangga 23 Nov; dijaga `R-UI-24`, `TestPlan_BoardBadgeFreeOnly`)
- [ ] Kuota Free tetap 50?
- [ ] Angka repo per project (3 / 5 / 10) — validate in M0 interviews
- [ ] Basis repo: fork pola Bear Budget Go vs clean (current: new repo)
- [ ] Siapa 5–10 builder interview?
- [ ] Jam / minggu kapasitas

---

## Milestone progress (rough)

| Milestone | Focus | Status |
| --- | --- | --- |
| M0 | Landing + waitlist + interviews | Waitlist + confirmation shipped; interviews todo |
| M1 | F1 F2 F4 F5 F6 | Complete and validated on Bear Budget Web. Free MCP gate reverted (Pricing P1, D-07) |
| M2 | F3 F7 mobile + Multi-repo R1–R3 | SDK + multi-repo done; open: CocoaPods trunk, npm RN, dogfood Bear Budget KMP |
| M3 | F8 F9 F11 | Done (Slack OAuth needs the Slack app credentials in env). Plan gating for integrations and board shipped (D-08) |
| M4 | F10 | GitHub App + stub runner done; real runner open |
| M5 | Billing + public beta + Pricing update | Billing code and pricing done Nov 22; go-live, credit packs and public beta open. Free, Indie, Studio only |
| M6 | F12 Business: SSO, audit log, self-host, replay 30d, contract quota | Audit log built; rest todo. Business plan hidden until here |

---

## Suggested next sprint

1. ~~Fase A brief (D-01 sampai D-06, D-22)~~ done Nov 19.
2. ~~D-07 Pricing P1~~ done Nov 19.
3. ~~D-08, D-09 Pricing P2~~ done Nov 19.
4. ~~D-20, D-21, Fase C multi-repo, SDK mobile~~ done.
5. SECURITY: verifikasi signature `/webhooks/jira` + `/webhooks/linear`, dan issue canceled jangan dianggap fixed.
6. Enrich Sentry v1 (E-0…E-5, [spec](./Spec%20Enrich%20Sentry.md)).
7. ~~GitHub Issues auto-close~~ done 2 Des (#87).
8. Mulai **M0** interview builder (sekalian validasi batas repo).

---

## User story checklist

| Status | Stories |
| --- | --- |
| Done (wired) | US-01…US-11, US-15…US-26, US-29…US-35, US-37, US-39, US-40 |
| Partial | US-36 (stub runner, no label rules), US-38 (credit balance only, no purchase), US-44 (billing coded, not live yet) |
| Not started | US-12…US-14, US-27, US-28 (mobile) |
| M6 · Business (hidden until then) | US-41 (SSO), US-43 (self-host) not started; US-42 (audit log) built but hidden |
| Multi-repo | US-45…US-55, US-59 done (merged Nov 20). US-56…US-58 nunggu runner Auto PR beneran (M4) |
| Done (Pricing update) | US-60…US-69 (lihat tabel PRD Update Pricing di atas) |
| Waiting on decision | US-65, US-66 (badge), US-67 (seat Indie) |

Detail mapping stays in [Closeloop User Stories dan Screens](./Closeloop%20User%20Stories%20dan%20Screens.md).

---

*Update this board when a feature moves to Wired / Done or a PRD checkbox lands.*
