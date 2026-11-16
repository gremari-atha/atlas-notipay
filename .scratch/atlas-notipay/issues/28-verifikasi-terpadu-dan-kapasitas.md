# 28: Verifikasi perjalanan lengkap dan kapasitas awal

**What to build:** Buktikan seluruh perjalanan Atlas Notipay bekerja bersama melalui deployment satu domain dan ukur profil 1.000 transaksi aktif. Hasilnya berupa pengujian yang dapat diulang serta laporan kapasitas dan bukti integrasi yang jujur, bukan pengganti tes tiap fitur.

**Blocked by:** 05 — Login Google dengan satu metode per email; 06 — Pemulihan password dan pengelolaan akun; 12 — Konfigurasi Merchant dari gambar QRIS; 25 — Ringkasan dashboard Pengguna; 26 — Ringkasan dan diagnostik operasional Admin; 27 — Retensi riwayat operasional; 31 — Penyederhanaan dashboard Pengguna dan alur tugas utama; 32 — Penyederhanaan dashboard Admin dan informasi operasional.

Status: ready-for-human

Penyelesaian: implementasi harness, verifikasi otomatis dan laporan selesai
(2026-11-16); verifikasi deployment/live menyeluruh masih menunggu blocker manusia
yang dirinci di bawah. Checklist tercentang adalah bukti terkontrol, bukan klaim
semua integrasi live atau target cadence 10 detik telah lulus.

**Acuan:** Spesifikasi Atlas Notipay; User Stories 127–132; seluruh Testing Decisions dan Definisi selesai. Dependensi transitif mencakup seluruh tiket 01–27 dan revisi UI/UX 29–32; semua tes perilaku lokal tetap menjadi kewajiban tiket masing-masing. Nomor 28 tidak berarti dijalankan sebelum revisi bernomor lebih besar.

- [x] Jalankan perjalanan email dan Google, verifikasi/bonus/onboarding QRIS teks/gambar, akun/password, pembayaran dua mode, callback, top-up, webhook, serta notifikasi melalui deployment Caddy/Compose yang sama.
- [x] Jalankan perjalanan Admin: login/CLI TOTP recovery, perubahan tarif/expiry, block/freeze/unfreeze, pemberian individual/massal, koreksi top-up, dan penyelidikan audit.
- [x] Pastikan API unknown tetap JSON, aset/SSR benar, prefix API dipertahankan, origin/cookie/callback benar, dan sesi Pengguna/Admin tetap terpisah. UI memenuhi branding, tema, mobile, keyboard, dan aturan Tailwind/Base UI.
- [x] Uji interaksi lintas fitur: freeze saat pembayaran/webhook berjalan, rotasi token tanpa mengulang konsumsi ID, URL/secret berubah saat retry, expiry saat provider lambat, replay sesudah retensi, dan batch Kredit saat transaksi sukses bersamaan.
- [x] Restart API/worker pada titik sebelum/sesudah commit dan sesudah request eksternal diterima. Ledger, finalitas, event, dan progres batch tetap konsisten; duplikasi delivery eksternal tidak dipresentasikan sebagai exactly-once.
- [x] Uji 1.000 transaksi aktif dengan provider terkontrol pada profil satu koneksi padat, beberapa koneksi sedang, dan banyak koneksi kecil. Sertakan pagination, timeout, cursor bermasalah, serta penolakan kredensial.
- [x] Beban browser merepresentasikan polling pembayaran 10 detik dan notifikasi 30 detik; transaksi tanpa browser tetap dipantau. Jumlah request provider diukur per koneksi, bukan hanya jumlah transaksi.
- [x] Laporkan lingkungan, jumlah koneksi/halaman/Merchant/browser, request rate, latensi API, lag pekerjaan/settlement, interval aktual, penggunaan pool/database/memori, dan hasil rekonsiliasi saldo/event.
- [x] Tidak menambah Redis/broker/database lain untuk meluluskan profil. Jika kapasitas tidak memenuhi target, dokumentasikan bottleneck dan perbaikan terukur tanpa mengklaim kapasitas jutaan atau SLA yang tidak disepakati.
- [x] Kontrak OpenAPI/error/idempotensi/signature, konfigurasi deployment, retensi, dan CLI sesuai perilaku nyata. Tidak memasukkan secret atau domain produksi rekaan dalam contoh.
- [x] Laporan membedakan fixture, provider terkontrol, dan hasil Shopee/Google/Resend live. Kredensial atau bukti live yang belum tersedia menjadi blocker konkret dan tidak ditandai lulus.
- [x] Kriteria penerimaan serta User Stories pada spesifikasi ditelusuri ke tiket/tes; tidak ada fitur wajib yang hanya berupa mock UI. Perbaikan temuan dalam ruang lingkup diselesaikan dan pengujian terkait diulang sebelum menyatakan selesai.
- [x] Jalankan verifikasi menyeluruh setelah revisi 29–32 selesai, termasuk full suite frontend/backend yang relevan dan interaksi lintas fitur. Tes browser memakai locator/alur yang telah diperbarui untuk desain baru, bukan memaksakan struktur HTML lama.
- [x] Verifikasi UI hasil revisi: payment page bersih pada semua status tanpa navigasi marketing, CTA landing mengikuti sesi, shell dashboard konsisten, alur tugas utama mudah ditelusuri, dan informasi teknis tetap dapat diakses melalui rincian yang relevan.

