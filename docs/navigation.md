# Navigasi dan status sesi — tiket 30

## Konteks halaman

- `/`, `/syarat`, `/privasi`: shell marketing. Landing berisi proposisi produk,
  tiga langkah, tarif persisten, dan batas layanan ringkas. Rincian risiko tetap
  tersedia di syarat layanan; tidak ada klaim sertifikasi provider.
- Login, daftar, verifikasi, pemulihan password, dan onboarding: layout terpusat
  dengan identitas Atlas, tema, dan akses Akun untuk Pengguna yang sudah masuk.
  Akun tetap dapat dibuka sebelum onboarding selesai.
- Dashboard Pengguna: sidebar Aktivitas (Ringkasan, Transaksi, Merchant, Kredit),
  Integrasi (Koneksi provider, API key, Kegagalan webhook), dan Akun (Notifikasi, Akun).
  Identitas/metode login dan logout selalu di lokasi yang sama.
  Aksi Buat pembayaran berada di Ringkasan dan Transaksi, menuju URL lama
  `/transaksi/baru`.
- Dashboard Admin: shell terpisah untuk Platform, Kredit, dan Pengaturan.
  Pemeriksaan sesi Admin/otorisasi tiap route tetap memakai backend yang sama;
  tidak menggunakan sesi Pengguna. Detail autentikasi tidak diulang di header.
- `/pay/*`: tetap memakai shell checkout mandiri, termasuk error/loading.
  Tidak ada pembacaan sesi, notifikasi, tarif marketing, atau tautan ke platform.

Sidebar desktop dipakai bersama semua halaman dalam konteksnya. Mobile memakai
Sheet Base UI yang sama pada marketing/Pengguna/Admin: Escape/tombol tutup
mengembalikan fokus ke pemicu; memilih halaman menutup panel dan memindahkan
fokus ke judul tujuan. Menu aktif mengikuti path, termasuk detail transaksi;
filter pencarian tidak menghilangkan penanda aktif. Breadcrumb disediakan shell.
URL lama dan query filter dipertahankan. Mulai tiket 31, anchor lama
`/dashboard#merchant` dan `#kredit` mengarah ke pusat Merchant dan Kredit;
ledger tidak lagi disalin di Ringkasan.

### Pembaruan UX — 4 Desember 2026

- `/kredit` dan `/kredit#isi`: Beli Kredit; `#pembelian`: Riwayat pembelian;
  `#riwayat`: Mutasi Kredit. Hash lama dari Ringkasan tetap diteruskan. Tab tidak
  membuang draf nominal atau intent pembelian yang belum pasti, termasuk reload
  pada akun yang sama. Hash tidak dikenal memakai tab Beli Kredit.
- `/webhook-gagal` tetap URL lama, kini berjudul **Kegagalan webhook**. Halaman ini
  berisi pengiriman gagal final, bukan semua aktivitas integrasi atau gagal bayar.
  Detail pembayaran dapat kembali ke daftar kegagalan dengan filter sumber.
- Filter/cursor Transaksi Pengguna dan daftar investigasi Admin tersimpan di URL;
  Back/reload mengembalikan kontrol sesuai hasil. Operasional Admin memakai prefix
  per kelompok. Tujuan kembali hanya path internal yang diizinkan.
- Merchant memakai `/merchant/baru` dan `/merchant/:id/edit`, bukan editor inline.
  Batal/simpan menjaga pencarian dan mengembalikan fokus ke detail kartu. Detail
  baca-saja memakai dialog; arsip/secret melalui menu kartu. API key baru tetap di area secret
  khusus meskipun form pembuatan ditutup; meninggalkan/reload memberi peringatan
  sebelum pengakuan penyimpanan. Secret tidak dipersistenkan di browser.

Catatan implementasi/bukti terkini: [dashboard kontekstual](dashboard-merchant-contextual.md). Bagian
pengujian tiket 30 di bawah merupakan hasil historis, bukan hasil run UX ini.

## Sesi bukan flag browser

