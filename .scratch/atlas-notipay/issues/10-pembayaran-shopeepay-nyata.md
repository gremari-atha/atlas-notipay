# 10: Pembayaran end-to-end melalui ShopeePay nyata

**What to build:** Pengguna menerima pembayaran melalui QRIS hasil Atlas dan Koneksi provider ShopeePay nyata, dengan adapter berbasis bukti yang menggerakkan pencocokan serta pemotongan biaya yang sudah ada.

**Blocked by:** 02 — Buktikan kontrak data ShopeePay; 09 — Kenali pembayaran dan potong biaya tepat sekali.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 27, 29, 35–37, 73–76, 126, 132; Implementation Decisions 4, 6–7, 17.

- [ ] Adapter HTTP Shopee menggunakan kontrak dan fixture terverifikasi, tanpa browser automation atau menjalankan gateway pihak ketiga sebagai dependensi produksi.
- [ ] Nominal mentah diparse sesuai format terbukti dan bukan dengan membuang semua separator. Status unknown/format ambigu tidak menjadi sukses; ID dipertahankan string dengan namespace sumber yang dibuktikan.
- [ ] Makna/unit/presisi timestamp dan aturan filter outlet dipetakan dari bukti, bukan nama field. Namespace stabil saat token akun sama berubah; sumber akun lain tidak disamakan diam-diam.
- [ ] Pengambilan daftar/pagination mengikuti kondisi selesai terbukti. Detail hanya dipanggil bila informasi itu diperlukan; agregat penjualan bukan nominal pembayaran individual.
- [ ] Penolakan kredensial terkonfirmasi dan timeout/respons tak dikenal dibedakan untuk readiness dan backoff. Kondisi serta bukti tersanitasi tersedia pada detail koneksi/transaksi yang sudah ada.
- [ ] QRIS hasil konversi dibayar dalam alur nyata terkontrol; hasil muncul pada provider, transaksi Atlas sukses, biaya tepat sekali, dan status Pembayar diperbarui. Catat aplikasi/skenario yang benar-benar diuji, bukan klaim dukungan seluruh aplikasi.
- [ ] Bukti mencakup setidaknya pembayaran tepat waktu, data muncul terlambat dalam jendela, serta hasil di luar jendela yang tidak membuka finalitas. Skenario yang belum dapat diobservasi dibedakan dari fixture.
- [ ] Respons diagnostik mentah disanitasi, dibatasi, diberi waktu retensi, dan dipisahkan dari bukti minimum pembayaran yang harus bertahan. Token request tidak masuk log.
- [ ] Contract tests menjalankan adapter nyata terhadap HTTP fixture dan menguji hasil pembayaran melalui seam HTTP/PostgreSQL. Test fake tidak menggantikan bukti live.
- [ ] Jika akses/bukti wajib dari tiket 02 masih kurang, laporkan blocker live secara eksplisit. Jangan menandai integrasi produksi selesai atau melonggarkan aturan pencocokan untuk membuat demo lolos.
