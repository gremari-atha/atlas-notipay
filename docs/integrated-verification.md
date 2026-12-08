# Verifikasi terpadu dan kapasitas — tiket 28

> **Catatan historis:** sejak 2026-12-08 suite khusus ShopeePay dihapus.
> Hasil berikut bukan hasil source terbaru. Fixture kini memakai sesi GoPay;
> lihat [ADR 0004](adr/0004-gopay-satu-satunya-provider.md).

**Hasil akhir otomatis: lulus** backend/race, browser initial 78 tes, sesudah
restart 78 tes, dan outage 3 tes. Capture visual Admin opt-in tidak dijalankan
(satu skip per tahap browser). **Bukan** verifikasi live/produksi menyeluruh:
Resend inbox dan domain/TLS deployment masih blocker manusia. Rekonsiliasi 1.000
pembayaran lulus pada 1/10/100 koneksi, tetapi cadence 100 koneksi sekitar
**44 detik**, bukan target 10 detik.

## Ruang lingkup dan reproduksi

Dependensi 01–27 dan revisi 29–32 sudah diimplementasikan sebelum verifikasi ini.
Status triage `ready-for-agent` pada tiket lama bukan penanda belum diimplementasikan;
lihat checklist, komentar implementasi, dan commit masing-masing.

Tiga seam disetujui pengguna: browser/HTTP lewat Caddy, HTTP/worker produksi dengan
PostgreSQL nyata serta transport eksternal terkontrol, dan beban HTTP pada stack
Compose yang sama. Tidak ada akses `.env.local`, pembayaran nyata baru, Redis,
broker, atau database tambahan.

```sh
make check
go test -race ./tests -run '^TestIntegratedBatchGrantAndConcurrentSettlementReconcileAfterRestart$' -count=1 -timeout=5m
node --test tests/capacity/provider.test.mjs
make test GO_TEST_TIMEOUT=90m
make test-capacity
```

`make test` mencakup vet, TypeScript, fixture kapasitas, seluruh Go/race, dan browser
melalui Caddy sebelum/sesudah restart PostgreSQL/API/worker/web serta outage nyata.
Browser memakai locator revisi 29–32 dan Chromium; ini bukan bukti perangkat fisik
atau semua browser. Build produksi frontend juga dijalankan oleh Compose.

`make test-capacity` membuat project/volume Compose **acak dan disposable** lalu
menghapus hanya project itu. Konfigurasi diwariskan melalui whitelist; `.env` tidak
dibaca (`--env-file /dev/null`). Lima service: Caddy, web produksi, API produksi,
PostgreSQL 18, dan worker image **khusus tes** yang menjalankan implementasi worker
produksi dengan adapter HTTP sintetis. Dockerfile produksi tetap tidak memuat
fixture. Transport email/provider dikendalikan host di luar lima service tersebut.
Tidak menggunakan token provider atau QRIS yang dapat dibayar.

### Profil kapasitas

- Masing-masing 1.000 pembayaran aktif, dua Merchant per koneksi, **1 / 10 / 100
  Koneksi provider**, dibagi rata. Pembuatan melalui HTTP, bukan insert SQL.
- Nominal pokok Rp100, tarif default 0,5%, biaya half-up **1 Kredit**. Bonus 1.000
  dikurangi 1.000 biaya menghasilkan saldo **0**; ledger harus berisi 1.001 posting.
- Provider mengembalikan maksimum 30 record per halaman dan halaman terminal
  terpisah; halaman pendek bukan terminal. Sebelum release seluruh record masih
  processing sehingga 1.000 pembayaran tetap aktif selama pengukuran.
- Pada profil 100 koneksi: masing-masing satu cursor tanpa progres, request lambat
  21 detik (melampaui budget pencarian 20 detik), dan penolakan kredensial sintetis
  HTTP 401. **401 ini bukan kontrak Shopee.** Pemulihan memakai release provider dan
  rotasi token akun sama melalui HTTP, bukan membuka status langsung lewat SQL.
- Beban setara **100 halaman pembayaran** polling 10 detik dan **10 tab inbox**
  polling 30 detik, ditambah satu pembaca riwayat 100 item/10 detik. Ini generator
  HTTP mengikuti cadence browser, **bukan 110 proses Chromium**. Sebanyak 900
  transaksi tidak mempunyai browser dan tetap harus berhasil.
