# 25: Ringkasan dashboard Pengguna

**What to build:** Pengguna memperoleh ringkasan saldo, pembayaran, dan masalah koneksi yang berasal dari aktivitas nyata, dengan tautan menuju transaksi, Merchant, atau Kredit yang membutuhkan perhatian.

**Blocked by:** 11 — Kelola beberapa Merchant dan koneksi bersama; 15 — Pencarian dan riwayat transaksi; 19 — Pembelian Kredit melalui Merchant Atlas.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 35, 79, 89 dan kebutuhan dashboard Pengguna; Implementation Decisions 9, 13.

- [x] Ringkasan memuat saldo Kredit terkini, jumlah transaksi aktif/sukses, Nominal pokok berhasil, serta masalah koneksi dari API terotorisasi.
- [x] Angka Nominal pokok dibedakan dari Total pembayaran termasuk Kode unik; pembelian Kredit tidak tercampur sebagai penerimaan pembayaran pelanggan.
- [x] Merchant arsip dan transaksi historis tetap masuk riwayat/agregat yang sesuai. State pending/verifying sama-sama diperhitungkan sebagai aktif.
- [x] Jika memakai filter periode, batas waktu dan zona tampil konsisten dengan daftar transaksi; angka summary dapat direkonsiliasi dengan data sumber.
- [x] Tautan menuju daftar transaksi/filter, Merchant/koneksi bermasalah, dan pembelian/riwayat Kredit bekerja. Dashboard tetap berguna ketika tidak ada Merchant aktif atau saldo negatif.
- [x] Query agregasi dilakukan backend dengan index/strategi yang sesuai, bukan mengunduh seluruh transaksi ke browser atau menghubungi provider demi render summary.
- [x] Loading, empty, error, dan data nyata memiliki tampilan responsif menggunakan bahasa visual Atlas, tema, dan akses keyboard yang disepakati.
- [x] Tes HTTP/PostgreSQL memakai campuran status, beberapa Merchant, top-up, biaya, dan akun berbeda untuk memeriksa angka/isolasi; browser membuktikan navigasi dan tampilan mobile/desktop.

## Comments

### Implementasi — 2026-11-15

