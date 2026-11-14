# 14: API pembuatan pembayaran dua mode

**What to build:** Integrator membuat payment page atau payload QRIS menggunakan API key, mengulang request secara aman, dan membaca status. Pembayar dapat kembali ke aplikasi melalui callback setelah hasil final terlihat.

**Blocked by:** 08 — Buat payment link hingga kedaluwarsa; 13 — API key dan akses baca Merchant/Kredit.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 43, 51–59, 70–71, 102; Implementation Decisions 5, 10, 13. Expired cukup untuk demo final/redirect; sukses memakai alur yang sama dari tiket 09 bila tersedia.

- [x] Pembuatan API menggunakan Merchant code, Nominal pokok, mode, dan header idempotensi. Mode halaman mewajibkan callback URL; mode payload tidak memerlukannya dan mengembalikan QRIS serta expiry.
- [x] Kedua mode memakai domain pembuatan yang sama dengan dashboard: cek saldo tanpa hold, snapshot, constraint nominal, event, dan rollback atomik. Tidak menduplikasi rumus biaya atau alokasi.
- [x] Key string tidak kosong maksimal 128 karakter, case-sensitive, scope akun/operasi, bukan per API key. Canonical intent mengabaikan urutan properti JSON tetapi menyertakan seluruh input yang memengaruhi transaksi.
- [x] Retry identik lintas key dan request bersamaan menghasilkan transaksi sama dengan status terbaru serta snapshot asli. Conflict intent ditolak; kegagalan validasi sebelum pembentukan tidak mengikat key.
- [x] Retry existing tidak mengulang cek saldo/readiness pembuatan, tetapi autentikasi, pencabutan key, pemilik, dan pembekuan tetap diperiksa.
- [x] Referensi maksimal 128 karakter, deskripsi 255, metadata object maksimal 4 KiB UTF-8 diterima sesuai spesifikasi. Referensi tidak unik; metadata dikembalikan melalui API tetapi tidak bocor ke proyeksi publik.
- [x] API detail/status mengembalikan data terbaru milik pemanggil dan tidak menghubungi provider. Serialisasi nominal integer dan timestamp UTC mengikuti kontrak bersama.
- [x] Halaman final menunggu 5 detik lalu redirect jika callback tersedia, mempunyai tombol kembali sekarang, dan tidak redirect saat verifying. Query terkait transaksi di-encode dengan benar serta tidak menjadi bukti pembayaran.
- [x] Tanpa callback pada pembuatan dashboard, Pembayar tetap melihat hasil. Callback invalid ditolak sebelum transaksi terbentuk.
- [x] OpenAPI/error bisnis dan panduan idempotensi mendeskripsikan kedua mode serta retry. Tes HTTP/PostgreSQL mencakup konkurensi, lintas key, metadata, isolasi dan response-loss; browser membuktikan callback final tanpa membangun endpoint paksa sukses.

## Comments

### Implementasi — 2026-11-14

- Pengguna mengonfirmasi dua seam sebelum TDD: HTTP Go + PostgreSQL nyata dan halaman publik melalui Playwright. Baseline clean `47f230c2034861cc27b0cb52c6ee99ce6af9053d`; review memakai diff staging terhadap baseline sebelum commit.
- Bearer `POST /api/v1/transactions` dan `GET /api/v1/transactions/{id}` menambah dua mode tanpa menduplikasi kalkulasi biaya/alokasi atau melonggarkan guard sesi. Pembuatan, snapshot, ikatan idempotensi, alokasi, event, dan pekerjaan tetap satu transaksi database domain dashboard. Tidak ada migrasi tambahan karena snapshot/intent JSONB sudah menyimpan input baru secara persisten.
- Intent mencakup mode/callback/referensi/deskripsi/metadata, membandingkan JSONB deterministik tanpa terpengaruh urutan object. Default mode dashboard dinormalisasi kompatibel dengan intent tersimpan sebelum tiket ini. Scope akun/operasi tetap sama lintas API key/dashboard; retry tidak mengulang kelayakan transaksi baru, tetap memeriksa autentikasi/pencabutan/kepemilikan/freeze.
- Metadata object dibatasi 4096 byte JSON UTF-8 ringkas tanpa HTML escaping; `json.Number`/`json.RawMessage` mempertahankan integer besar tanpa float64. NUL/numeric yang tidak dapat direpresentasikan PostgreSQL menjadi validation_error sebelum ikatan key. Literal teks backslash-u bukan NUL tetap diterima. Referensi/deskripsi dihitung karakter Unicode; referensi bukan constraint unik.
- Proyeksi publik terpisah hanya menambah `return_url` pada success/expired dengan callback: query lain dipertahankan, `transaction_id`/`status` diganti dan di-encode. Metadata/referensi/secret tidak ditambahkan. UI menampilkan hasil 5 detik, tautan Kembali sekarang, dan petunjuk bahwa query bukan bukti pembayaran; pending/verifying tidak redirect dan tanpa callback hasil tetap tampil.
- TDD membuktikan red endpoint belum tersedia, validasi belum menolak input baru, callback final belum ada, serta tautan/redirect browser belum tersedia sebelum masing-masing implementasi. Tes terarah `go test -race ./tests -run '^TestIntegrationPayment' -count=1` lulus: mode, konkurensi/lintas key/dashboard, seluruh input konflik, original snapshot/latest status, metadata, isolasi, kehilangan respons dan restart, trap provider HTTP, serta fault insert pekerjaan terakhir yang membuktikan rollback tanpa payment/alokasi/event/key parsial.
- Browser `payment.spec.ts` lulus 7 skenario sebelum + 7 sesudah restart dan 1 outage: hasil expired dari production deadline worker, encoding query, tepat 5 detik, kembali segera, tidak redirect verifying, serta success dari settlement provider sintetis tiket 09 (bukan paksa sukses atau bukti Shopee live). Test clock dipause sebelum navigation supaya tidak berlomba dengan jam berjalan saat hydration.
- Review Standards menemukan test terlalu tergabung dan dua smell nama/duplikasi; dipisah menjadi tes fokus, validasi dinamai `validateAndNormalize`, dan fixture overdue memakai helper bersama. Review Spec menemukan URL yang diterima Go tetapi invalid di browser (IPv6/port/host numerik); ditambah validasi serta regresi HTTP yang membuktikan key dapat dipakai ulang setelah penolakan.
- Konfirmasi review setelah perbaikan: **Standards: 0 temuan tersisa; Spec: 0 temuan tersisa**. Tes API HTTP terarah terakhir lulus 37 kasus/subkasus, dan 11 regresi payment dashboard lama juga lulus dengan race detector.
- OpenAPI 0.14.0 dan `docs/payment-api.md` mendokumentasikan mode, batas input, retry response-loss/cross-key, error bisnis, histori payload, dan callback nonotoritatif. Lint OpenAPI valid dengan aturan `no-empty-servers` dan `security-defined` lama dikecualikan; 33 warning dokumentasi lama tetap ada.
- Verifikasi akhir `make test` lulus: Go vet, TypeScript, seluruh paket Go `-race ./... -count=1` (paket integrasi PostgreSQL 682,028 detik), 40 tes browser sebelum restart + 40 sesudah restart + 1 outage (**81 eksekusi**). Perbaikan terakhir validasi host numerik dan pemisahan tes juga diverifikasi dengan tes HTTP terarah setelah perubahan. Harness membersihkan container/network/volume tes tanpa mengubah deployment lokal; `git diff --cached --check` lulus.