- Default steady window 120 detik/profil; `CAPACITY_SECONDS=60..600` mengubahnya.
  `CAPACITY_CONNECTIONS=1,10,100` memilih profil. Setup, rekonsiliasi penuh dan
  recovery tidak dihitung sebagai latency steady API. Timeout API 15 detik;
  recovery maksimal 180 detik bukan SLA produk.
- Request dan waktu mulai setiap pencarian provider dicatat **per koneksi**,
  termasuk halaman/retry. Pool worker (maksimal 4), Go heap, container CPU/memori,
  aktivitas/wait database, ukuran database, serta lag due job disampel setiap
  sekitar 10 detik. Pool API maksimum 10; aktivitas database adalah observasi
  server, bukan pembacaan langsung counter acquire pool API.
- Konkurensi provider/webhook **4**, sama dengan `cmd/notipay` produksi. Default
  historis worker fixture browser adalah 2; kapasitas menimpanya secara eksplisit
  melalui konfigurasi image khusus tes, bukan mengubah proses produksi.
- Sesudah release, baca seluruh halaman hasil/ledger dan detail/event setiap
  pembayaran melalui HTTP: 1.000 success, 1.000 identitas bukti unik dalam namespace
  koneksi, 2.000 event pending/success berversi monoton, snapshot/deadline tetap.
  SQL dipakai hanya untuk **metrik operasional**, bukan assertion efek bisnis.

Laporan JSON default `/tmp/opencode/ticket-28-capacity.json`; override dengan
`CAPACITY_OUTPUT=/path/report.json`. Mode file 0600. Laporan tidak memuat cookie,
token API/provider, body email, atau payment link. Hasil gagal tetap disimpan dan
exit code nonzero; tidak mengubah konkurensi untuk menyembunyikan bottleneck.

## Pemetaan User Stories → tiket dan tes

Rentang di bawah inklusif, mencakup seluruh US 1–132 pada spesifikasi. Nama file
Go relatif terhadap `tests/`; nama browser relatif terhadap `web/tests/`.

