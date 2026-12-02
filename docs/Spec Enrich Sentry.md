# Spec: Enrich laporan user pakai data Sentry

2 Des 2026 · status: **draft**, gating & scope v1 udah diputusin, sisa 1 pertanyaan · keputusan dasar: "enrich, bukan ingest" (lihat `Ingest Error Sentry dkk vs Pesaing.md`)

Dicek di kode lokal (`dev` @531c275). Yang gua tandai **[not sure]** belum gua verifikasi.

## 1. Masalah

Sekarang integrasi Sentry cuma nyimpen `org` + `project` slug, lalu tiket nampilin link "Open related Sentry event" kalau report punya `context.sentry_event_id`. Gak ada data yang ditarik. Agent yang manggil `get_feedback_context` cuma dapet event ID mentah, gak dapet stack trace.

Dua celah yang gua temuin di kode:

1. **Cuma widget web yang ngisi `sentry_event_id`** (`packages/widget/src/index.tsx:270-279`, ambil `Sentry.lastEventId()`). SDK Android, iOS, Flutter **gak** nangkep apa-apa soal Sentry, dan gak punya API buat nambah context custom (`context` cuma `deviceContext()`). Padahal target kita tim mobile.
2. `lastEventId` cuma ada kalau ada error yang ke-capture di sesi itu. Laporan "tombol gak jalan" tanpa exception gak bakal punya event ID.

Artinya: kalau enrich cuma pakai event ID, buat user mobile hasilnya **nol**. Spec ini harus punya jalur kedua: cocokin pakai **user ID + waktu**.

## 2. Tujuan

Waktu laporan user masuk dan project udah connect Sentry:

- Tiket nampilin error Sentry yang paling mungkin terkait: judul error, file/fungsi, jumlah event, **jumlah user terdampak**, release pertama muncul, link.
- `get_feedback_context` di MCP ngasih agent stack trace (frame in-app) + breadcrumb singkat, biar agent gak perlu Sentry MCP terpisah.
- Kalau beberapa tiket nyambung ke issue Sentry yang sama, kelihatan ("2 laporan lain nyambung ke error ini").

## 3. Bukan tujuan (v1)

- Bikin tiket dari error Sentry (ingest). Udah diputusin enggak.
- Nulis balik ke Sentry (note/link di issue Sentry). Fase berikutnya kalau ada yang minta.
- OAuth "public integration" Sentry. v1 pakai token.
- Crashlytics. Terpisah.
- Auto-fix / PR.

## 4. Alur

```
Report masuk (widget / SDK)
   │
   ▼
Ticket dibuat seperti biasa (gak ditahan)
   │
   ▼  job async: sentry_enrich(report_id)
Project punya Sentry + token valid?  ── tidak ──▶ selesai (perilaku sekarang)
   │ ya
   ├─ ada context.sentry_event_id ──▶ Match A: by event ID (pasti)
   │
   └─ gak ada, tapi report punya user_id ──▶ Match B: cari issue Sentry
          dengan user.id = <user_id>, last seen dalam −10 mnt s/d +2 mnt
          dari waktu report. Ambil maksimal 3, urut terbaru.
   │
   ▼
Simpan snapshot ke ticket_sentry_links
   │
   ▼
Gak ketemu? retry di +1 mnt, +5 mnt, +30 mnt (event Sentry bisa telat diproses), lalu berhenti
```

Kenapa retry: widget ngirim event ID secepat error terjadi, tapi Sentry butuh beberapa detik sampai menit buat proses event **[not sure berapa lama tepatnya; retry 3x itu tebakan aman]**.

Match B butuh user ID yang sama di Saidloop (`identify(userId)`) dan di Sentry (`Sentry.setUser({id})`). Aturan privasi kita sendiri udah "cuma user id ke Sentry", jadi ini nyambung. Kalau dev pakai ID beda di dua tempat, Match B gak ketemu apa-apa. Itu harus ditulis di docs setup.

## 5. API Sentry yang dipakai

Base URL dari config (default `https://sentry.io`, EU `https://de.sentry.io`, self-hosted bebas).

