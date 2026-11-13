# 09: Kenali pembayaran dan potong biaya tepat sekali

**What to build:** Pembayaran dari dashboard dapat menjadi sukses berdasarkan provider uji terkontrol, dengan polling bersama per koneksi, bukti provider tersimpan, biaya terpotong sekali, dan hasil yang terlihat pada halaman Pembayar serta riwayat Kredit.

**Blocked by:** 08 — Buat payment link hingga kedaluwarsa.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 69–70, 73–78, 82–84, 89, 129–130; Implementation Decisions 5–9 dan 13. Provider uji memakai seam yang dapat diisi adapter nyata pada tiket 10; tidak ada endpoint produksi untuk memaksa sukses.

- [x] Interface adapter menerima sumber/kredensial dan rentang pencarian, lalu menghasilkan hasil lengkap atau kegagalan dengan identitas/nominal/status/waktu/outlet/provenance yang jelas. Fixture sintetis diberi label uji.
- [x] Penjadwal memilih koneksi dengan transaksi aktif saja, target interval 10 detik tersebar, konkurensi terbatas, dan satu hak pekerjaan per koneksi melalui claim/lease/fencing PostgreSQL.
- [x] Tidak menahan transaksi database selama HTTP. Worker lama atau lease hilang tidak dapat menerapkan hasil. Restart melanjutkan pekerjaan relevan tanpa memperpanjang deadline.
- [x] Seluruh halaman dalam pencarian diselesaikan sebelum memilih kandidat; cursor berulang boleh berlanjut dengan identitas record baru sesuai kontrak tiket 02. Tanpa progres, respons tidak lengkap, atau batas pekerjaan menghasilkan pemeriksaan gagal/belum lengkap, bukan kesimpulan kosong. Rentang pencarian berulang mencakup data terlambat muncul.
- [x] Pencocokan memerlukan sumber/outlet, status sukses dikenal, nominal tepat, waktu dalam rentang setengah terbuka, identitas belum dikonsumsi, dan penerapan sebelum akhir jendela pengecekan.
- [x] Beberapa kandidat dipilih menurut waktu terawal lalu ID string deterministik. Tidak menjumlahkan pembayaran kecil atau menerima nominal kurang/lebih/status unknown.
- [x] Sukses, konsumsi identitas provider, posting biaya, saldo, event, pelepasan nominal, dan notifikasi finansial yang relevan berada dalam satu commit. Bukti terlihat pada detail transaksi; ledger menampilkan biaya.
- [x] Saldo 1.000 dapat menerima dua transaksi berbiaya 750 tanpa hold; bila keduanya sukses saldo menjadi −500 dengan dua posting saja. Riwayat tidak hilang karena saldo negatif dan pembayaran baru ditolak bila saldo tidak cukup.
- [x] Kredensial ditolak dibedakan dari gangguan sementara pada hasil adapter. Yang pertama memblokir pembuatan baru terkait; timeout hanya backoff. Kondisi koneksi terlihat melalui detail/read API untuk penyempurnaan inbox tiket 18.
- [x] Event/record notifikasi perubahan saldo negatif disimpan atomik sejak tiket ini, walau inbox dibangun kemudian. Tidak menunda pencatatan kejadian sampai UI notifikasi tersedia.
- [x] Tes HTTP/PostgreSQL mencakup pagination lintas kandidat, duplikasi provider, settlement bersamaan, race expiry/sukses, hasil terlambat, stale worker, kegagalan satu koneksi, dan restart sebelum/sesudah commit. Pengguna melihat sukses dan biaya yang sama sesudah reload.
- [x] Tidak ada polling provider saat koneksi idle atau tambahan panggilan karena browser/status API dibuka. Demo menggunakan provider terkontrol tidak diklaim sebagai verifikasi Shopee nyata.

## Comments

### Implementasi — 2026-11-14