| US | Tiket | Backend / kontrak | Browser / deployment |
| --- | --- | --- | --- |
| 1–6 | 01, 29–30 | `http_test.go` | `landing.spec.ts`, `ui.spec.ts`, `navigation.spec.ts` |
| 7–9, 12, 15–16 | 03 | `identity_test.go` | `auth.spec.ts` |
| 10–11 | 05 | `google_test.go`, `identity_test.go` | `google.spec.ts` |
| 13–14, 17 | 06 | `password_reset_test.go` | `password-reset.spec.ts` |
| 18–21 | 04 | `onboarding_test.go` | `dashboard.spec.ts`, `navigation.spec.ts` |
| 22–24, 26–39 | 04, 10–12, 16, 18 | `onboarding_test.go`, `merchant_management_test.go`, `shopeepay_test.go`, `notification_test.go`, `webhook_test.go` | `merchant.spec.ts`, `qris-image.spec.ts`, `notification.spec.ts` |
| 25 | 12 | `onboarding_test.go` (validasi hasil dekode) | `qris-image.spec.ts` (WASM/worker/gambar) |
| 40–47 | 08–09, 24 | `payment_test.go`, `settings_test.go` | `payment.spec.ts`, `admin-settings.spec.ts`, `user-dashboard.spec.ts` |
| 48–50, 61 | 13 | `api_key_test.go` | `api-key.spec.ts` |
| 51–59 | 14 | `integration_payment_test.go` | `payment.spec.ts`, `payment-history.spec.ts` |
| 60 | 15 | `payment_history_test.go` | `payment-history.spec.ts` |
| 62–72 | 08, 14, 29 | `payment_test.go`, `integration_payment_test.go` | `payment.spec.ts` |
| 73–78 | 02, 09–10 | `settlement_test.go`, `shopeepay_test.go`, `internal/shopeepaycontract`, `internal/provider/shopeepay` | `payment.spec.ts` (proyeksi publik) |
| 79–84 | 08–09, 25, 28 | `payment_test.go`, `settlement_test.go`, `dashboard_test.go`, `integrated_verification_test.go` | `dashboard.spec.ts`, `user-dashboard.spec.ts` |
| 85–90 | 19, 23 | `credit_purchase_test.go`, `account_restriction_test.go` | `credit-purchase.spec.ts`, `account-restriction.spec.ts` |
| 91–92 | 22 | `credit_adjustment_test.go` | `credit-adjustment.spec.ts` |
| 93–98 | 16 | `webhook_test.go` | `webhook.spec.ts` |
| 99–101 | 17 | `webhook_recovery_test.go` | `webhook.spec.ts` |
| 102 | 14 | `integration_payment_test.go` | `payment.spec.ts` |
| 103–107 | 18 | `notification_test.go` | `notification.spec.ts` |
| 108 | 26 | `webhook_summary_test.go` | `admin-operations.spec.ts` |
| 109 | 09, 19 | `settlement_test.go`, `credit_purchase_test.go` | `credit-purchase.spec.ts`, `notification.spec.ts` |
| 110 | 20–21 | `admin_credit_grant_test.go`, `admin_credit_batch_test.go` | `admin-credit-grant.spec.ts`, `zz-admin-credit-batch.spec.ts` |
| 111–114 | 07 | `admin_test.go` | `admin.spec.ts`, CLI dari `test-stack.mjs` |
| 115 | 25–26, 31–32 | `dashboard_test.go`, `admin_operations_test.go` | `user-dashboard.spec.ts`, `admin-operations.spec.ts` |
| 116–118 | 23 | `account_restriction_test.go` | `account-restriction.spec.ts` |
| 119 | 24 | `settings_test.go` | `admin-settings.spec.ts` |
| 120 | 19 | `credit_purchase_test.go` | `credit-purchase.spec.ts` |
| 121–124 | 20–21, 28 | `admin_credit_grant_test.go`, `admin_credit_batch_test.go`, `integrated_verification_test.go` | `admin-credit-grant.spec.ts`, `zz-admin-credit-batch.spec.ts` |
| 125–126 | 26, 32 | `admin_operations_test.go`, seluruh mutasi Admin | `admin-operations.spec.ts` |
| 127–128 | 01, 28 | `http_test.go`, `tests/capacity/run.mjs` | `test-stack.mjs`, Caddy/Compose lima service kapasitas |
| 129 | 08–09, 16–17, 21, 28 | crash/restart pada `settlement_test.go`, `webhook_test.go`, `admin_credit_batch_test.go`, `integrated_verification_test.go` | restart stack pada `test-stack.mjs` |
| 130–131 | 09–10, 28 | `settlement_test.go`, `tests/capacity/` | beban HTTP cadence browser lewat Caddy |
| 132 | 02, 10, 27–28 | `retention_test.go`, kontrak provider | `retention.spec.ts`, laporan live terpisah |

### Matriks penerimaan backend pada spesifikasi

| Kriteria | Tes utama |
| --- | --- |
| 1–5 | `identity_test.go`, `google_test.go`, `password_reset_test.go`, `onboarding_test.go`, `admin_test.go` |
| 6–8 | `onboarding_test.go`, `merchant_management_test.go`, `qris-image.spec.ts` |
| 9–11 | `payment_test.go`, `merchant_management_test.go`, `settlement_test.go` |
| 12–14 | `integration_payment_test.go`, `payment_test.go`, `account_restriction_test.go` |
| 15–17 | `settings_test.go`, `settlement_test.go`, `integrated_verification_test.go`, rekonsiliasi kapasitas |
| 18–20 | `credit_purchase_test.go`, `credit_adjustment_test.go`, `account_restriction_test.go` |
| 21–26 | `settlement_test.go`, `shopeepay_test.go` |
| 27–29 | `settlement_test.go`, `payment_test.go`, kapasitas 1/10/100 koneksi |
| 30–31 | `notification_test.go`, `shopeepay_test.go`, fault kapasitas |
| 32–37 | `webhook_test.go`, `webhook_recovery_test.go`, `integration_payment_test.go` |
| 38–39 | `admin_credit_batch_test.go`, `admin_credit_grant_test.go`, `integrated_verification_test.go` |
| 40–41 | `notification_test.go`, `webhook_summary_test.go`, `account_restriction_test.go` |
| 42–43 | `admin_test.go`, tes isolasi pada masing-masing fitur |
| 44 | `retention_test.go`, `retention.spec.ts` |