| Kebutuhan | Endpoint | Catatan |
| --- | --- | --- |
| Validasi token | `GET /api/0/organizations/{org}/` | Dipanggil waktu save di Integrations |
| Event ID → issue | `GET /api/0/organizations/{org}/eventids/{event_id}/` | Balikin project + group (issue) ID. Gak perlu project slug |
| Detail issue | `GET /api/0/organizations/{org}/issues/{issue_id}/` | title, culprit, level, count, userCount, firstSeen, lastSeen, firstRelease, permalink, shortId |
| Stack trace | `GET /api/0/organizations/{org}/issues/{issue_id}/events/latest/` (Match B) atau event spesifik (Match A) | Ambil frame `inApp` saja |
| Cari by user + waktu | `GET /api/0/organizations/{org}/issues/?query=user.id:"X"&start=..&end=..&project=..` | **[not sure]** apakah filter `start/end` di endpoint issues cukup presisi buat jendela 12 menit, dan apakah plan Sentry gratisan dibatasi. Harus dites di org `xerv-project` dulu |

Token: **Internal Integration** di Sentry (Settings → Developer Settings → Custom Integrations), scope read-only: `org:read`, `project:read`, `event:read`. Lebih bagus dari user token karena gak ikut orangnya kalau dia keluar dari org. Disimpan di `integrations.config.token`, otomatis kena enkripsi `enc:v2` dan di-redact, karena `token` udah ada di `integrationSecretFields` (`application/crypto.go`).

Rate limit: satu report = maksimal ~4 request ke Sentry. Wajar. Kalau dapet 429, ikut header `Retry-After`, masuk jadwal retry yang sama.

## 6. Data

Migration baru `030_ticket_sentry_links.sql`:

```sql
CREATE TABLE ticket_sentry_links (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  ticket_id UUID NOT NULL REFERENCES tickets(id) ON DELETE CASCADE,
  report_id UUID REFERENCES ticket_reports(id) ON DELETE SET NULL,  -- [not sure] nama tabel report, cek saat implementasi
  project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  sentry_issue_id TEXT NOT NULL,
  sentry_short_id TEXT,          -- "SAIDLOOP-WEB-2"
  title TEXT, culprit TEXT, level TEXT,
  event_count BIGINT, user_count BIGINT,
  first_seen TIMESTAMPTZ, last_seen TIMESTAMPTZ,
  first_release TEXT,
  permalink TEXT,
  frames JSONB,                  -- max 20 frame in-app: filename, function, lineno, context_line
  breadcrumbs JSONB,             -- max 10: category, message, level, timestamp (tanpa data)
  match_method TEXT NOT NULL CHECK (match_method IN ('event_id','user_time')),
  fetched_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (ticket_id, sentry_issue_id)
);
CREATE INDEX ON ticket_sentry_links (project_id, sentry_issue_id);
```

Status job (retry ke berapa, kapan coba lagi) pakai mekanisme job yang udah ada di backend **[not sure ada queue/worker generik atau perlu tabel kecil `sentry_enrich_jobs`; cek pas implementasi]**.

Refresh angka: `event_count`/`user_count` basi seiring waktu. Refresh saat tiket dibuka atau di-fetch lewat MCP kalau `fetched_at` > 1 jam. Gak ada cron.

Privasi: **gak** simpan `vars` dari frame, `data` dari breadcrumb, request body, atau tag `user.email`/`user.ip`. Cuma apa yang perlu buat debugging.

## 7. MCP

`get_feedback_context` (`interfaces/http/mcp.go:205`) nambah field:

```json
"sentry": [
  {
    "short_id": "SAIDLOOP-WEB-2",
    "title": "TypeError: Cannot read properties of undefined (reading 'total')",
    "culprit": "checkout/CartTotal.tsx in render",
    "match": "event_id",
    "events": 412, "users": 230,
    "first_seen": "2026-11-28T09:12:00Z", "first_release": "web@1.4.0",
    "permalink": "https://xerv-project.sentry.io/issues/123/",
    "frames": [ { "file": "src/checkout/CartTotal.tsx", "function": "render", "line": 41, "code": "const t = cart.total.amount" } ],
    "breadcrumbs": [ { "category": "navigation", "message": "/cart -> /checkout" } ]
  }
]
```

Kalau match-nya `user_time`, kasih juga `"note": "probable match: same user, 2 min before report"` biar agent gak nganggep itu pasti.

