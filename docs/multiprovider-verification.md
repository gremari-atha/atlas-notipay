# Verifikasi perubahan integrasi dan sesi provider

> **Arsip sebelum penghapusan 2026-12-08:** referensi ShopeePay dan perintah suite
> yang dihapus di bawah bukan dukungan aktif. Status terbaru ada pada
> [ADR 0004](adr/0004-gopay-satu-satunya-provider.md) dan [sesi GoPay](provider-sessions.md).

Tanggal pencatatan: 2026-12-05. Hasil berikut **bukan** verifikasi provider live.
Seluruh kredensial tes disposable/sintetis. Browser automation hanya menguji
aplikasi Atlas lokal, tidak menjalankan portal provider.

## Diagnosis OTP GoPay, 2026-12-08

Pemilik menunda ShopeePay dan melaporkan belum menerima OTP GoPay dari Atlas.
Metadata SQL lokal satu attempt `awaiting_challenge`, failure kosong, attempts=0;
tidak menampilkan nomor/token atau mengubah row. Pemilik kemudian mengonfirmasi
nomor GoPay Merchant berhasil login portal GoFood Merchant dengan OTP SMS. Itu
melemahkan dugaan akun tidak bisa mengakses portal, bukan bukti login Atlas.

Perbandingan source pinned dan sembilan GET asset publik menemukan payload
phone login sama, tag build Atlas lama. Tidak ditemukan request SMS kedua pada
jalur phone yang dibaca. Tag diselaraskan ke `v3.131.0`; Origin/Referer/bahasa
auth mengikuti konteks YURIPAY. Tanpa shared fingerprint/model/UA atau cookie
browser. [Ledger/batas bukti](../research-docs/gofood-otp-public-assets.md).

`go test ./internal/providersession -run '^TestGoPayOTPRequestPortalContext$'
-count=1` **merah** pada empat header sebelum penyesuaian, kemudian hijau. Ini
mendeteksi drift request, **bukan mereproduksi delivery SMS live**. Internal race
**293 tes lulus**; HTTP/PostgreSQL `^TestProviderSessionGoPay` **lulus (35,346
detik)** termasuk encrypted/restart/ambiguity dan login → settlement fixture;
vet lulus. Tidak ada perubahan UI/ekstensi atau browser run baru. Tidak ada
request autentikasi asli agen, OTP baru agen, rebuild/restart stack live.
Penyelarasan ini kandidat kompatibilitas, **belum root-cause fix terverifikasi**;
perlu satu uji yang dipilih pemilik, bukan loop permintaan OTP otomatis.

## Tambahan login OTP GoPay

Implementasi lanjutan atas koreksi pemilik: form GoPay memakai nomor dan OTP,
bukan input access/refresh token. `internal/providersession/gopay.go` menangani
request GoID, exchange, identitas akun dan discovery pagination lengkap. Pilihan
merchant/outlet eksplisit memakai scope merchant search; tidak menganggap POP
QRIS identik dengan store feed. Jalur import backend sebelumnya tetap terbaca.

- `go test -race ./internal/... -count=1`: **258 tes lulus** setelah guard
  redirect GoPay dan variasi nomor/challenge. Mencakup wire nested
  OTP, device ID stabil, token pair/expiry, ID akun panjang, multi-page discovery,
  ID duplikat, total berubah, halaman berikut gagal, nomor/field ambigu, rejection
  tersunting dan pemulihan exchange yang hasilnya hilang.
- Tes HTTP/PostgreSQL baru memeriksa start idempotent/throttle, challenge terenkripsi,
  isolasi owner/Admin, restart antar-langkah, scope tidak dipilih otomatis,
  namespace reconnect akun sama, akun berbeda ditolak, exchange concurrent/lost,
  serta login OTP → worker feed → settlement. `go test -race ./tests -run
  '^TestProviderSessionGoPay' -count=1 -timeout=8m` **lulus** (37 detik).
  Pengulangan akhir seluruh sesi + kontrak integrasi (`^TestProviderSession|^TestMidtransContract`,
  race, `-count=1 -timeout=15m`) juga **lulus** (182 detik).