- Baseline bersih `da5f1ae40694fcf12afc553468362616cc69cb36`, branch `main`. Pengguna menyetujui seam HTTP Go/PostgreSQL nyata dan browser E2E, serta ringkasan seluruh waktu tanpa filter periode.
- `GET /api/v1/dashboard` menambahkan `summary`: saldo exact, transaksi pelanggan semua/aktif/sukses, Nominal pokok dan Total pembayaran berhasil exact, jumlah koneksi bermasalah, dan Merchant belum diarsipkan. Semua angka satu snapshot MVCC; pembelian Kredit tidak menjadi penerimaan pelanggan. Koneksi bersama dihitung sekali; insiden terbuka tetap diperhitungkan sesudah token dirotasi/semua Merchant diarsipkan.
- Migrasi `023_dashboard_summary.sql` menyediakan covering index parsial owner/status/amount/total untuk pembayaran pelanggan. Browser tidak mengagregasi pratinjau 50 pembayaran/100 Merchant dan baca dashboard tidak menghubungi provider. Agregat seluruh waktu tetap menelusuri riwayat milik Pengguna, bukan klaim query berbiaya konstan.
- Dashboard menyediakan kartu/data nyata, pembelian/riwayat Kredit, tautan Merchant/koneksi spesifik, dan drill-down `kind=payment&status=active|success`. Riwayat menerima `active` sebagai gabungan pending/verifying, menampilkan filter jenis/status dari URL, dan dapat mereset filter. Saldo nol/negatif dan tidak ada Merchant aktif mempunyai arahan, bukan guard ulang onboarding. Perbarui/retry baca memperlihatkan loading/error tanpa angka nol palsu.
- Tiga tes HTTP/PostgreSQL ringkasan dan tujuh regresi riwayat lulus dengan race detector. Skenario mencakup settlement nyata melalui worker/provider sintetis, top-up sukses/aktif, biaya/bonus, campuran empat status, Merchant bersama/arsip, akun berbeda, guard, saldo negatif melebihi presisi JavaScript, 61 pembayaran/102 Merchant, insiden setelah rotasi, serta kegagalan sumber agregasi. Assertions hanya melalui HTTP.
- Dua tes browser dashboard lulus sebelum dan sesudah restart, ditambah pengujian outage stack. Browser membuktikan empty/data nyata, navigasi/filter/reset/keyboard, perbedaan pokok/total, saldo negatif dari settlement beberapa pembayaran yang sudah diterima, tema terang/gelap, Axe, layout 360/1440px, loading/error/retry. Provider sintetis bukan bukti pembayaran Shopee live. Log terfokus: `/tmp/opencode/dashboard-browser-final.log`.
- `make check` dan `git diff --check` lulus. Review dua sumbu dan suite penuh akhir dijalankan setelah implementasi, memakai `make test GO_TEST_TIMEOUT=90m` sesuai permintaan; bukti hasil akhir ditambahkan berikutnya.
- Review Standards: **0 temuan actionable**. Review Spec menemukan satu pesan saldo nol yang terlalu membatasi; diperbaiki agar menjelaskan bahwa Kredit harus cukup untuk biaya layanan yang dihitung dan saldo nol tetap dapat dipakai bila biaya nol. Regression browser dibuktikan red lalu green; dua tes dashboard sebelum/sesudah restart dan outage lulus lagi (`/tmp/opencode/dashboard-review-green.log`). `make check` dan whitespace tetap lulus setelah koreksi.
- Suite penuh pertama memakai timeout 90 menit: seluruh paket Go/race lulus, HTTP/PostgreSQL **1637,430 detik**. Browser sebelum restart **54 lulus/1 gagal** karena locator lama pembelian Kredit menganggap hanya ada satu tautan “Beli Kredit”; kartu ringkasan kini menambahkan tautan yang sama. Dua klik lama dibatasi ke navigation Dashboard, tanpa mengubah perilaku aplikasi atau memakai `first()/nth()`. Repro terfokus red, lalu pembelian Kredit + kedua tes dashboard lulus sebelum/sesudah restart dan outage (`/tmp/opencode/dashboard-credit-navigation-green.log`). Suite penuh final diulang setelah koreksi locator.
- Suite penuh kedua kembali lulus seluruh Go/race (HTTP/PostgreSQL **1190,245 detik**), browser **54 lulus/1 gagal** karena audit Axe sesaat setelah perpindahan tema membaca warna interpolasi di tengah `transition-all` pada button/badge. Stress loop delapan pengulangan mereproduksi **1 gagal/7 lulus**. Tes kini menunggu class tema terpilih, font, dan promise penyelesaian animasi/transisi sebelum audit; tidak mengubah palet produksi, menonaktifkan aturan kontras, atau menambah sleep arbitrer. Loop identik lulus **8 sebelum restart + 8 sesudah restart + 1 outage** (`/tmp/opencode/dashboard-theme-race-green.log`). Suite penuh akhir diulang sesudah perbaikan sinkronisasi tes.
- **Suite penuh final lulus**: `make test GO_TEST_TIMEOUT=90m` mencakup Go vet, TypeScript, seluruh paket Go/race (HTTP/PostgreSQL **1546,950 detik**), dan **55 browser sebelum restart + 55 sesudah restart + 1 outage = 111 eksekusi browser**. Log `/tmp/opencode/atlas-25-full-test-complete.log`. Timeout default Makefile tidak diubah; override 90 menit dipakai sesuai permintaan. Review ulang dua koreksi tes menyatakan **0 temuan actionable**; harness membersihkan resource tes. Setelah suite final hanya catatan bukti tiket ini diubah, tidak ada perubahan implementasi/tes.