## Comments

### Revisi UI/UX dan pembagian pengujian — 2026-11-16

- Pengguna menyetujui tiket 29–32 untuk payment page minimalis, navigasi sesuai status login, dashboard Pengguna, dan dashboard Admin sebelum menjalankan tiket 28.
- Urutan revisi adalah 29, kemudian 30, lalu 31 dan 32 yang dapat dikerjakan independen. Dependensi langsung 31/32 memastikan 28 juga menunggu 29/30 secara transitif; tidak ada dependensi balik dari revisi ke 28.
- Selama 29–32, gunakan typecheck/build frontend, tes browser terpilih, dan review visual yang terdampak. Tes browser lama boleh disesuaikan dengan DOM/alur baru sambil mempertahankan pemeriksaan perilaku.
- Full suite backend dan pengujian menyeluruh tidak menjadi kewajiban default tiap tiket UI. Tes backend terarah tetap boleh dijalankan jika ada perubahan atau temuan konkret yang membutuhkannya, dengan alasan dicatat.
- Full suite lintas aplikasi serta pengujian kapasitas tetap menjadi pekerjaan tiket 28. Revisi ini tidak mengubah kebutuhan bukti pembayaran Shopee nyata pada tiket 10 atau ketergantungan fitur sebelumnya.

### Verifikasi otomatis dan hasil kapasitas — 2026-11-16

- [Laporan, pemetaan US 1–132/matriks penerimaan dan reproduksi](../../../docs/integrated-verification.md);
  [bukti kapasitas per koneksi](../../../docs/evidence/28/capacity.json).
- `make check` dan build produksi lulus. Full backend/race lulus, paket integrasi
  1.281,833 detik. Setelah perbaikan tes lama/race sinkronisasi, browser penuh
  **78 lulus sebelum restart + 78 sesudah restart + 3 outage**. Satu capture visual
  Admin opt-in dilewati per tahap; tidak ada tes perilaku fitur yang di-skip.
  Run awal yang gagal tetap dicatat dalam laporan, bukan diklaim satu run bersih.
- Tambahan tes grant batch bersamaan settlement merekonsiliasi saldo −300 sesudah
  restart tanpa posting ulang; seluruh efek bisnis diperiksa lewat HTTP.
- Ketiga profil **1.000 pembayaran aktif / 1, 10, 100 koneksi** dengan worker empat
  slot menghasilkan 1.000 sukses, 1.000 biaya, 1.001 posting, saldo/jumlah ledger 0,
  serta 2.000 event unik per profil. Beban setara 100 halaman pembayaran dan 10 tab
  inbox; 900 pembayaran tanpa browser tetap diproses. Ini provider ternormalisasi
  sintetis, bukan pengukuran kapasitas/rate limit Shopee live.
- **Batas kapasitas:** interval koneksi sehat sekitar 11 / 11 / 44 detik; target
  10 detik tidak tercapai pada 100 koneksi. Bottleneck barrier/tick worker dan
  eksperimen perbaikan terukur dijelaskan; tidak menambah broker atau database.
- Teks kebijakan publik yang tertinggal diperbaiki, begitu pula tes Google yang
  masih mencari ledger di dashboard lama. Review Standards dan Spec terpisah
  serta pemeriksaan ulang perbaikan tidak menyisakan temuan konkret.
- Hasil live Shopee/Google yang sebelumnya dilaporkan pengguna tetap dicantumkan
  dengan batas cakupan aslinya. `.env.local` tidak dibaca, tidak ada transaksi
  live baru, dan tidak ada perubahan pada deployment/data pengguna.

### Blocker manusia yang masih terbuka

- [ ] Bukti inbox nyata Resend untuk verifikasi **dan** reset password dengan
  domain/pengirim terverifikasi pada deployment tujuan; fixture HTTP bukan bukti
  delivery inbox. Kredensial tidak diminta/disimpan dalam tiket.
- [ ] Origin publik/TLS deployment tujuan dan konfigurasi callback OAuth/Resend
  yang sesuai, lalu verifikasi cookie/redirect/integrasi pada origin tersebut.

Status `ready-for-human` mempertahankan kedua blocker ini terlihat. Penyelesaian
otomatis tidak menyatakan deployment/live menyeluruh telah lulus.