- Browser baru memeriksa label nomor/OTP/pilihan GoPay tanpa input token. Provider
  auth dimock lokal; koneksi synthetic dipersist via backend import hanya untuk
  melanjutkan tes onboarding. Ini bukan bukti wire OTP backend lewat browser;
  wire/persistence/restart OTP diuji Go dengan HTTP provider fixture. Browser
  terfokus provider/Merchant/Kredit: **4 lulus sebelum restart, 4 sesudah restart,
  3 retensi lulus**; build aplikasi juga lulus pada harness tersebut.
- Browser penuh tambahan OTP: **86 lulus/1 opt-in skip** sebelum restart;
  **85 lulus/1 gagal/1 opt-in skip** sesudah restart. Kegagalan pada
  `google.spec.ts` (unverified email): browser masih di form fixture Google,
  tidak menemukan alert callback. Tes GoPay OTP lulus pada kedua putaran.
  Pengulangan terfokus Google + provider **lulus 6 tes sebelum restart, 6 sesudah
  restart dan 3 retensi**. Kegagalan Google tidak terulang; belum ada perubahan
  kode Google dan tidak menyimpulkan penyebab atau perbaikan definitif.
  Tahap retensi tidak berjalan pada run penuh
  gagal tersebut, tetapi lulus pada run terfokus provider/Merchant/Kredit di atas.
- `go test -race ./... -count=1 -timeout=45m` tambahan OTP GoPay **seluruh paket
  lulus**, termasuk HTTP/PostgreSQL (1.988 detik), tanpa laporan data race.
  Guard redirect dan variasi nomor/challenge yang ditambahkan setelah kompilasi
  run tersebut tercakup pada internal run akhir 258 tes di atas.
- Typecheck/vet/diff check dan parse/ref lokal OpenAPI lulus. Hasil baseline di
  bawah adalah **sebelum** tambahan OTP GoPay, bukan pengganti regresi tambahan ini.
- Pada implementasi dan pengujian OTP GoPay ini tidak ada akses provider asli,
  OTP asli atau kredensial pengguna dipakai. Diagnosis lokal Shopee berikutnya
  dibatasi sebagaimana dijelaskan di bawah.

### Diagnosis percobaan ShopeePay pemilik

Pemilik kemudian mencoba sendiri lewat Compose lokal dan melaporkan OTP tidak
diterima. Diagnosis agen hanya membaca metadata database dan proyeksi terbatas
di memori atas sesi terenkripsi; nomor/password/cookie/token tidak dicetak.
Dua percobaan berada di `awaiting_challenge`, kanal 3, tanpa failure; bentuk token
`24|76|16|2|1` cocok degraded upstream. Guard yang hanya memisah titik gagal
mendeteksinya. Tes `TestShopeeDegradedRiskTokenStopsBeforeSendingOTP` diperluas
ke bentuk pipe dan **gagal sebelum perbaikan**: alur mencapai `send_otp` dan
menunggu challenge. Perbaikan mendukung pipe dan titik; internal race terbaru
**260 tes lulus**, vet/diff check lulus. Ini bukan klaim OTP
berhasil terkirim; mekanisme konteks perangkat sah tetap blocker. Agen tidak
mengirim request provider baru atau mengulang OTP, dan tidak mengubah row live.

## Tambahan tahap perangkat browser pemilik (sesudah diagnosis)

### Diagnosis redirect SSO, 2026-12-07

Pemilik kemudian melaporkan `account_sso · unsafe_redirect · HTTP 302`. Dalam
implementasi saat itu, tahap ini baru dicapai setelah respons verifikasi OTP,
autentikasi akun, nonce/user ID dan cookie client lolos validasi lokal. Itu bukan
bukti token merchant atau discovery berhasil. Raw `Location` tidak disimpan,
sehingga tujuan live tidak dapat dipulihkan dan penyebab pastinya belum diketahui.

Satu GET publik tanpa cookie/kredensial ke
`https://partner.shopee.co.id/account/login/auth` menghasilkan HTTP 500; request
tanpa sesi ini **tidak** mereproduksi rantai SSO akun. Tidak ada request
autentikasi akun/OTP/replay sesi asli, atau perubahan stack/row live oleh agen.
Referensi MerchantID mengikuti GET redirect, tetapi perilaku itu tidak membenarkan
melonggarkan allowlist Atlas secara umum.

