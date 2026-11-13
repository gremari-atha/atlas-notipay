# 10: Pembayaran end-to-end melalui ShopeePay nyata

**What to build:** Pengguna menerima pembayaran melalui QRIS hasil Atlas dan Koneksi provider ShopeePay nyata, dengan adapter berbasis bukti yang menggerakkan pencocokan serta pemotongan biaya yang sudah ada.

**Blocked by:** 02 — Buktikan kontrak data ShopeePay; 09 — Kenali pembayaran dan potong biaya tepat sekali.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 27, 29, 35–37, 73–76, 126, 132; Implementation Decisions 4, 6–7, 17.

- [ ] Adapter HTTP Shopee meniru request portal berdasarkan kontrak/capture terbatas tiket 02 dan risiko diterima ADR 0001, tanpa browser automation atau menjalankan gateway pihak ketiga sebagai dependensi produksi. Default pageSize 30; QRIS/incoming/service/sorter, header, dan filter storeName tepat di Atlas mengikuti dokumen kontrak.
- [ ] Nominal mentah diparse sesuai format tercatat dan bukan dengan membuang semua separator. Status unknown/format ambigu tidak menjadi sukses; ID dipertahankan string dengan namespace koneksi persisten menurut asumsi operasional ADR 0001, bukan token/hash token/nama outlet.
- [ ] Makna/unit/presisi timestamp dan aturan filter outlet dipetakan dari bukti, bukan nama field. Namespace stabil saat token akun sama berubah; sumber akun lain tidak disamakan diam-diam.
- [ ] Pengambilan daftar/pagination mengikuti capture sampai terminal, termasuk cursor identik yang membawa identitas record baru. Tanpa progres/batas pekerjaan gagal lengkap tanpa settlement parsial. Jalur normal list-only; detail hanya bila informasi wajib memang diperlukan. Agregat penjualan bukan nominal pembayaran individual.
- [ ] Penolakan kredensial terkonfirmasi dan timeout/respons tak dikenal dibedakan untuk readiness dan backoff. Kondisi serta bukti tersanitasi tersedia pada detail koneksi/transaksi yang sudah ada.
- [ ] QRIS hasil konversi dibayar dalam alur nyata terkontrol; hasil muncul pada provider, transaksi Atlas sukses, biaya tepat sekali, dan status Pembayar diperbarui. Catat aplikasi/skenario yang benar-benar diuji, bukan klaim dukungan seluruh aplikasi.
- [ ] Uji pembayaran tepat waktu secara nyata; catat pengamatan kemunculan data yang tersedia. Data muncul terlambat dalam jendela serta hasil di luar jendela tetap diuji terkontrol tanpa membuka finalitas; bila dapat diobservasi nyata, catat terpisah. Jangan menghambat implementasi untuk memaksakan kondisi provider yang tidak dapat dikendalikan.
- [ ] Respons diagnostik mentah disanitasi, dibatasi, diberi waktu retensi, dan dipisahkan dari bukti minimum pembayaran yang harus bertahan. Token request tidak masuk log.
- [ ] Contract tests menjalankan adapter nyata terhadap HTTP fixture dan menguji hasil pembayaran melalui seam HTTP/PostgreSQL. Test fake tidak menggantikan bukti live.
- [ ] Mulai dari kontrak offline tiket 02 yang sudah selesai; jangan membuka ulang gate bukti menyeluruh/rotasi/capture enum lain. Bila akses live untuk pembayaran uji belum tersedia atau ada ketidakcocokan konkret, laporkan spesifik dan tangani sesuai temuan. Jangan mengklaim uji nyata lulus dari fixture atau melonggarkan aturan pencocokan.