Root `beforeLoad` membaca `/api/v1/auth/me` untuk SSR; navigasi client dan
pemeriksaan saat kembali ke tab memakai endpoint yang sama. Hanya HTTP 401
berarti tamu. Gangguan, pembatasan akses, atau respons tidak valid menghasilkan
keadaan tidak diketahui dengan pemulihan, bukan tombol Masuk/Daftar palsu.
Halaman yang memuat keadaan sesi memakai `private, no-store`.

CTA header dan landing berasal dari satu keadaan:

| Hasil pemeriksaan | Tindakan |
| --- | --- |
| Tamu | Masuk/Daftar |
| Belum verifikasi | Lanjutkan verifikasi → `/verifikasi-email` |
| Belum onboarding | Lanjutkan penyiapan → `/onboarding` |
| Siap memakai akun | Dashboard → `/dashboard` |
| Loading | Memeriksa sesi… |
| Gangguan | Sesi belum dapat diperiksa; Coba periksa sesi |

Landing tetap dapat dibaca dalam semua keadaan. Sesi Admin saja tidak dianggap
sesi Pengguna dan tidak memunculkan CTA Dashboard Pengguna. Halaman login/daftar
mengarahkan sesi Pengguna valid ke `next_path`, termasuk URL dengan error callback
Google lama. Guard dan API Go tetap otoritas akses; shell bukan penggantinya.

Pemeriksaan tab yang sedang berjalan tidak mereset draf form. Respons pemeriksaan
lama tidak boleh mengganti hasil navigasi/pemeriksaan yang lebih baru. Gangguan
pemeriksaan di halaman privat menyembunyikan data sebelumnya dan menawarkan
muat ulang; sesi habis menjalankan ulang guard. Tidak ada login flag di storage.

## Pengujian

Seam disetujui pengguna: browser melalui API/PostgreSQL dan fixture
email/Google/provider nyata yang terkontrol; waktu/jaringan dikontrol hanya untuk
skenario gangguan/loading/expiry. Ini bukan uji Google atau Shopee live.

Suite terarah mencakup SSR tanpa JavaScript dan hydration, login/logout, verifikasi,
onboarding, callback Google, pemulihan password, sesi Admin terpisah, navigasi
mobile/keyboard, deep link, serta isolasi checkout. Snapshot visual dibangun dari
interaksi pada stack nyata, bukan seluruh API dimock. Setiap permukaan bukti
memeriksa overflow dan axe WCAG A/AA.

Perintah verifikasi:

```sh
npm --prefix web run typecheck
npm --prefix web run build
TEST_SINGLE_STAGE=1 TEST_OUTAGE_GREP='session outage|checkout service errors' \
  node web/scripts/test-stack.mjs \
  landing.spec.ts navigation.spec.ts auth.spec.ts google.spec.ts \
  password-reset.spec.ts ui.spec.ts admin.spec.ts admin-settings.spec.ts \
  admin-operations.spec.ts dashboard.spec.ts merchant.spec.ts api-key.spec.ts \
  notification.spec.ts payment.spec.ts payment-history.spec.ts \
  credit-purchase.spec.ts account-restriction.spec.ts
```

Subset diperluas ke halaman yang locator/landmark-nya terdampak pemisahan shell.
Harness menyalakan Go API/PostgreSQL sebagai pendukung browser, bukan menjalankan
suite backend. Sesudah tahap normal, PostgreSQL dihentikan untuk dua skenario
outage terpilih; restart dan pengulangan seluruh aplikasi dilewati.

Hasil normal 2026-11-16: typecheck/build lulus. Run luas terakhir menjalankan
58 skenario: 57 lulus dan satu pengambilan bukti visual gagal karena membaca
transisi tombol sebelum halaman tujuan siap. Setelah memperjelas kesiapan
halaman/transisi, rerun `navigation.spec.ts ui.spec.ts payment.spec.ts`
**26/26 lulus**, mencakup kembali skenario visual tersebut, hover terang/gelap,
fokus mobile, dan seluruh smoke checkout. Dengan demikian seluruh 58 skenario
normal telah lulus pada eksekusi relevannya; bukan klaim satu run luas tanpa gagal.
Log luas: `/tmp/opencode/atlas-30-final-browser-4.log`; rerun:
`/tmp/opencode/atlas-30-visual-outage.log`; build:
`/tmp/opencode/atlas-30-build-verified.log`.