Fixture `go test ./internal/providersession -run '^TestShopeeSSORedirectDiagnostic$'
-count=1` awalnya gagal karena detail redirect hilang. Fixture mereproduksi
klasifikasi tahap/302, **bukan** nilai Location live yang belum diketahui.
Ditambahkan diagnosis label tetap reason/host/route/hop, tanpa raw URL, pesan,
query, fragment, userinfo, atau path/host tak dikenal. Guard tujuan tetap ketat;
redirect ditolak sebelum diikuti, OTP tetap terminal. Callback yang sudah
diizinkan dan batas delapan hop diuji, begitu pula penyaringan detail tak dikenal.

Internal race **292 tes lulus**, tes HTTP/PostgreSQL discovery dan redirect
terenkripsi/GET ulang/crash/no-replay **lulus (20,157 detik)**, vet/typecheck lulus.
Browser terfokus **1 lulus sebelum restart, 1 setelah restart, 3 outage lulus**,
termasuk baris label redirect baru dan tombol OTP tidak tersedia setelah gagal.
Ini peningkatan diagnosis saja; login live belum diperbaiki/terverifikasi. Masih
perlu nilai diagnosis redirect dari satu percobaan baru yang dipilih pemilik,
bukan pengulangan otomatis atau klaim akar masalah sudah ditemukan.

### Laporan OTP dan diagnosis tahap, 2026-12-07

Pemilik melaporkan OTP asli berhasil diterima setelah memakai penghubung, namun
input OTP di Atlas berakhir `recovery_required`. Baca SQL lokal (tanpa mengubah
data atau request provider) menemukan dua attempt `failed/recovery_required`,
masing-masing satu langkah. Kode saat itu membuang penyebab/tahap saat membungkus
kegagalan; tidak mungkin memastikan apakah verifikasi, pertukaran sesi, SSO,
atau discovery yang gagal dari row tersebut. Tidak mengklaim OTP sudah diterima
endpoint verifikasi hanya karena pesan sampai ke pengguna.

Fixture `TestShopeeRecoveryRequiredPreservesSafeFailureStage` awalnya **gagal**
pada tujuh skenario karena tahap/sebab tidak tersedia. Kini diagnosis terminal
allowlisted dipertahankan pada sesi lama terenkripsi dan diproyeksikan ke UI;
tanpa body/provider message/URL atau kredensial parsial sesudah verifikasi.
Crash/attempt lama tetap tanpa detail. Retry guard tidak diubah. Internal race
**281 tes lulus**, tes HTTP/PostgreSQL consumed-OTP/discovery lulus, vet/typecheck
lulus. Browser terfokus provider **1 lulus sebelum restart, 1 setelah restart,
3 outage lulus**, termasuk tampilan baris diagnosis aman. Crash dengan lease
habis tidak menampilkan detail lama seolah-olah berasal dari request yang ambigu.
Ini perbaikan observabilitas, **belum perbaikan penyebab login live**. Agen tidak
mengirim request provider baru atau mengubah row live; stack pengguna tidak
direbuild/direstart oleh agen.

### Hasil implementasi awal penghubung, 2026-12-05

Pemilik menyetujui tahap perangkat memakai browser sendiri, tanpa automation;
ADR 0003 mencatat perubahan terbatas terhadap HTTP-only ADR 0002. Penghubung
lokal dan UI/API kini memiliki handoff report fresh sekali pakai. Ini **belum
membuktikan** report diterima issuer Shopee atau OTP terkirim.

- `go test -race ./internal/... -count=1`: **272 tes lulus** setelah penambahan
  validasi freshness/UA/report dan wire report; regresi backend memulai red
  (UA browser tidak dipakai dan input tak valid mencapai network) sebelum fix.
- `go test -race ./tests -run '^TestShopeeOwnerDeviceContextHTTPBoundsIdempotencyAndRecovery$' -count=1 -timeout=5m`:
  **lulus (27,281 detik)** pada HTTP/PostgreSQL disposable, seluruh provider
  fixture; report >16 KiB, retry key sama hanya satu OTP, report basi berhenti,
  dan batas OTP tetap 16 KiB.
- Regresi akhir `go test -race ./tests -run '^(TestProviderSession|TestShopeeOwnerDeviceContextHTTPBoundsIdempotencyAndRecovery)' -count=1 -timeout=10m`
  **lulus (112,461 detik)**. Tambahan batas report 256 KiB/start 384 KiB kemudian
  lulus pada pengulangan tes HTTP perangkat tersendiri. Tidak menjalankan ulang
  seluruh suite HTTP aplikasi pada tahap browser ini.
