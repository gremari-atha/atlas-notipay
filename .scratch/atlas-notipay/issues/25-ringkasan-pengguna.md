# 25: Ringkasan dashboard Pengguna

**What to build:** Pengguna memperoleh ringkasan saldo, pembayaran, dan masalah koneksi yang berasal dari aktivitas nyata, dengan tautan menuju transaksi, Merchant, atau Kredit yang membutuhkan perhatian.

**Blocked by:** 11 — Kelola beberapa Merchant dan koneksi bersama; 15 — Pencarian dan riwayat transaksi; 19 — Pembelian Kredit melalui Merchant Atlas.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 35, 79, 89 dan kebutuhan dashboard Pengguna; Implementation Decisions 9, 13.

- [ ] Ringkasan memuat saldo Kredit terkini, jumlah transaksi aktif/sukses, Nominal pokok berhasil, serta masalah koneksi dari API terotorisasi.
- [ ] Angka Nominal pokok dibedakan dari Total pembayaran termasuk Kode unik; pembelian Kredit tidak tercampur sebagai penerimaan pembayaran pelanggan.
- [ ] Merchant arsip dan transaksi historis tetap masuk riwayat/agregat yang sesuai. State pending/verifying sama-sama diperhitungkan sebagai aktif.
- [ ] Jika memakai filter periode, batas waktu dan zona tampil konsisten dengan daftar transaksi; angka summary dapat direkonsiliasi dengan data sumber.
- [ ] Tautan menuju daftar transaksi/filter, Merchant/koneksi bermasalah, dan pembelian/riwayat Kredit bekerja. Dashboard tetap berguna ketika tidak ada Merchant aktif atau saldo negatif.
- [ ] Query agregasi dilakukan backend dengan index/strategi yang sesuai, bukan mengunduh seluruh transaksi ke browser atau menghubungi provider demi render summary.
- [ ] Loading, empty, error, dan data nyata memiliki tampilan responsif menggunakan bahasa visual Atlas, tema, dan akses keyboard yang disepakati.
- [ ] Tes HTTP/PostgreSQL memakai campuran status, beberapa Merchant, top-up, biaya, dan akun berbeda untuk memeriksa angka/isolasi; browser membuktikan navigasi dan tampilan mobile/desktop.
