# 09: Kenali pembayaran dan potong biaya tepat sekali

**What to build:** Pembayaran dari dashboard dapat menjadi sukses berdasarkan provider uji terkontrol, dengan polling bersama per koneksi, bukti provider tersimpan, biaya terpotong sekali, dan hasil yang terlihat pada halaman Pembayar serta riwayat Kredit.

**Blocked by:** 08 — Buat payment link hingga kedaluwarsa.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 69–70, 73–78, 82–84, 89, 129–130; Implementation Decisions 5–9 dan 13. Provider uji memakai seam yang dapat diisi adapter nyata pada tiket 10; tidak ada endpoint produksi untuk memaksa sukses.

- [ ] Interface adapter menerima sumber/kredensial dan rentang pencarian, lalu menghasilkan hasil lengkap atau kegagalan dengan identitas/nominal/status/waktu/outlet/provenance yang jelas. Fixture sintetis diberi label uji.
- [ ] Penjadwal memilih koneksi dengan transaksi aktif saja, target interval 10 detik tersebar, konkurensi terbatas, dan satu hak pekerjaan per koneksi melalui claim/lease/fencing PostgreSQL.
- [ ] Tidak menahan transaksi database selama HTTP. Worker lama atau lease hilang tidak dapat menerapkan hasil. Restart melanjutkan pekerjaan relevan tanpa memperpanjang deadline.
- [ ] Seluruh halaman dalam pencarian diselesaikan sebelum memilih kandidat; cursor berulang boleh berlanjut dengan identitas record baru sesuai kontrak tiket 02. Tanpa progres, respons tidak lengkap, atau batas pekerjaan menghasilkan pemeriksaan gagal/belum lengkap, bukan kesimpulan kosong. Rentang pencarian berulang mencakup data terlambat muncul.
- [ ] Pencocokan memerlukan sumber/outlet, status sukses dikenal, nominal tepat, waktu dalam rentang setengah terbuka, identitas belum dikonsumsi, dan penerapan sebelum akhir jendela pengecekan.
- [ ] Beberapa kandidat dipilih menurut waktu terawal lalu ID string deterministik. Tidak menjumlahkan pembayaran kecil atau menerima nominal kurang/lebih/status unknown.
- [ ] Sukses, konsumsi identitas provider, posting biaya, saldo, event, pelepasan nominal, dan notifikasi finansial yang relevan berada dalam satu commit. Bukti terlihat pada detail transaksi; ledger menampilkan biaya.
- [ ] Saldo 1.000 dapat menerima dua transaksi berbiaya 750 tanpa hold; bila keduanya sukses saldo menjadi −500 dengan dua posting saja. Riwayat tidak hilang karena saldo negatif dan pembayaran baru ditolak bila saldo tidak cukup.
- [ ] Kredensial ditolak dibedakan dari gangguan sementara pada hasil adapter. Yang pertama memblokir pembuatan baru terkait; timeout hanya backoff. Kondisi koneksi terlihat melalui detail/read API untuk penyempurnaan inbox tiket 18.
- [ ] Event/record notifikasi perubahan saldo negatif disimpan atomik sejak tiket ini, walau inbox dibangun kemudian. Tidak menunda pencatatan kejadian sampai UI notifikasi tersedia.
- [ ] Tes HTTP/PostgreSQL mencakup pagination lintas kandidat, duplikasi provider, settlement bersamaan, race expiry/sukses, hasil terlambat, stale worker, kegagalan satu koneksi, dan restart sebelum/sesudah commit. Pengguna melihat sukses dan biaya yang sama sesudah reload.
- [ ] Tidak ada polling provider saat koneksi idle atau tambahan panggilan karena browser/status API dibuka. Demo menggunakan provider terkontrol tidak diklaim sebagai verifikasi Shopee nyata.
