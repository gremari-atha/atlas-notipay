# 10: Pembayaran end-to-end melalui ShopeePay nyata

**What to build:** Pengguna menerima pembayaran melalui QRIS hasil Atlas dan Koneksi provider ShopeePay nyata, dengan adapter berbasis bukti yang menggerakkan pencocokan serta pemotongan biaya yang sudah ada.

**Blocked by:** 02 — Buktikan kontrak data ShopeePay; 09 — Kenali pembayaran dan potong biaya tepat sekali.

Status: ready-for-human

**Acuan:** Spesifikasi Atlas Notipay; User Stories 27, 29, 35–37, 73–76, 126, 132; Implementation Decisions 4, 6–7, 17.

- [x] Adapter HTTP Shopee meniru request portal berdasarkan kontrak/capture terbatas tiket 02 dan risiko diterima ADR 0001, tanpa browser automation atau menjalankan gateway pihak ketiga sebagai dependensi produksi. Default pageSize 30; QRIS/incoming/service/sorter, header, dan filter storeName tepat di Atlas mengikuti dokumen kontrak.
- [x] Nominal mentah diparse sesuai format tercatat dan bukan dengan membuang semua separator. Status unknown/format ambigu tidak menjadi sukses; ID dipertahankan string dengan namespace koneksi persisten menurut asumsi operasional ADR 0001, bukan token/hash token/nama outlet.
- [x] Makna/unit/presisi timestamp dan aturan filter outlet dipetakan dari bukti, bukan nama field. Namespace stabil saat token akun sama berubah; sumber akun lain tidak disamakan diam-diam.
- [x] Pengambilan daftar/pagination mengikuti capture sampai terminal, termasuk cursor identik yang membawa identitas record baru. Tanpa progres/batas pekerjaan gagal lengkap tanpa settlement parsial. Jalur normal list-only; detail hanya bila informasi wajib memang diperlukan. Agregat penjualan bukan nominal pembayaran individual.
- [x] Penolakan kredensial terkonfirmasi dan timeout/respons tak dikenal dibedakan untuk readiness dan backoff. Kondisi serta bukti tersanitasi tersedia pada detail koneksi/transaksi yang sudah ada.
- [ ] QRIS hasil konversi dibayar dalam alur nyata terkontrol; hasil muncul pada provider, transaksi Atlas sukses, biaya tepat sekali, dan status Pembayar diperbarui. Catat aplikasi/skenario yang benar-benar diuji, bukan klaim dukungan seluruh aplikasi.
- [ ] Uji pembayaran tepat waktu secara nyata; catat pengamatan kemunculan data yang tersedia. Data muncul terlambat dalam jendela serta hasil di luar jendela tetap diuji terkontrol tanpa membuka finalitas; bila dapat diobservasi nyata, catat terpisah. Jangan menghambat implementasi untuk memaksakan kondisi provider yang tidak dapat dikendalikan.
- [x] Respons diagnostik mentah disanitasi, dibatasi, diberi waktu retensi, dan dipisahkan dari bukti minimum pembayaran yang harus bertahan. Token request tidak masuk log.
- [x] Contract tests menjalankan adapter nyata terhadap HTTP fixture dan menguji hasil pembayaran melalui seam HTTP/PostgreSQL. Test fake tidak menggantikan bukti live.
- [x] Mulai dari kontrak offline tiket 02 yang sudah selesai; jangan membuka ulang gate bukti menyeluruh/rotasi/capture enum lain. Bila akses live untuk pembayaran uji belum tersedia atau ada ketidakcocokan konkret, laporkan spesifik dan tangani sesuai temuan. Jangan mengklaim uji nyata lulus dari fixture atau melonggarkan aturan pencocokan.

## Comments

### Implementasi — 2026-11-14

- Pengguna menyetujui dua seam TDD: adapter nyata → HTTP fixture; HTTP Go + PostgreSQL nyata + worker/clock terkontrol. QRIS dan akun ShopeePay tersedia pada pengguna; pengguna meminta panduan uji manual setelah implementasi, bukan pelaksanaan pembayaran live oleh agen. Tidak ada token/QRIS nyata yang diambil dari chat atau diuji oleh agen.
- Baseline review: `81e138b9e0c0358c8b5250e246b65e670e85580a`. Adapter `provider/shopeepay` list-only terpasang pada binary worker dan mendapat egress HTTPS Compose. Request default 30 beserta metadata/filter/header/rentang/cursor mengikuti kontrak. Redirect dinonaktifkan untuk mencegah replay JSON berisi token.
- Codec `shopeepaywire` dibagi dengan probe offline tanpa menautkan tool replay pada produksi. Adapter menormalisasi field valid dan memeriksa kanal/jenis/service pada setiap record; provenance `provider_http` adalah asal transport, bukan klaim independen pembayaran live/identitas akun terverifikasi. Nominal mentah dan dasar pemetaan disimpan bersama bukti minimum.
- Diagnostik tersanitasi satu slot per koneksi, maksimum 8 KiB, hanya proyeksi terbatas tanpa request/token/pesan/nama/ID/cursor/field tambahan. Snapshot identik mempertahankan waktu asal. Retensi tujuh hari berjalan pada Poll meski idle/ditolak; read API menyembunyikan payload kedaluwarsa. Bukti minimum dan konsumsi ID tidak dihapus. Detail privat koneksi/transaksi dan dashboard menampilkan kondisi/diagnostik; halaman Pembayar tidak mendapat data itu.
- Tes terarah lulus: replay HTTP capture asli 10+10+4+terminal/cursor identik, parser ketat/kanal/status/format/waktu, batas request/pagination/redirect/timeout; HTTP/PostgreSQL settlement/fee sekali/status Pembayar/restart/namespace rotasi, outlet persis, hasil parsial, health/backoff, retensi/sanitasi/isolasi, data muncul dalam jendela, hasil pada akhir jendela dan bayar pada expiry. Full suite/review dicatat setelah verifikasi akhir.
- [Panduan manual dan tabel hasil](../../../docs/shopeepay-testing.md) tersedia. **Dua kriteria pembayaran nyata/pengamatan operasional tetap belum dicentang.** Tiket menunggu pengguna menjalankan satu pembayaran tepat waktu terkontrol serta melaporkan aplikasi, waktu kemunculan yang benar-benar teramati, status dan satu biaya. Tidak perlu memaksakan keterlambatan provider/rotasi/enum tambahan; belum ada ketidakcocokan live yang diamati agen.