- Delapan tes Node penghubung **lulus**: allowlist endpoint/tab/initiator/frame,
  report malformed/oversize, completion, worker restart, pinned-document delivery,
  sender isolation, TTL/cancel/error, dan handoff sekali pakai.
- `node web/scripts/test-shopee-device-extension.mjs`: **lulus**, ekstensi
  Chromium nyata + requestBody capture pada endpoint **loopback pengganti khusus
  salinan uji** + handoff isolated-world/DOM, wrong-origin/replay ditolak. Tidak
  membuka portal asli atau menguji SDK provider/izin toolbar activeTab end-to-end.
- `node web/scripts/test-stack.mjs --grep 'Shopee and GoPay OTP'`: **1 lulus
  sebelum restart, 1 sesudah restart, 3 outage lulus**; build/typecheck lulus.
  UI menerima event report sintetis, nonce salah/basi/replay ditolak; GoPay tetap
  nomor/OTP. Ini bukan capture report dari portal atau OTP backend asli.
- Vet/diff check/typecheck lulus. Tidak ada nomor/password/OTP/report asli,
  request baru provider atau perubahan stack live pengguna pada implementasi ini.
  Hanya stack fixture disposable dinyalakan dan dibersihkan. Distribusi produksi,
  penerimaan report lintas browser/backend, OTP/login/refresh tetap perlu uji
  manual berizin; [runbook](shopee-device-bridge.md).

## Baseline multiprovider sebelum tambahan OTP GoPay

- `go test -race ./... -count=1 -timeout=45m`: **seluruh paket lulus**, termasuk
  tes HTTP/PostgreSQL (1.706 detik). Tidak ada laporan data race. Run ini mencakup
  perbaikan restriction, pemulihan OTP/crash dan guard persist akhir. Tes tambahan
  identitas perangkat setelah kompilasi run ini juga lulus pada run internal berikut.
- `go test -race ./internal/... -count=1`: **234 tes lulus** setelah pengetatan parsing
  GoPay dan cookie scope. Mencakup serializer lifecycle, adapter feed, auth HTTP,
  OTP → merchant → outlet, restartable cookie jar, remint tanpa OTP, logout,
  account mismatch, CAPTCHA, token perangkat degraded, redirect/cookie isolation,
  refresh GoPay, identitas perangkat persisten, pagination dan kandidat parsial.
- `go test -race ./tests -run
  '^TestProviderSession|^TestMidtransContract|^TestAccountRestrictionDashboardKeyPurchaseAndRetryMatrix$'
  -count=1 -timeout=12m`: **lulus** (113 detik), termasuk guard akhir dan Kredit
  GoPay. Setelah pengetatan pemulihan OTP/crash, `go test -race ./tests -run
  '^TestProviderSession' -count=1 -timeout=12m` juga lulus. PostgreSQL disposable.
- Tes database baru memeriksa auth sebelum onboarding, isolasi owner/Admin,
  idempotent start, TTL/pembersihan secret, single-flight/CAS, pasangan token
  atomik, penolakan refresh loop, serta hasil refresh stale. Worker baru diuji
  refresh → stop claim lama → polling baru → settlement untuk kedua provider.
- HTTP transaksi raw (tanpa helper envelope) menguji create/retry/order lookup,
  konflik order, legacy intent lokal, waktu konfirmasi konsisten pada GET/list/
  retry/event. Tes lama lifecycle memakai proyeksi fixture setelah memverifikasi
  wire baru; ini tidak menambah mode kompatibilitas pada aplikasi.
- Browser penuh terbaru (`node web/scripts/test-stack.mjs`): **86 lulus,
  1 skipped sebelum restart; 86 lulus, 1 skipped sesudah restart; 3 tes retensi
  lulus**. Ini mencakup pemulihan password yang sempat gagal pada iterasi lama.
  `provider-session.spec.ts` lulus sebelum/sesudah restart, termasuk pemulihan
  OTP ambigu tanpa tombol resend, OTP/scope UI fixture dan import GoPay sampai
  Merchant via HTTP/database nyata. Satu skip adalah skenario pengambilan bukti
  visual workspace Admin yang bersifat opt-in, bukan kegagalan flow sesi pembayaran.