Interaksi yang sudah mempunyai tes khusus tidak diganti smoke test: freeze saat
settlement/webhook berjalan (`TestAccountRestrictionActivePaymentsPurchasesAndWebhookContinueWhileFrozen`),
rotasi dan konsumsi ulang (`TestMerchantManagementTokenRotationRetriesWithoutClaimingRecoveryOrReusingEvidence`),
URL/secret saat retry (`TestWebhookRepairPreservesInFlightSignatureAndUsesOnlyLatestConfigurationForRetry`),
provider lambat/expiry (`TestSettlementExpiryRaceAndLateResultsNeverReopenFinalStatus`),
replay setelah retensi (`TestRetentionKeepsFinancialHistoryProviderIdentityIdempotencyAndOldEventReplay`).
Tiket ini menambah grant batch bersamaan dengan dua biaya, saldo negatif dan
rekonsiliasi setelah restart. Crash sebelum commit settlement, sebelum/sesudah
posting batch, respons API hilang, dan webhook sesudah receiver menerima tetap
dibuktikan tes khusus. **Delivery eksternal boleh duplikat**, bukan exactly-once.

## Bukti live dan blocker deployment

| Integrasi | Bukti yang tersedia | Yang tidak dinyatakan lulus |
| --- | --- | --- |
| ShopeePay | [Laporan manual pengguna 2026-11-16](shopeepay-testing.md): dua sukses/dua tidak terkonfirmasi, dua debit, dua aplikasi bank/e-wallet, batas waktu dan ID tidak dikonsumsi ulang | Agen tidak mengulangi pembayaran; kapasitas/rate limit provider live dan seluruh kombinasi operasi belum diukur |
| Google | [Laporan manual pengguna 2026-11-14](google-login.md): login → onboarding dan konflik metode password | Seluruh matriks live, callback pada domain/TLS deployment tujuan |
| Resend | Fixture HTTP untuk verifikasi/reset, error, dan retry | **Blocker konkret:** bukti inbox nyata untuk verifikasi dan reset, domain/pengirim terverifikasi dan kredensial deployment belum disediakan untuk tugas ini |
| Domain/TLS | HTTP satu origin Caddy terisolasi; secure-cookie diuji pada seam HTTP HTTPS terkontrol | **Blocker konkret:** origin publik/TLS dan konfigurasi OAuth/Resend deployment tujuan belum diberikan; bukan hasil produksi terverifikasi |

Ketiadaan bukti Resend/domain tujuan tidak membatalkan hasil live terdahulu dan
tidak menuntut pengulangan pendekatan Shopee yang telah diterima dalam ADR 0001.
Namun verifikasi deployment/live menyeluruh **tidak boleh ditandai selesai**.

## Hasil eksekusi

### Kapasitas empat slot produksi — 2026-11-16

[Laporan JSON lengkap, termasuk metrik dan request tiap koneksi](evidence/28/capacity.json).
Pengukuran dilakukan tanpa full suite/build lain berjalan bersamaan. Lingkungan:
Linux `7.2.15-200.fc44.x86_64`, 8 CPU logis, RAM host 16.665.862.144 byte, Go 1.26.5,
Node 24.19.0, Docker 29.9.3; image PostgreSQL 18.6, Caddy 2.11.7, Node frontend
24.19.0. Ini workstation bersama tanpa limit container/cgroup khusus, bukan mesin
produksi terdedikasi atau eksperimen distribusi traffic/dataset historis besar.
Profil dijalankan berurutan pada database disposable yang sama; riwayat profil
sebelumnya tetap ada dan ukuran database bertambah. Tiap profil mempunyai akun,
koneksi, Merchant, dan tepat 1.000 transaksi aktif tersendiri.