Outage akhir: **2/2 lulus**, ditambah satu smoke pemisahan Admin/deep link
**1/1 lulus**, tanpa skip. Perintah terfokus:

```sh
TEST_SINGLE_STAGE=1 TEST_OUTAGE_GREP='session outage|checkout service errors' \
  node web/scripts/test-stack.mjs navigation.spec.ts \
  --grep 'Admin navigation is separate'
```

Log `/tmp/opencode/atlas-30-outage-final.log`. Outage Admin memakai sesi Admin
fixture sendiri; cookie Pengguna saja memang seharusnya menuju login Admin.

Temuan regresi yang dikunci pengujian: jalur pembuatan pembayaran tetap ditemukan
melalui Transaksi; error workspace tidak menggandakan logout; fokus menu hanya
dipindahkan untuk navigasi yang dimulai dari panel. Tombol primer diuji saat
hover pada tema terang/gelap: opacity hover lama dapat menurunkan kontras di bawah
4,5:1, sehingga sekarang memakai token `primary-hover` solid. Tidak ada pengecualian
atau penonaktifan aturan axe untuk meluluskan bukti visual.
Pengambilan bukti Transaksi Admin menunggu hasil API dan transisi opacity tombol
selesai; memotret tepat ketika tombol keluar dari keadaan disabled bukan bukti
keadaan siap. Panel menu direkam pada viewport, sedangkan halaman direkam penuh.

Full suite backend, restart lintas aplikasi, dan kapasitas tetap milik tiket 28.
Tidak ada kontrak/migrasi/backend yang diubah pada tiket ini.

## Review kode

- **Standards:** dua temuan awal ditutup dengan komposisi Sidebar/Breadcrumb
  shadcn dan satu definisi navigasi untuk shell/notifikasi. Pemeriksaan ulang
  termasuk perubahan terakhir tidak menemukan pelanggaran tersisa.
- **Spec:** review terpisah terhadap tiket 30 dan pemeriksaan ulang perbaikan
  terakhir tidak menemukan kekurangan konkret atau perluasan lingkup.

Review kode tidak menggantikan pengujian browser dan inspeksi bukti visual.

## Bukti visual

Viewport 360 × 900 dan 1440 × 900, tema Atlas terang:

| Permukaan | Mobile | Desktop |
| --- | --- | --- |
| Landing tamu | [gambar](evidence/30/landing-guest-360.png) | [gambar](evidence/30/landing-guest-1440.png) |
| Landing Pengguna | [gambar](evidence/30/landing-user-360.png) | [gambar](evidence/30/landing-user-1440.png) |
| Login | [gambar](evidence/30/login-360.png) | [gambar](evidence/30/login-1440.png) |
| Onboarding | [gambar](evidence/30/onboarding-360.png) | [gambar](evidence/30/onboarding-1440.png) |
| Merchant | [gambar](evidence/30/user-merchant-360.png) | [gambar](evidence/30/user-merchant-1440.png) |
| Kredit | [gambar](evidence/30/user-kredit-360.png) | [gambar](evidence/30/user-kredit-1440.png) |
| Transaksi Admin | [gambar](evidence/30/admin-transaksi-360.png) | [gambar](evidence/30/admin-transaksi-1440.png) |
| Pengaturan Admin | [gambar](evidence/30/admin-pengaturan-360.png) | [gambar](evidence/30/admin-pengaturan-1440.png) |

Panel mobile untuk membandingkan menu aktif setelah perpindahan halaman:
[Merchant](evidence/30/user-merchant-menu-360.png),
[Kredit](evidence/30/user-kredit-menu-360.png),
[Transaksi Admin](evidence/30/admin-transaksi-menu-360.png),
[Pengaturan Admin](evidence/30/admin-pengaturan-menu-360.png).

Review difokuskan pada kontinuitas: sidebar/akun tidak berganti posisi antara
Merchant dan Kredit; Admin memiliki struktur sendiri yang bertahan antara
Transaksi dan Pengaturan. Pada mobile, panel menutup setelah navigasi dan halaman
tujuan kembali menjadi pusat perhatian. Penyederhanaan isi dashboard utama
tetap menjadi lingkup tiket 31/32.