- Tiga seam TDD disetujui pengguna: HTTP Go + PostgreSQL nyata + worker/clock terkontrol; adapter HTTP dengan fixture sintetis; browser melalui Caddy. Baseline review `fc89d73d0ce30a91fd6097b2f2186983e0cfcf42`.
- `provider.Adapter` menerima sumber/kredensial/rentang/cursor dan mengembalikan halaman ternormalisasi atau kegagalan terklasifikasi. `Search` membuang seluruh hasil parsial sampai terminal terbukti. Cursor berulang memerlukan tuple identitas valid baru; halaman kosong dengan cursor baru tetap boleh dilanjutkan sesuai kontrak tiket 02. ID NUL/blank/UTF-8 invalid tidak menjadi progres atau kandidat.
- `payment.Worker` mengklaim satu pekerjaan per koneksi menggunakan PostgreSQL `SKIP LOCKED`, lease 30 detik dan generasi monotonik; tidak memegang transaksi/koneksi pool selama HTTP. Seluruh attempt dibatasi 25 detik, HTTP 20 detik. Fencing memeriksa versi kredensial, generasi dan lease; lease serta deadline semua pembayaran terpilih diperiksa ulang di batas commit setelah potensi menunggu lock saldo. Transisi expiry dan finalisasi success memakai helper bersama.
- Jadwal awal tersebar menurut koneksi, interval normal 10 detik, konkurensi dibatasi, backoff eksponensial untuk gangguan. Penolakan kredensial memblokir pembuatan/polling token yang sama tanpa menghentikan expiry. Read API memuat kondisi, waktu pemeriksaan dan kode kegagalan aman. Rentang aktif selalu diulang dengan overlap untuk data terlambat; idle/read/browser tidak menambah HTTP provider.
- Migrasi 009 menambah konsumsi unik `(provider,connection_id,provider_id string)` dan bukti immutable; versi token bukan namespace. Success, posting biaya/saldo, event/outbox relevan, pelepasan nominal dan notifikasi `negative_balance` merupakan satu commit. Dua koneksi akun yang sama dapat memotong dua biaya 750 dari saldo 1.000 menjadi −500; fault notifikasi membatalkan seluruh settlement terkait. Inbox UI tetap tiket 18.
- Detail/dashboard pemilik menampilkan bukti/provenance; halaman Pembayar menerima status saja. Label sintetis eksplisit. Binary/image produksi tidak mengimpor adapter sintetis atau menerima konfigurasi fixture; adapter Shopee nyata tetap tiket 10. Harness browser membangun executable uji terpisah, memakai port PostgreSQL loopback dan fixture provider loopback; Compose produksi tidak berubah.
- Browser terarah lulus sebelum dan setelah restart: status sukses otomatis tanpa reload, QRIS hilang, bukti sintetis privat, fee 126 pada tarif awal / 220 pada tarif setelah restart, ledger satu biaya dan saldo sama setelah reload; outage database juga lulus. Regresi NUL dan batas response/pagination adapter lulus. Tes worker mencakup pagination, duplikasi, saldo negatif, fault event/notifikasi, takeover/stale/version, lock melewati deadline/lease, expiry race, gangguan koneksi dan restart. Uji stale claimant memakai konkurensi satu agar clock jump tidak sekaligus memberikan kesempatan claimant baru yang sah; takeover diuji terpisah.
- Review paralel **Standards**: duplikasi finalisasi diperbaiki; helper enkripsi fixture terpusat dipertahankan karena API multi-koneksi baru tiket 11. Tidak ada blocker tersisa. **Spec**: validasi ID progres disamakan dengan settlement; reviewer menarik permintaan melarang halaman kosong/cursor baru setelah mencocokkan kontrak tiket 02. Tidak ada temuan tersisa.
- Rincian interface, pengaman dan cara menjalankan tes: [`docs/payment-settlement.md`](../../../docs/payment-settlement.md).
- Regresi konkurensi setelah review lulus tiga putaran (`TestSettlementStale`, `TestSettlementRechecks`, `TestSettlementLeaseTakeover`, 24 hasil termasuk subtest); 11 hasil adapter/pagination lulus. `make check`, pemeriksaan sintaks Node dan `git diff --check` lulus. Lint OpenAPI preset minimal valid; 40 warning metadata yang mengikuti kontrak sebelumnya tetap terpisah dari validitas schema.
- Verifikasi akhir: `make test` lulus penuh tanpa batas waktu terpotong—Go vet, TypeScript, semua tes Go `-race ./... -count=1` (suite HTTP/PostgreSQL 450,735 detik), dan browser 26 sebelum restart + 26 sesudah restart + 1 outage (53 eksekusi). Container/network/volume project tes dibersihkan; deployment/data lokal tidak diubah. Pemeriksaan dependency binary produksi mengonfirmasi adapter sintetis tidak ikut ditautkan.
