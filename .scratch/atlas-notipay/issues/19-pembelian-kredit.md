# 19: Pembelian Kredit melalui Merchant Atlas

**What to build:** Admin mengonfigurasi Merchant Atlas dan Pengguna membeli Kredit melalui QRIS, lalu melihat saldo serta notifikasi bertambah tepat sekali setelah pembayaran sukses, termasuk ketika saldo awal negatif.

**Blocked by:** 07 — Login Admin dan pemulihan TOTP; 09 — Kenali pembayaran dan potong biaya tepat sekali; 18 — Inbox notifikasi dan insiden koneksi.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 85–90, 109, 120; Implementation Decisions 4–9, 12–14. Pembuktian fitur memakai provider terkontrol; adapter live dari tiket 10 dipakai tanpa mengubah domain saat tersedia.

- [x] Admin menyimpan satu Merchant Atlas beserta koneksi milik platform, konfigurasi nominal, dan kontak bantuan. Identitas ini tidak dapat dipilih Pengguna sebagai Merchant penerimaan pembayaran biasa.
- [x] Perubahan Merchant Atlas diaudit, menggunakan validasi lokal/enkripsi yang sama, dan tidak memindahkan sumber QRIS/koneksi transaksi yang masih aktif.
- [x] Form Pembelian kredit memvalidasi Nominal pokok Rp10.000–Rp5.000.000 inklusif dalam kelipatan Rp1.000. Total termasuk kode tetap memenuhi batas kanal.
- [x] Pembuatan pembelian tidak memerlukan saldo cukup dan tidak mengenakan biaya Atlas. Memakai alokasi, snapshot, idempotensi, QRIS, expiry, dan pencocokan yang sama dengan pembayaran biasa.
- [x] Pembelian tidak tersedia jika Merchant Atlas belum siap; tidak membuat transaksi tanpa sumber yang benar atau mengalihkannya ke Merchant pengguna.
- [x] Sukses menambah Kredit sebesar pokok saja, memposting ledger jenis pembelian, menulis notifikasi, dan mengonsumsi bukti provider dalam satu commit. Kredit tidak bergantung pada webhook eksternal/browser.
- [x] Saldo negatif tertutup secara aritmetika oleh penambahan; tidak dibuat dompet utang terpisah. Retry/refresh/callback tidak menggandakan Kredit.
- [x] Halaman pembayaran top-up memakai kontak bantuan Atlas, status dan poll 10 detik. Pengguna dapat melihat riwayat pembelian, transaksi, posting, dan notifikasi sukses melalui dashboard.
- [x] Readiness akun mencakup freeze; blokir pembayaran biasa tidak mencegah pembelian. Tindakan Admin pembatasan menyusul tiket 23, tetapi predicate tersebut sudah diuji dengan state akun terkontrol.
- [x] Tes HTTP/PostgreSQL membuktikan batas/kelipatan, nol biaya, kode tidak dikreditkan, saldo negatif, concurrency/rollback/restart, kepemilikan platform, dan notifikasi tepat sekali. Browser membuktikan konfigurasi Admin serta perjalanan top-up Pengguna.

## Comments

### Implementasi — 2026-11-14