- `npm run typecheck`, `npm run build`, `go vet ./...`, `git diff --check` lulus.
  YAML OpenAPI dapat diparse dan semua `$ref` lokal resolve; ini bukan validasi
  semantik seluruh schema terhadap setiap respons.

## Temuan dan perbaikan

- Cookie `Domain=co.id` awalnya lolos karena suffix adapter hanya mengenali
  akhiran `.co.id`, bukan `co.id` persis. Regression test kini menolak cookie
  tersebut serta secret header lintas origin; redirect dibatasi pasangan host/path.
- Tahap UI selesai sempat berukuran nol akibat nested size containment pada
  field group. Group auth tidak memakai container query; override layout lokal
  memperbaikinya tanpa mengganti komponen UI pengguna yang sudah diedit.
- Refresh sukses yang langsung ditolak lagi sempat dapat mengulang tanpa batas.
  Marker persisten `refresh_pending_validation` kini memerlukan feed lengkap
  berhasil sebelum refresh berikutnya diizinkan.
- Waktu sukses awal hanya diisi GET detail. Proyeksi migrasi 028 mengambil event
  sukses durable untuk GET/list/retry; event lama tidak ditulis ulang.
- OTP yang sudah dikonsumsi sempat tetap dapat dikirim ulang bila discovery
  berikutnya gagal. Tes reproduksi gagal sebagai `awaiting_challenge` sesudah
  HTTP 503; perbaikan lulus dengan `failed/recovery_required`, tanpa request OTP
  kedua. Marker `verifying_challenge` mencegah replay setelah crash/lease expiry.
  Sesi Pengguna/Admin dicabut juga diuji menolak penyimpanan credential akhir.
- Tes webhook lama menyalakan worker produksi dengan pembayaran fixture aktif.
  Ini **berpotensi** menghubungi provider dengan token palsu pada run sebelum
  perbaikan; tidak dapat dibuktikan apakah request mencapai provider. Tidak ada
  akses asli/credential pengguna dipakai. Fixture kini difinalkan melalui clock
  terkontrol sebelum worker produksi mulai; subprocess Go diberi HTTP(S) proxy
  loopback mati untuk mencegah egress tak sengaja. Tidak ada endpoint override
  provider dalam konfigurasi produksi.

## Belum selesai / tidak diklaim

- Run penuh non-race yang dikompilasi sebelum koreksi fixture restriction selesai
  (1.935 detik): hanya `TestAccountRestrictionDashboardKeyPurchaseAndRetryMatrix`
  gagal karena dua key memakai `order_id` sama, sehingga konflik 409 mendahului
  pemeriksaan blokir 403. Fixture sekarang memakai order berbeda untuk intent
  baru; pengulangan terfokus race sudah lulus (113 detik di atas). Tidak ada
  kegagalan lain pada run penuh tersebut. Run penuh **race terbaru sudah lulus**
  bersama browser penuh; kegagalan lama bukan hasil kode terbaru.
- Inspeksi publik berizin 2026-12-05 melakukan delapan GET portal/aset resmi
  tanpa eksekusi JavaScript, login, OTP, atau telemetry POST. SDK yang diinspeksi
  bergantung browser/native; generator perangkat sah HTTP-only belum ditemukan.
  [Bukti primer, URL dan hash](../research-docs/shopee-device-context-public-assets.md).
- Login/OTP delivery/refresh ShopeePay asli belum berhasil diverifikasi. Empty/degraded device
  context dapat menghambat OTP; tidak mengadopsi telemetry orang lain. Perlu
  pengujian penghubung perangkat pemilik terhadap provider asli sebelum klaim
  tersedia; handoff browser lokal kini ada tetapi penerimaan issuer belum terbukti.
- Belum ada validasi wire atau pembayaran **GoPay Merchant satu outlet**. Host
  GoBiz pada source tidak membuktikan kompatibilitas target.
- Belum ada pembayaran baru, transfer atau perubahan environment live oleh agen.
  Izin baru + pemilik standby wajib sebelum kontak provider asli; rahasia tidak
  diminta lewat chat/tiket. Lihat [runbook](provider-sessions.md).
