# UX-02: Tanggal manusia, istilah, dan feedback

Status: ready-for-agent
Progres: selesai
Blocked by: 01

## Hasil

Tanggal dan bahasa interaksi konsisten tanpa mengubah arti status atau aturan
waktu. Ikuti [spec informasi](../spec.md#informasi-yang-terbaca).

## Cakupan dan titik masuk

Audit pemanggilan tanggal pada `web/src/components/`, `web/src/routes/`, dan
`web/src/lib/admin-operations.ts`; tetapkan formatter presentasi bersama di lib.
Terapkan ke daftar/detail pembayaran, checkout, Kredit, Notifikasi, API key,
Koneksi, audit/pengaturan/Admin. Tinjau nama aksi dan feedback hasil belum pasti;
susunan halaman masih dikerjakan tiket berikutnya.

## Checklist penerimaan

- [x] Seluruh tampilan tanggal manusia mengikuti spec WIB; tanggal teknis yang tetap membutuhkan detik dicatat dan diuji.
- [x] Nilai kosong/tidak valid punya fallback jelas; timestamp sumber dan clock/countdown tidak diubah.
- [x] SSR dan browser pada zona berbeda menghasilkan tanggal/jam yang sama tanpa mismatch hidrasi.
- [x] Aksi Buat pembayaran/Tautan pembayaran konsisten; pesan retry mengarahkan pemulihan operasi yang sama tanpa jargon key pada permukaan Pengguna.
- [x] Loading, gagal baca, kosong, sukses, dan hasil belum pasti tetap berbeda; pesan penting tersedia dekat form/objek, bukan hanya toast.
- [x] Status `expired`, `untested`, dan kegagalan webhook mempertahankan makna spec; raw value API tidak diubah.

## Verifikasi

Typecheck/build dan tes terarah `payment.spec.ts`, `payment-history.spec.ts`,
`user-dashboard.spec.ts`, serta skenario tanggal pada fitur lain yang disentuh.
Tambahkan uji batas tengah malam WIB/tahun baru dan zona perangkat berbeda;
periksa teks panjang/mobile/keyboard sesuai [matriks](../verification.md).

## Bukti verifikasi

| Pemeriksaan | Hasil | Bukti |
| --- | --- | --- |
| Tanggal/zona/SSR, istilah dan regresi relevan | 15/15 suite utama; 2/2 formatter+browser UTC/Jakarta/Los Angeles | `/tmp/opencode/ux-02-browser.log`, `/tmp/opencode/ux-02-timezones.log` |
| Typecheck/build dan visual | lulus; axe terang/gelap dan overflow 360/1440 pada suite dashboard; screenshot detail desktop/daftar mobile diinspeksi | `/tmp/opencode/ux-02-build.log`; `docs/evidence/ux-dashboard/02/after/` |

## Comments

Mulai 4 Desember 2026, GPT-6.1 Sol, setelah UX-01 selesai 7/7 browser.

Formatter bersama `web/src/lib/date-format.ts` mencakup tanggal manusia, waktu
WIB, presisi detik opsional, dan konversi instant untuk input WIB. Seluruh
formatter tanggal numerik berzona pada sumber UI diganti; `operationTime`, audit,
riwayat pengaturan/pembatasan, dan bukti provider mempertahankan detik.
Countdown, timestamp tersimpan, presisi bukti, dan idempotency key tidak diubah.
Nama aksi dan tes aksesibel diselaraskan tanpa menghapus assertion retry/copy.
Typecheck dan satu tes formatter dengan tiga zona proses lulus; suite stack
browser/build sedang diverifikasi sebelum tiket ditutup.

Selesai 4 Desember 2026. Regresi utama dan uji zona browser tambahan lulus tanpa
skip. Perubahan import terakhir diperiksa typecheck/build; tes zona membangun
ulang sumber final. Cakupan viewport 768 ditambahkan ke capture berikutnya.