- Baseline bersih `d2c5cdea4fba8e5a248a487ba4822243defe1797`; Pengguna menyetujui seam HTTP Go + PostgreSQL nyata, worker produksi/provider terkontrol, serta browser. Full suite akhir diminta memakai `make test GO_TEST_TIMEOUT=60m`, tanpa mengubah default Makefile.
- Admin `/admin/merchant-atlas` dan GET/PUT `/api/v1/admin/atlas-merchant`: singleton Merchant, koneksi platform tanpa user_id, token terenkripsi/tersamar, validasi QRIS dan konfigurasi lokal, alasan/audit satu commit. Penguncian Merchant memagari perubahan QRIS/outlet/koneksi selama transaksi aktif. Rotasi akun sama mempertahankan namespace dan memagari hasil worker; akun berbeda memerlukan koneksi baru sesudah final. Riwayat tidak berpindah sumber.
- `/kredit` dan GET/POST `/api/v1/dashboard/credit-purchases`: validasi pokok inklusif/kelipatan, tarif/biaya nol, tanpa gate saldo/blokir biasa, tetap verifikasi/onboarding/freeze. Scope idempotensi `credit_purchase` terpisah dari pembayaran biasa; retry memulihkan hasil terbaru walau readiness berubah, tanpa mengikat fingerprint ke konfigurasi terkini. Form menyimpan intent per pemilik/sessionStorage untuk pemulihan respons hilang/reload. Sumber tidak siap tidak memakai fallback Merchant Pengguna.
- Worker produksi memakai allocator/QRIS/snapshot/expiry/pencocokan bersama; null pemilik koneksi platform tidak diperlakukan sebagai pembeli. Satu commit mengonsumsi bukti, menambah saldo pemilik pembayaran sebesar pokok, ledger sumber unik `credit_purchase/<id>`, notifikasi, event, serta pelepasan alokasi. Freeze tidak menghentikan settlement aktif. Detail pembelian tidak mengungkap diagnostik koneksi platform bersama; pembeli tetap melihat bukti pembayaran sendiri.
- Halaman publik membedakan pembelian, memakai kontak Atlas, hook status 10 detik yang sama, menyembunyikan QRIS setelah tenggat, dan menjelaskan penambahan pokok tanpa biaya/kode. Riwayat pembelian berpaginasi, detail transaksi, saldo/ledger, serta inbox/label notifikasi terhubung pada hasil persisten.
- Red→green: endpoint konfigurasi 404; endpoint pembelian 404; worker gagal scan user_id platform NULL; public kind belum ada; detail pembelian masih mengekspos diagnostik platform; browser belum punya link konfigurasi. Tes Go terarah terakhir `go test -race ./tests -run '^(TestAtlasMerchant|TestCreditPurchase)' -count=1 -timeout=10m` lulus **6 tes**; regresi terarah alokasi/QRIS/merchant juga lulus (**17 tes** dengan tiket ini). Mencakup notification/audit/creation rollback, restart/concurrency, fee nol/pokok saja/saldo negatif, bukti terpakai, finalitas expiry melalui worker produksi, isolasi, sumber terkunci, rotasi, riwayat/cursor, scope intent, batas kanal termasuk rentang int64.
- Browser terarah `node web/scripts/test-stack.mjs admin.spec.ts credit-purchase.spec.ts` lulus **2 sebelum restart + 2 sesudah restart + 1 outage**: konfigurasi Admin/rahasia tersamar, top-up/pemulihan respons hilang sesudah reload, QRIS/kontak Atlas, sukses dari worker sintetis, satu posting/notifikasi, saldo dan riwayat, serta Axe checkout. Fixture bukan bukti pembayaran Shopee live.
- README, `docs/credit-purchases.md`, dan OpenAPI 0.19.0 mendokumentasikan kontrak. Build web, `make check`, whitespace dan parsing/referensi lokal OpenAPI lulus. Review awal Standards menemukan satu tes expiry melewati seam serta saran penyusunan JSON; keduanya diperbaiki (worker produksi+HTTP dan merge field sebelum serialisasi). Saran percabangan dua jenis pembayaran dipertahankan sebagai tradeoff dalam satu transaksi/allocator bersama, tanpa abstraksi policy spekulatif. Review Spec awal **0 temuan**.
- Review ulang setelah perbaikan: Standards **0 temuan actionable baru**, seluruh temuan sebelumnya terselesaikan; Spec **0 temuan**, hasil review bersih tetap berlaku. Keduanya read-only; full suite dijalankan terpisah oleh agen implementasi.
- Full suite akhir `make test GO_TEST_TIMEOUT=60m` **lulus** setelah perbaikan review: Go vet, TypeScript, seluruh paket Go dengan race detector (HTTP/PostgreSQL **854,788 detik**), **46 tes browser sebelum restart + 46 sesudah restart + 1 outage = 93 eksekusi**. Harness membersihkan resource project tes. Log lokal `/tmp/opencode/atlas-notipay-19-full-test.log`.
