# 08: Buat payment link hingga kedaluwarsa

**What to build:** Pengguna membuat pembayaran dari dashboard dan membagikan halaman publik dengan QRIS bernominal, rincian harga, kontak, serta tenggat. Pembayaran yang tidak dikonfirmasi melewati pending, verifying, dan expired secara persisten tanpa memotong Kredit.

**Blocked by:** 04 — Onboarding Merchant pertama dari payload QRIS.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 40–47, 62–69, 72, 77–78, 80–83, 129; Implementation Decisions 4–7, 9–11, 13. Pengakuan sukses/provider dikerjakan pada tiket 09; event awal dan transisi sudah dicatat pada tiket ini.

- [x] Form pembuatan memilih Merchant dan Nominal pokok, memeriksa saldo terhadap biaya half-up pada tarif snapshot, lalu membuat transaksi tanpa hold/pemotongan. Tarif awal 0,5%, expiry 15 menit, tambahan pengecekan 2 menit.
- [x] Idempotensi intent dashboard memakai key stabil untuk retry/klik ganda, scope akun/operasi, dan hasil terbaru. Input invalid sebelum commit tidak mengikat key; intent berbeda setelah terikat ditolak.
- [x] Alokasi Total pembayaran unik per koneksi lintas Merchant untuk status aktif. Constraint PostgreSQL menutup race; rentang habis, kandidat melebihi Rp10 juta, dan collision acak ditangani tanpa record parsial.
- [x] Konversi TLV mengubah tipe/nominal/CRC saja, mempertahankan tag lain, dan menghasilkan QRIS deterministik. Snapshot mencakup nominal, biaya/tarif, informasi Merchant, QRIS dan seluruh deadline.
- [x] Transaksi, alokasi, idempotensi, event awal immutable/version, dan kebutuhan pekerjaan disimpan atomik. Fondasi outbox dan pekerjaan PostgreSQL dapat digunakan tiket berikutnya tanpa mengirim webhook dahulu.
- [x] Halaman dengan public token opaque menampilkan rincian, instruksi, WhatsApp, QRIS, dan countdown tanpa login. Proyeksi publik tidak membocorkan metadata privat, saldo, atau kredensial.
- [x] QRIS tersembunyi pada expiry walau hasil polling terakhir masih pending. Backend transisi ke verifying lalu expired menggunakan waktu server; expired final melepaskan nominal tetapi tidak menghapus riwayat.
- [x] Worker mengejar deadline sesudah restart tanpa memperpanjangnya. Kegagalan fetch browser tidak ditafsirkan sebagai sukses/expired.
- [x] Polling status browser 10 detik saat tab terlihat, dijeda saat tersembunyi, segera refresh saat kembali, dan berhenti setelah final. Pembacaan status tidak meminta provider.
- [x] Dashboard menyediakan detail pembayaran dan salin link/payload dari hasil yang tersimpan. Konten halaman expired menyatakan tidak terkonfirmasi, bukan memastikan uang tidak masuk.
- [x] Tes HTTP/PostgreSQL membuktikan konkurensi alokasi/idempotensi, half-up, saldo tidak berubah, rollback/outbox, deadline tepat pada batas, reuse nominal final, dan restart. Validator QRIS independen serta tes browser membuktikan payload dan pengalaman expiry.

## Comments

### Implementasi — 2026-11-14

