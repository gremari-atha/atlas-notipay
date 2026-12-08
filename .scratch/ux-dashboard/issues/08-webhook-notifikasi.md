# UX-08: Kegagalan webhook dan Notifikasi

Status: ready-for-agent
Progres: selesai
Blocked by: 07

## Hasil

Pengguna tahu pesan mana yang perlu ditindaklanjuti, pembayaran mana yang terkait,
dan perbedaan memperbaiki konfigurasi dengan mengulang pengiriman.

## Cakupan dan titik masuk

`web/src/lib/navigation.ts`, `web/src/routes/webhook-gagal.tsx`,
`web/src/components/notification.tsx`, `webhook-history.tsx`, serta WebhookRuns
di `admin-operations.tsx` yang juga dipakai Pengguna. URL lama dipertahankan.

## Checklist penerimaan

- [x] Menu/judul Kegagalan webhook menjelaskan cakupan gagal final, bukan semua aktivitas Webhook; shell dan tautan `/webhook-gagal` tetap.
- [x] Item mengutamakan identitas Merchant/pembayaran yang tersedia, waktu, dan kondisi pengiriman; data yang endpoint tidak sediakan tidak ditebak atau memerlukan kontrak baru.
- [x] Konfigurasi Merchant dan transaksi/event/replay dapat dicapai melalui konteks relevan; detail run/upaya/HTTP tetap dapat ditemukan.
- [x] Perbaikan konfigurasi tidak diklaim menghapus kegagalan historis; replay hasil belum pasti mempertahankan operasi yang sama dan status bayar tidak berubah karena gagal kirim.
- [x] Notifikasi menjadi daftar ringkas judul/waktu/status dibaca/tujuan; isi panjang dapat dibuka dengan keyboard, bukan sekadar dipotong tanpa akses penuh.
- [x] Tandai dibaca/semua, filter belum dibaca, paging, dan jumlah inbox tetap benar; membaca pesan tidak diklaim menyelesaikan masalah.
- [x] Kosong, gagal baca, pesan retensi, dan objek arsip/tidak tersedia tetap dibedakan; posisi/fokus setelah aksi masuk akal.
- [x] Menu mobile, badge notifikasi, tujuan kembali, dan deep link sumber lama tetap bekerja; perubahan helper bersama tidak merusak tampilan Admin.

## Verifikasi

Typecheck/build, `webhook.spec.ts`, `notification.spec.ts`, `retention.spec.ts`,
serta navigasi dan penggunaan WebhookRuns Admin yang terdampak. Uji replay dengan
respons hilang, pesan panjang, retensi, dan masalah yang sudah berubah kondisinya.
Ikuti [matriks](../verification.md).

## Bukti verifikasi

| Pemeriksaan | Hasil | Bukti |
| --- | --- | --- |
| Notifikasi → sumber → konfigurasi/replay | awal 14 lulus/1 gagal/1 skip; final 8/8 | `/tmp/opencode/ux-08-browser.log`, `/tmp/opencode/ux-08-final.log` |
| Typecheck/build, navigasi dan visual/keyboard | lulus; tiga viewport, axe Admin terang/gelap, keyboard pesan lengkap | `docs/evidence/ux-dashboard/08/final/inbox/`, `08/final/webhook/`, `08/final/admin/` |

## Comments

Mulai 4 Desember 2026, GPT-6.1 Sol; UX-07 selesai sebelum tiket ini.

Menu/judul kini Kegagalan webhook, dengan cakupan gagal final dan perbedaan
status pembayaran yang eksplisit. Daftar menonjolkan jenis pengiriman dan waktu;
ID pembayaran/Merchant yang benar tersedia, nama tidak ditebak karena endpoint
belum menyediakan. Upaya/HTTP berada dalam rincian; jalur transaksi membawa
tujuan kembali internal terbatas ke daftar kegagalan. Konfigurasi/replay tidak
diklaim menghapus sejarah. Pesan panjang Notifikasi diberi pratinjau dan disclosure
keyboard; penandaan dibaca bukan penyelesaian masalah. Tes pemulihan jaringan,
retensi, replay key sama, dan pesan panjang sedang dijalankan.

Selesai 4 Desember 2026. Suite awal webhook/replay, retensi, navigasi dan inbox
lulus 14 tes; visual Admin eksplisit tidak diminta pada run awal (1 skip), dan
assertion kembali baru diuji terhadap build sebelum penambahan tautan (1 gagal).
Rebuild final dengan `ADMIN_EVIDENCE_STAGE=after` lulus seluruh 8/8, termasuk
tautan kembali dan visual Admin. Tiga viewport diperiksa; data pesan panjang
adalah fixture transport UI, bukan notifikasi finansial palsu.
