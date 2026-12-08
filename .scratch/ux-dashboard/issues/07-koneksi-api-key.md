# UX-07: Koneksi provider dan API key

Status: ready-for-agent
Progres: selesai
Blocked by: 05

## Hasil

Pengguna memahami koneksi mana yang bermasalah dan mengelola key integrasi tanpa
terganggu diagnostik, tetap dengan pengaman kredensial yang utuh.

## Cakupan dan titik masuk

`web/src/routes/koneksi.tsx`, `api-key.tsx`,
`web/src/components/provider-connection.tsx`, bagian ConnectionManagement pada
`merchant-management.tsx`, serta `components/api-key.tsx`.

## Checklist penerimaan

- [x] Ringkasan koneksi menampilkan provider, Merchant pemakai yang terbaca, kondisi, pengecekan terakhir, dampak, dan tindakan; ID/diagnostik berada di rincian.
- [x] Tindakan ganti token mudah ditemukan pada koneksi yang benar, termasuk tautan hash lama; koneksi bersama tetap terlihat sebagai satu koneksi.
- [x] Konfirmasi AKUN SAMA dan identitas koneksi persisten tetap. Akun berbeda diarahkan ke koneksi baru; tidak ada tombol tes provider live baru.
- [x] Sesudah token tersimpan, UI tetap membedakan belum diuji/insiden belum pulih/berhasil digunakan; gagal baca bukan koneksi sehat.
- [x] Daftar API key ringkas dengan nama/prefix/status/waktu/aksi; form buat key dibuka saat dibutuhkan dan labelnya jelas.
- [x] Secret baru sekali tampil tetap pada keadaan khusus hingga diakui; menutup form/tab biasa tidak diam-diam menyembunyikan secret. Peringatan meninggalkan/reload tetap jelas dan nilai tidak dipersistenkan di browser untuk kenyamanan UI.
- [x] Salin gagal menyediakan alternatif manual; cabut akses memakai konfirmasi dan mempertahankan identitas/riwayat. Retry respons hilang mengikuti prosedur key yang sudah ada, bukan menebak secret.
- [x] Diagnostik retensi dan panduan integrasi tetap tersedia; token/secret tidak masuk daftar, URL, log, atau bukti visual.

## Verifikasi

Typecheck/build, `merchant.spec.ts`, `api-key.spec.ts`, skenario insiden terkait
`notification.spec.ts` dan `retention.spec.ts`. Uji koneksi bersama, rotasi akun
sama, insiden terbuka, sekali tampil, salin gagal, cabut/cancel/fokus. Ikuti
[matriks](../verification.md).

## Bukti verifikasi

| Pemeriksaan | Hasil | Bukti |
| --- | --- | --- |
| Perbaikan koneksi dan lifecycle key | 7/7 tanpa skip | `/tmp/opencode/ux-07-browser.log` |
| Typecheck/build dan visual/keyboard tanpa secret | lulus, axe terang/gelap, 360/768/1440, cancel/cabut/fokus | `docs/evidence/ux-dashboard/07/after/user/`, `07/after/keys/` |

## Comments

Mulai 4 Desember 2026, GPT-6.1 Sol; UX-06 selesai sebelum tiket ini.

Koneksi kini menampilkan dampak kondisi, pengecekan terakhir termasuk belum ada,
dan fungsi akses tanpa menjanjikan hasil pencocokan. Rotasi akun sama tetap di
koneksi yang benar; token tersamar/ID sekunder dan bantuan tujuan/keamanan token
tetap tersedia. Daftar key menjadi tabel/item; form buat key dapat dibuka saat
dibutuhkan. Secret baru tetap di kartu terpisah ketika form ditutup dan memasang
peringatan beforeunload hingga diakui; tidak disimpan ke storage. Tes menolak
clipboard, menutup form, reload tanpa readback, serta cancel/cabut/fokus ditambah.
Suite koneksi/key/insiden/retensi dan visual Pengguna sedang dijalankan.

Selesai 4 Desember 2026. Run 7/7 lulus, termasuk koneksi bersama, penolakan dan
pemulihan melalui worker, retensi diagnostik, key sekali tampil dan clipboard
ditolak. Screenshot tiga viewport diperiksa tanpa secret; hanya prefix/identitas
key dicabut. Merchant pemakai memakai kode yang tersedia dari endpoint, tidak
menebak nama. Build/typecheck lulus; tidak ada provider live.