| Koneksi / Merchant | Halaman per pencarian sehat | API req/s | API status p50 / p95 | Inbox p95 | Riwayat 100 item p95 | Interval provider sehat p50 / p95 | Settlement setelah release |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 / 2 | 35 | 10,43 | 3,96 / 7,38 ms | 17,85 ms | 58,72 ms | 11,00 / 11,00 dtk | 4,64 dtk |
| 10 / 20 | 5 | 10,43 | 5,84 / 6,98 ms | 13,07 ms | 51,38 ms | 11,00 / 11,01 dtk | 12,32 dtk |
| 100 / 200 | 2 | 10,43 | 5,93 / 7,65 ms | 11,94 ms | 49,67 ms | 43,99 / 44,00 dtk | 46,76 dtk |

Setiap window API tepat **120 detik**: 1.200 request status pembayaran, 40 inbox,
12 riwayat, tanpa error. Beban HTTP merepresentasikan 100 halaman pembayaran dan
10 tab inbox; 900 transaksi per profil tetap tidak mempunyai browser. Semua
halaman provider, termasuk terminal, dihitung: **420 / 640 / 644 request** dan
**12 / 128 / 324 pencarian** pada window provider masing-masing; rate provider
**3,19 / 4,79 / 4,81 req/dtk**. Window provider mencakup startup healthcheck, jadi
bukan 120 detik API. Statistik per koneksi pada JSON adalah bukti utama sharing,
bukan membagi hitungan total dengan jumlah transaksi.

Pada profil 100 koneksi, fault yang disengaja menghasilkan: cursor macet 6 request
dalam 3 pencarian, request lambat 3 pencarian yang berakhir timeout, kredensial
ditolak 1 request tanpa spam percobaan ulang. HTTP mengamati status gangguan,
penolakan pembuatan baru pada kredensial ditolak, dan pemulihan sesudah release/
rotasi token. Transaksi tidak disukseskan dari halaman parsial.

**Rekonsiliasi lulus pada ketiga profil:** masing-masing 1.000 success, 1.000
identitas bukti unik dalam namespace koneksi, 1.000 fee satu Kredit, 1.001 posting
termasuk bonus, saldo dan jumlah delta ledger 0, 2.000 event dengan ID unik dan
versi pending/success 1/2. Semua detail mempertahankan nominal/deadline asli.
Rekonsiliasi detail/event terpisah memerlukan 9,00 / 11,13 / 12,07 detik; waktu
itu **tidak** dimasukkan ke latency settlement.

| Profil koneksi | Max lag job jatuh tempo (steady) | Pool worker acquired tersampel / batas | DB koneksi maksimum tersampel | Ukuran DB akhir steady | Puncak memori API / worker / PostgreSQL |
| --- | --- | --- | --- | --- | --- |
| 1 | 1,58 dtk | 1 / 4 | 8 | 15.210.175 byte | 129,3 / 10,51 / 70,82 MiB |
| 10 | 0,13 dtk | 0 / 4 | 8 | 24.622.783 byte | 132,0 / 10,39 / 82,48 MiB |
| 100 | 33,73 dtk | 0 / 4 | 8 | 32.069.311 byte | 134,9 / 9,63 / 96,10 MiB |

Puncak memori di atas memakai seluruh sampel steady+recovery, **bukan peak RSS
kontinu**. Caddy maksimum 25,92 MiB, web 46,14 MiB. Sampel heap Go worker steady
maksimum 3.305.376 byte; snapshot acquired 0 bukan bukti pool tidak pernah penuh.
Counter kumulatif empty-acquire dan acquisition duration serta CPU tiap container
ada di JSON. Pool API dibatasi 10; counter internal pool API tidak diinstrumentasi.
Recovery profil 100 masih memperlihatkan lag job sampai 33,83 detik. Sampling
sekitar 10 detik dapat melewatkan spike singkat dan statistik tidak membuktikan
ketahanan berjam-jam, banyak Pengguna, atau seluruh 1.000 browser aktif.

**Target cadence tidak tercapai pada profil 100 koneksi.** Saldo/event konsisten
dan API responsif tidak menghapus interval sekitar 44 detik dibanding target 10.
Profil sehat kecil sekitar 11 detik juga menunjukkan pembulatan tick penjadwal,
bukan klaim tepat 10 detik. Hasil awal dua slot browser sekitar 68–69 detik tidak
dipakai sebagai angka produksi; setelah konfigurasi disamakan ke empat slot,
hasil utamanya tetap menunjukkan bottleneck. Ini bukan perbaikan produksi yang
diam-diam mengubah konfigurasi untuk meluluskan tes.

