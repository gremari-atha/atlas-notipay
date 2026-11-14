# 22: Penyesuaian Kredit dan penyelesaian top-up expired

**What to build:** Admin menyelesaikan pembelian Kredit yang dibayar tetapi sudah expired melalui koreksi tertaut, serta mencatat koreksi saldo yang diperlukan tanpa mengubah transaksi atau ledger historis.

**Blocked by:** 19 — Pembelian Kredit melalui Merchant Atlas.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 90–92, 125; Implementation Decisions 6, 8–9, 13–14.

- [x] Admin menemukan pembelian expired, melihat snapshot/bukti yang tersedia, dan membuat Penyesuaian kredit dengan alasan serta referensi pembayaran yang diperiksa.
- [x] Transaksi asal tetap expired; tidak ada tombol paksa sukses, refund saldo, atau pengeditan posting lama. Koreksi menjadi record ledger dan audit terpisah yang tertaut.
- [x] Satu bukti pembayaran tidak dapat dipakai untuk dua penyelesaian atau sekaligus dikreditkan lewat settlement otomatis. Namespace/deduplikasi yang sama melindungi konsumsi bukti.
- [x] Operasi koreksi idempoten dan diserialisasi terhadap koreksi lain; saldo, ledger, tautan penyelesaian, dan audit commit bersama.
- [x] Koreksi pencatatan umum dapat menambah atau mengurangi saldo dengan alasan/ref sumber yang jelas, bukan menghapus posting salah. Saldo negatif tetap mengikuti aturan platform.
- [x] Admin melihat hasil koreksi serta hubungan dengan sumbernya; Pengguna melihat posting Penyesuaian kredit dan riwayat pembelian tetap expired dengan keterangan penyelesaian.
- [x] Kontak bantuan Atlas tetap terlihat pada pembelian yang tidak terkonfirmasi. Referensi pembayaran tidak dianggap bukti valid hanya karena diisi; tindakan mencatat pemeriksaan Admin.
- [x] Tes HTTP/PostgreSQL mencakup koreksi ganda/bersamaan, bukti sudah dikonsumsi, rollback, posting bertanda, finalitas status, dan isolasi hak Admin. Browser membuktikan koreksi tertaut serta tampilan penerima.

## Comments

### Implementasi — 2026-11-15

- Baseline bersih `03b744f1754ef48f2c128e83831d45362214cd12`, branch `main`. Seam sesuai tiket/spec: HTTP Go dengan PostgreSQL nyata dan worker produksi terkontrol; browser melalui Caddy untuk Admin/penerima.
- `/admin/penyesuaian-kredit`: pencarian pembelian expired, snapshot/namespace historis, pemeriksaan eksplisit `DIPERIKSA`, alasan internal, referensi sumber yang terlihat penerima, posting sebesar pokok, serta hasil tertaut. Koreksi umum memakai delta bertanda setelah inspeksi Pengguna/riwayat. Intent/key disimpan sebelum submit dan dipulihkan setelah respons hilang/reload.
- Migrasi `020_credit_adjustments.sql` menyimpan operasi/intent/hasil immutable dan tautan ledger/pembelian unik. `provider_consumptions` tetap menggunakan primary key yang sama dengan worker; FK deferred mengikat konsumsi manual ke penyesuaian dan pembelian. Koneksi berasal dari transaksi asal, bukan konfigurasi Merchant Atlas terbaru.
- Race HTTP mengungkap inversi lock FK koneksi versus insert unik bukti. Koreksi kini mengikuti urutan worker: koneksi → pembayaran → konsumsi bukti → akun Kredit. Tes race berulang lulus tanpa membuka finalitas expired.
- Saldo/ledger/konsumsi bukti/hasil/tautan/audit commit atomik; rollback diuji melalui kegagalan insert konsumsi, ledger, penyesuaian, audit, dan notifikasi negatif. Overflow/underflow ditolak; saldo negatif tetap sah. Riwayat/filter mempertahankan predicates pada snapshot asli yang terindeks, output memakai proyeksi tertaut.
- Delapan tes `TestCreditAdjustment` lulus dengan race detector. Regresi terbaru `go test -race ./tests -run '^Test(CreditAdjustment|PaymentHistory|IntegrationPayment.*List)' -count=1 -timeout=10m` lulus **15 tes**; validasi pemberian/batch yang memakai validator bersama juga lulus. `make check` dan whitespace lulus. OpenAPI 0.22.0 berhasil diparse, **409 referensi lokal** valid.
- Browser terarah `node web/scripts/test-stack.mjs credit-adjustment.spec.ts` lulus **1 sebelum restart + 1 sesudah restart + 1 outage**. Membuktikan penolakan tanpa pemeriksaan, retry respons hilang dengan key sama/reload, koreksi tertaut, finalitas/status penerima, koreksi umum negatif, source reference tanpa alasan internal, aksesibilitas, dan lebar mobile. Log `/tmp/opencode/atlas-22-browser.log`.
- Review Standards: tidak ada pelanggaran; dua saran non-blocking diperbaiki melalui validator key/alasan bersama dan tipe riwayat Kredit tunggal. Verifikasi ulang Standards **0 temuan**. Review Spec awal dan perubahan proyeksi akhir **0 temuan**.
- Full suite `make test` sedang berlangsung; hasil akhir akan dicatat setelah selesai. Provider sintetis bukan verifikasi pembayaran Shopee live.
- Full suite pertama: seluruh paket Go/race lulus, HTTP/PostgreSQL **1431,640 detik**; browser awal **48/49 lulus**. Fixture baru membuat pembelian pending sebagai template sehingga penguncian QRIS yang benar menghambat tes konfigurasi Atlas lama. Fixture diperbaiki menjadi satu snapshot overdue langsung (SQL hanya arrangement), tanpa pembelian aktif sisa; finalisasi tetap worker produksi. Browser gabungan pembelian/penyesuaian dan full suite final `make test GO_TEST_TIMEOUT=60m` dijalankan ulang. Default Makefile tetap tidak berubah.
- Review fixture-only Spec **0 temuan**. Browser regresi gabungan `node web/scripts/test-stack.mjs credit-adjustment.spec.ts credit-purchase.spec.ts` setelah perbaikan isolasi **lulus 2 sebelum restart + 2 sesudah restart + 1 outage**, log `/tmp/opencode/atlas-22-browser-regression.log`. Tidak ada perubahan implementasi sesudah suite final dimulai.
- Full suite final `make test GO_TEST_TIMEOUT=60m` **lulus**: Go vet, TypeScript, seluruh paket Go dengan race detector (HTTP/PostgreSQL **1311,265 detik**), **49 tes browser sebelum restart + 49 sesudah restart + 1 outage = 99 eksekusi**. Log `/tmp/opencode/atlas-22-full-test-final.log`. Harness membersihkan resource project tes. Hanya catatan bukti tiket diperbarui sesudah suite final dimulai; tidak ada perubahan implementasi.