`list_open_feedback`: tambah `sentry_users` (angka terbesar dari link) biar agent bisa prioritasin. Murah, satu join.

## 8. UI

- **Integrations → Sentry modal:** field baru *Auth token* (password, redacted setelah disimpan), *Region* (US / EU / custom URL). Tombol save manggil validasi; kalau gagal, tampilkan error dari Sentry. Org/project slug tetap. Teks jelasin cara bikin Internal Integration + scope, dan bahwa `user.id` harus sama di Saidloop dan Sentry.
- **Report detail → tab Sentry** (`ReportDetail.tsx:602`): ganti link polos jadi kartu: judul error, culprit, "412 event · 230 user · pertama di web@1.4.0", label "Cocok by event ID" atau "Kemungkinan cocok: user sama, 2 menit sebelum lapor", top 5 frame, link ke Sentry. Kalau ada tiket lain yang nyambung ke issue yang sama: "2 laporan lain nyambung ke error ini" + link.
- **Sidebar kanan** (`ReportDetail.tsx:774`): subtitle jadi "230 user terdampak".
- **Inbox:** badge kecil "Sentry · 230" di baris tiket. Sort by user terdampak: v1.1, jangan sekarang.
- Kalau token belum diisi: perilaku lama (link aja) + ajakan "Tambah token buat nampilin stack trace".

Desain belum ada di `closeloop.pen`. Perlu frame baru untuk kartu Sentry sebelum coding (sesuai aturan kode ikut desain).

## 9. Gating

**DIPUTUSIN 2 Des 2026: Free di semua plan**, sama kayak integrasi Sentry sekarang (`entitlements.go:126`). Gak ada perubahan entitlement.

## 10. Rencana kerja

| # | Kerjaan | Perkiraan |
| --- | --- | --- |
| 0 | Cek data prod: berapa % report yang punya `sentry_event_id` dan berapa % punya `user_id`. Tes endpoint §5 (terutama search user+waktu) pakai token read-only di org `xerv-project` | 0,5 hari |
| 1 | Sentry client Go (4 endpoint, base URL, 429) + validasi token di save integration | 0,5–1 hari |
| 2 | Migration + job enrich + retry + refresh basi | 1 hari |
| 3 | MCP `get_feedback_context` + `list_open_feedback` | 0,5 hari |
| 4 | Frame desain di `.pen` + UI modal, kartu tab Sentry, badge inbox | 1 hari |
| 5 | Test + e2e | 0,5 hari |
| | **Total** | **~4–4,5 hari** (tebakan, belum lihat semua kode backend yang kena) |

Fase 2 (belum masuk estimasi): API `Saidloop.setContext(key, value)` di 4 SDK mobile biar dev bisa kirim `Sentry.lastEventId` sendiri. Itu nambah Match A buat mobile, tapi butuh rilis ulang SDK Android/iOS/Flutter.

## 11. Risiko

- **Match B salah cocok.** User yang sama bisa kena 2 error beda di jendela 12 menit. Mitigasi: label "kemungkinan", tampil maksimal 3, dan agent dikasih tahu lewat `note`. Kalau di tes langkah 0 hasilnya kebanyakan salah, Match B dimatiin dan v1 cuma web (event ID).
- **Banyak user gak set `user.id` di Sentry.** Match B gak jalan buat mereka. Harus jelas di setup.
- **Token bocor.** Read-only scope + enkripsi yang udah ada. Tetap, ini token pertama yang bisa baca data error customer; jangan pernah log responsnya mentah.
- **Ini nambah integrasi baru sebelum webhook Jira/Linear diamankan.** Gua tetap saranin fix webhook dulu.

## 12. Pertanyaan terbuka

1. ~~Gating~~ → Free (diputusin 2 Des).
2. ~~Match B ikut v1?~~ → Ya, v1 komplit: Match A + Match B (diputusin 2 Des).
3. Fase 2 SDK `setContext`: kapan? (masih terbuka)

Skor spec ini: **7/10**. Kurang 3 karena Match B belum dites ke API Sentry beneran dan persentase report yang punya event ID/user ID belum diukur. Langkah 0 yang ngejawab dua-duanya.