### Suite dan temuan lintas aplikasi

- `make check`: lulus sebelum dan selama implementasi.
- `TestIntegratedBatchGrantAndConcurrentSettlementReconcileAfterRestart` dengan
  race detector: lulus (20,368 detik), contoh independen 1.000 + 200 − 750 − 750 =
  **−300 Kredit**, empat posting, batch sekali dan dua pembayaran tetap success.
- Fixture kapasitas Node: red saat executable belum ada, lalu green; pagination,
  gating success, cursor macet, penolakan, pemulihan dan hitungan tiap koneksi.
- Browser red terarah menemukan teks kebijakan yang masih menyatakan pembayaran
  belum tersedia dan fixture Google yang mencari bonus di dashboard lama. Copy
  kebijakan kini menjelaskan pemrosesan aktual dan penerima data provider/webhook,
  tanpa menambah jaminan hukum/produksi. Tes Google membuka **Lihat riwayat Kredit**
  sebelum memeriksa bonus, bukan menghapus assertion bonus atau menaruh ledger
  panjang kembali di dashboard.
- Browser terarah `landing.spec.ts google.spec.ts ui.spec.ts`: **20/20 lulus**,
  tanpa skip, sesudah dua kegagalan red yang dijelaskan di atas. Mencakup SSR,
  prefix/error API, aset/font same-origin, navigasi akun, Google fixture, tema,
  keyboard, 360/768/1440 px serta Axe A/AA. Build produksi dan TypeScript di image
  Compose lulus. Log lokal `/tmp/opencode/ticket-28-policies-green.log`.
- Full command `make test GO_TEST_TIMEOUT=90m`: vet, TypeScript, fixture Node dan
  **seluruh backend/race lulus**, paket integrasi 1.281,833 detik. Tahap browser
  initial menghasilkan **76 lulus, 2 gagal, 1 skip** (capture visual Admin opt-in),
  sehingga command keseluruhan **gagal**, belum mencapai restart/outage. Dua
  kegagalan adalah locator error login yang menemukan dua alert dan
  Axe kontras tombol Kredit. Log lokal `/tmp/opencode/ticket-28-full-suite.log`.
- Pengulangan kedua skenario asli 3× menghasilkan 6/6 lulus: kegagalannya
  timing-dependent, bukan repro deterministik setiap run. Form kini menunggu
  respons POST terkait dan perubahan field email sebelum berpindah, lalu memeriksa
  respons login 401 dan pesan yang tepat. Audit Kredit menunggu tombol pembelian
  enabled, opacity 1, font serta animasi selesai. Semua assertion validasi dan
  aturan Axe tetap dipertahankan; tidak ada perubahan warna, pengecualian WCAG,
  atau perubahan backend untuk menutupi hasil. Setelah perbaikan, pengulangan
  terarah 3× juga **6/6 lulus** (`ticket-28-regressions-green.log`).
- Pengulangan penuh browser pada `2a7c86c`: **77 lulus, 1 gagal, 1 skip** pada
  initial, sehingga restart/outage belum dijalankan. Dua perbaikan sebelumnya
  lulus; kegagalan berikutnya berasal dari tes refresh sesi yang mengirim focus
  saat tautan SSR sudah terlihat tetapi listener browser belum tentu terpasang.
  Tes asli terarah 5× juga lulus, menegaskan sifat timing-dependent. Commit
  `5097c05` membatasi probe focus sampai request HTTP pertama benar-benar terlihat,
  mempertahankan assertion loading/error/invalid-payload/recovery, dan melepas
  gate dalam `finally`. Pengulangan terarah sesudah perbaikan **5/5 lulus**.
- **Verifikasi browser akhir lulus** pada `5097c05`:
  `make test-browser` menghasilkan **78 lulus + 1 skip** sebelum restart,
  **78 lulus + 1 skip** sesudah PostgreSQL/API/worker/web di-restart dan Caddy
  dipulihkan, lalu **3/3 outage lulus** setelah database benar-benar dimatikan.
  Kedua skip adalah capture visual Admin yang memang opt-in, bukan tes perilaku
  fitur yang dinonaktifkan. Total 159 eksekusi tes lulus. Tarif/expiry yang diubah
  sebelum restart tetap persisten; seluruh perjalanan email/Google fixture,
  onboarding teks/gambar, pembayaran, Kredit, notifikasi dan operasi Admin diulang.
  Log lokal `/tmp/opencode/ticket-28-browser-verified.log`.
