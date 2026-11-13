# 28: Verifikasi perjalanan lengkap dan kapasitas awal

**What to build:** Buktikan seluruh perjalanan Atlas Notipay bekerja bersama melalui deployment satu domain dan ukur profil 1.000 transaksi aktif. Hasilnya berupa pengujian yang dapat diulang serta laporan kapasitas dan bukti integrasi yang jujur, bukan pengganti tes tiap fitur.

**Blocked by:** 05 — Login Google dengan satu metode per email; 06 — Pemulihan password dan pengelolaan akun; 12 — Konfigurasi Merchant dari gambar QRIS; 25 — Ringkasan dashboard Pengguna; 26 — Ringkasan dan diagnostik operasional Admin; 27 — Retensi riwayat operasional.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 127–132; seluruh Testing Decisions dan Definisi selesai. Dependensi transitif mencakup seluruh tiket 01–27; semua tes perilaku lokal tetap menjadi kewajiban tiket masing-masing.

- [ ] Jalankan perjalanan email dan Google, verifikasi/bonus/onboarding QRIS teks/gambar, akun/password, pembayaran dua mode, callback, top-up, webhook, serta notifikasi melalui deployment Caddy/Compose yang sama.
- [ ] Jalankan perjalanan Admin: login/CLI TOTP recovery, perubahan tarif/expiry, block/freeze/unfreeze, pemberian individual/massal, koreksi top-up, dan penyelidikan audit.
- [ ] Pastikan API unknown tetap JSON, aset/SSR benar, prefix API dipertahankan, origin/cookie/callback benar, dan sesi Pengguna/Admin tetap terpisah. UI memenuhi branding, tema, mobile, keyboard, dan aturan Tailwind/Base UI.
- [ ] Uji interaksi lintas fitur: freeze saat pembayaran/webhook berjalan, rotasi token tanpa mengulang konsumsi ID, URL/secret berubah saat retry, expiry saat provider lambat, replay sesudah retensi, dan batch Kredit saat transaksi sukses bersamaan.
- [ ] Restart API/worker pada titik sebelum/sesudah commit dan sesudah request eksternal diterima. Ledger, finalitas, event, dan progres batch tetap konsisten; duplikasi delivery eksternal tidak dipresentasikan sebagai exactly-once.
- [ ] Uji 1.000 transaksi aktif dengan provider terkontrol pada profil satu koneksi padat, beberapa koneksi sedang, dan banyak koneksi kecil. Sertakan pagination, timeout, cursor bermasalah, serta penolakan kredensial.
- [ ] Beban browser merepresentasikan polling pembayaran 10 detik dan notifikasi 30 detik; transaksi tanpa browser tetap dipantau. Jumlah request provider diukur per koneksi, bukan hanya jumlah transaksi.
- [ ] Laporkan lingkungan, jumlah koneksi/halaman/Merchant/browser, request rate, latensi API, lag pekerjaan/settlement, interval aktual, penggunaan pool/database/memori, dan hasil rekonsiliasi saldo/event.
- [ ] Tidak menambah Redis/broker/database lain untuk meluluskan profil. Jika kapasitas tidak memenuhi target, dokumentasikan bottleneck dan perbaikan terukur tanpa mengklaim kapasitas jutaan atau SLA yang tidak disepakati.
- [ ] Kontrak OpenAPI/error/idempotensi/signature, konfigurasi deployment, retensi, dan CLI sesuai perilaku nyata. Tidak memasukkan secret atau domain produksi rekaan dalam contoh.
- [ ] Laporan membedakan fixture, provider terkontrol, dan hasil Shopee/Google/Resend live. Kredensial atau bukti live yang belum tersedia menjadi blocker konkret dan tidak ditandai lulus.
- [ ] Kriteria penerimaan serta User Stories pada spesifikasi ditelusuri ke tiket/tes; tidak ada fitur wajib yang hanya berupa mock UI. Perbaikan temuan dalam ruang lingkup diselesaikan dan pengujian terkait diulang sebelum menyatakan selesai.