- Seam TDD disetujui pengguna: HTTP Go + PostgreSQL nyata + worker/clock terkontrol; browser melalui Caddy + validator QRIS independen. Baseline review `d5a2883d704344133050b724410d5d132941f998`.
- `internal/payment` menyimpan intent per pemilik/operasi, snapshot immutable, nominal aktif unik, event immutable, outbox/run, dan jadwal pekerjaan dalam satu transaksi. Half-up memakai PostgreSQL numeric tepat; Kredit tidak ditahan/dipotong. Retry melewati kelayakan baru tetapi tetap memerlukan autentikasi dan akses tidak dibekukan. Nama/kontak/tarif/QRIS/deadline lama tidak berubah akibat konfigurasi terbaru.
- Alokasi deterministik mencari batas celah yang tersedia, bukan random draw atau ekspansi seluruh rentang. Lock koneksi dan primary key `(connection_id,total)` menutup race lintas Merchant; kandidat dibatasi kanal sebelum penjumlahan, termasuk rentang sampai int64 maksimum. Pembayaran expired melepas nominal, bukan menghapus snapshot/riwayat.
- Worker produksi menjalankan claim row PostgreSQL `SKIP LOCKED` dan efek lokal dalam satu transaksi pendek; mati/restart membatalkan claim belum commit. Tidak menahan transaksi saat HTTP karena worker deadline tidak mempunyai HTTP provider. Mengejar kedua transisi bila restart melewati kedua tenggat, dengan versi/event terpisah dan waktu logis asli. Pekerjaan koneksi/delivery mempunyai fondasi lease/generation untuk tiket selanjutnya; belum ada fetch provider atau pengiriman webhook.
- `/transaksi/baru` mempertahankan key pada klik/retry/respons hilang serta sessionStorage per akun untuk reload intent belum pasti. `/transaksi/{id}` membaca hasil tersimpan dan salin link/payload; dashboard menampilkan 50 pembayaran terbaru. `/pay/{token}` memakai proyeksi publik terpisah, tanpa kredensial/saldo/biaya/filter privat, rincian nominal, instruksi dan WhatsApp snapshot.
- Konverter TLV mengganti tipe/nominal/CRC saja, mempertahankan nested data dan Unicode. PNG memakai quiet zone putih. Browser menunggu sinkronisasi waktu server sebelum mengundang pembayaran, menghitung elapsed time monotonik (bukan jam browser), menyembunyikan QRIS tepat pada expiry, mempertahankan status pada kegagalan fetch, dan polling 10 detik hanya saat terlihat hingga final.
- 11 tes HTTP/PostgreSQL terarah lulus dengan race detector: half-up/zero fee/no hold, rollback penciptaan dan event final, first-intent race/retry/respons hilang/isolasi key, alokasi serentak lintas Merchant/pokok berbeda/rentang habis/int64/kanal, snapshot dan retry ketika diblokir/arsip/token ditolak/saldo negatif, finalitas/reuse/dua batas eksklusif/restart dan beberapa worker, serta executable worker tanpa browser. Python parser dan `binascii.crc_hqx` memvalidasi QRIS secara independen, termasuk nominal lama, nested teks mirip tag, Unicode, dan determinisme.
- Browser terarah lulus: 3 tes sebelum restart, 3 sesudah restart stack, dan 1 saat database mati. Mencakup respons pembuatan hilang dengan key sama, QRIS publik tanpa login, axe/mobile, clock browser salah, pause/refresh visibility, fetch gagal melewati expiry, final menghentikan polling, dan pembayaran PostgreSQL overdue yang diselesaikan worker menjadi expired. Ini QRIS sintetis non-payable; penerimaan aplikasi pembayaran dan integrasi Shopee nyata **belum diuji**. UI/README memperingatkan tidak menerima pembayaran nyata sampai konfirmasi provider tersedia pada tiket berikutnya.
- `make check`, sintaks skrip Node, dan lint OpenAPI preset minimal lulus; warning metadata OpenAPI mengikuti pola kontrak sebelumnya.
- Review paralel Standards menemukan empty state dashboard belum memakai komponen `Empty` serta duplikasi loop CRC. Keduanya diperbaiki lewat komponen shadcn resmi dan helper CRC lokal bersama; parser/CRC validator tes tetap independen. Review Spec tidak menemukan kekurangan dalam lingkup tiket 08. Tes QRIS/validasi onboarding terarah dan typecheck lulus sesudah perbaikan.
- Verifikasi akhir: Go vet, TypeScript, dan seluruh tes Go `-race ./... -count=1` lulus dalam rangkaian `make test` (suite PostgreSQL sekitar 472 detik). Batas waktu shell 600 detik menghentikan rangkaian saat browser baru dimulai; tidak ada kegagalan tes. Project tes terputus dibersihkan secara spesifik, lalu `make test-browser` dijalankan penuh dan lulus: 25 sebelum restart, 25 setelah restart, 1 saat database mati (51 eksekusi). Stack/volume tes dibersihkan; data dan konfigurasi deployment lokal tidak diubah.