- Backend yang sudah lulus tidak diulang karena perbaikan terakhir hanya mengubah
  sinkronisasi tes browser, bukan aplikasi Go. Tidak ada klaim satu command
  gabungan tanpa kegagalan historis.

### Interpretasi kapasitas dan eksperimen perbaikan

Lulus assertion rekonsiliasi berarti hasil bisnis konsisten pada profil itu,
**bukan** target interval 10 detik tercapai atau rate limit Shopee nyata aman.
Latensi diukur end-to-end HTTP lewat Caddy, dengan offset klien tersebar; setup,
drain klien, rekonsiliasi dan settlement dicatat terpisah. Provider memakai window
observasi sendiri dari configure sampai snapshot statistik, termasuk healthcheck
startup; request-rate provider tidak dibagi dengan window API yang berbeda.

`Worker.Run` saat ini menunggu satu `Poll` (maksimal empat klaim) selesai, lalu
menunggu tick satu detik berikutnya. Jadi ketika seluruh koneksi sehat dan cepat,
batas penjadwalan kasarnya sekitar empat koneksi/detik: 100 koneksi membutuhkan
setidaknya sekitar 25 detik per putaran, sebelum HTTP/pagination/settlement. Satu
request lambat dapat menahan barrier satu batch sampai budget 20 detik meskipun
tiga slot lain sudah selesai. Menambah jumlah pembayaran pada koneksi yang sama
tidak menambah klaim, tetapi memperbesar halaman dan kerja pencocokan/commit.

Perbaikan berikut **belum diimplementasikan/diklaim terbukti**: pertahankan empat
slot jaringan independen yang dapat mengambil klaim jatuh tempo berikutnya tanpa
barrier seluruh batch/tick. Tetap batasi pool empat, budget/lease/fence dan backoff;
tidak menambah broker. Eksperimen harus mengulang tiga profil yang sama, lalu
membandingkan distribusi interval per koneksi sehat, lag due job, API p95,
request-rate dan hasil saldo/event. Jangan hanya menaikkan konkurensi sampai
provider terkontrol cepat tetapi mengabaikan kuota provider live. Targetnya
mendekatkan koneksi sehat ke 10 detik tanpa error API atau selisih rekonsiliasi;
tidak menetapkan SLA baru dari estimasi ini.

### Review dua sumbu

- **Standards:** review statis commit `ade64f4` dan perbaikan `d9cc8a0` tidak
  menemukan pelanggaran standar atau smell konkret yang perlu ditindaklanjuti.
- **Spec:** waktu settlement dipisahkan dari rekonsiliasi; timeout pengambilan
  metrik/email dan batas pagination ditambahkan. Semua traversal HTTP sekarang
  membatasi jumlah halaman, menolak siklus cursor, dan memakai deadline absolut
  bersama untuk recovery. Konkurensi fixture kapasitas disamakan ke empat slot
  produksi, tanpa mengubah default dua slot browser. Pemeriksaan ulang tidak
  menyisakan cacat konkret pada perubahan tersebut.
- Dugaan awal review tentang ekor sleep 30 detik ditarik kembali oleh reviewer:
  loop lama sudah membatasi tick sebelum akhir window. Durasi window eksplisit,
  drain terpisah dan jumlah request aktual tetap ditambahkan untuk kejelasan.
- Kedua review dilakukan terpisah oleh sub-agent. Review lanjutan commit
  `4149c77` atas kebijakan publik dan bukti kapasitas menyisakan **0 Standards /
  0 Spec findings**; tabel laporan cocok dengan JSON dan keterbatasan performa
  serta live tetap eksplisit. Review perbaikan sinkronisasi `2a7c86c` dan
  `5097c05` juga tidak menyisakan temuan pada kedua sumbu: assertion perilaku,
  error, pemulihan dan Axe tetap ada. Hasil backend dan browser final dilaporkan
  terpisah di atas tanpa menyembunyikan run yang gagal sebelumnya.
