# 20: Pemberian Kredit individual dengan pesan opsional

**What to build:** Admin menemukan Pengguna, memberikan Kredit dengan alasan internal, dan bila diinginkan menyertakan judul/isi pesan yang diterima pada inbox Pengguna setelah saldo bertambah.

**Blocked by:** 07 — Login Admin dan pemulihan TOTP; 18 — Inbox notifikasi dan insiden koneksi.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 89, 110, 115, 121, 123, 125; Implementation Decisions 8–9, 12–14.

- [x] Admin dapat mencari/memilih satu Pengguna dan melihat identitas serta saldo/riwayat yang diperlukan untuk pemberian.
- [x] Pemberian memerlukan jumlah Kredit valid dan alasan internal. Judul/isi pesan opsional sebagai pasangan; salah satunya saja ditolak sebelum efek saldo.
- [x] Jenis ledger adalah pemberian Admin, bukan pembelian. Penambahan mengikuti saldo bertanda yang sudah ada tanpa menghapus riwayat atau membedakan kegunaan Kredit promo.
- [x] Identitas operasi Admin mencegah request ulang/bersamaan karena respons hilang menghasilkan pemberian kedua. Intent berubah pada operasi sama ditolak.
- [x] Posting Kredit, saldo, hasil tindakan, audit, dan notifikasi opsional commit bersama. Tidak ada pesan sukses yang terkirim untuk pemberian yang rollback.
- [x] Alasan internal tidak otomatis menjadi isi notifikasi. Pesan berupa teks biasa; judul/isi yang sama tampil pada penerima tanpa HTML aktif.
- [x] Tanpa pesan, riwayat Kredit berubah tetapi tidak ada notifikasi pemberian. Dengan pesan, satu posting hanya menghasilkan satu notifikasi.
- [x] Admin melihat hasil tindakan; Pengguna melihat posting dan pesan melalui API/UI yang sudah ada. Pengguna biasa tidak dapat memanggil operasi pemberian.
- [x] Tes HTTP/PostgreSQL mencakup retry/concurrency, rollback, saldo negatif, kedua kondisi pesan, dan audit tersanitasi. Browser membuktikan pencarian pengguna, submit, serta hasil pada dashboard penerima.

## Comments

### Implementasi — 2026-11-14

- Baseline bersih `1648d677bc7e002d0095d85fa03a63aaf92e4aa9`. Pengguna menyetujui seam HTTP Go + PostgreSQL nyata dan browser melalui Caddy. Full suite akhir menggunakan `make test GO_TEST_TIMEOUT=60m`, tanpa mengubah default Makefile.
- `/admin/kredit`: pencarian email literal/sebagian atau ID tepat, maksimal 50 hasil per halaman; pilihan identitas/status akun/saldo dan 100 posting terbaru tanpa kredensial. Endpoint `/api/v1/admin/users[/{id}]` dan `/api/v1/admin/credit-grants[/{id}]` khusus sesi Admin; Origin tepat untuk POST.
- Penambahan signed balance, ledger `admin_grant`, hasil persisten/snapshot penerima, audit, dan notifikasi opsional satu transaksi. Advisory lock per operasi + unique key memulihkan hasil identik pada retry/concurrency/restart, menolak perubahan intent dan tidak meninggalkan key saat rollback. Pemberian tidak mengubah pembatasan, verifikasi, onboarding atau sesi penerima.
- Alasan internal wajib tersendiri; judul/isi opsional berpasangan, dipertahankan sebagai teks biasa tanpa HTML aktif. Tanpa pesan tidak ada notifikasi. Audit tidak menyimpan body request/pesan/credential; error database tersanitasi. Operator tetap tidak boleh menempel rahasia ke teks bebas.
- Form mempertahankan key/input di sessionStorage tab, mengunci intent tak pasti sesudah respons hilang/reload, dan membaca ulang ID hasil dari server sesudah sukses. Pemberian baru hanya tersedia setelah hasil sukses.
- Red→green HTTP: endpoint pencarian 404, endpoint pemberian 404, validasi pasangan pesan masih 503, key invalid masih 503, overflow masih 503. Delapan tes terarah `go test -race ./tests -run '^TestAdminCreditGrant' -count=1` lulus: pencarian/pagination/literal, otorisasi/Origin/expiry, kedua kondisi pesan/validasi, saldo negatif, 12 retry bersamaan dan restart, konflik seluruh intent, 10 operasi berbeda bersamaan, rollback ledger/hasil/audit/notifikasi, overflow, status akun tidak berubah.
- Browser red→green: route/link pemberian belum ada; kemudian selector alert diperjelas agar tidak bertabrakan dengan FieldError yang juga memakai role alert. `node web/scripts/test-stack.mjs tests/admin-credit-grant.spec.ts` lulus **1 sebelum restart + 1 sesudah restart + 1 outage**. Mencakup pencarian/pilihan, pemberian senyap, validasi pasangan, hasil tersimpan, respons hilang/reload/retry key sama, saldo/riwayat/inbox penerima, HTML inert, Axe dan mobile. Log `/tmp/opencode/atlas-grant-browser-green-2.log`.
- Dokumentasi README, `docs/credit-grants.md`, OpenAPI 0.20.0. Build web, `make check`, whitespace dan parsing/referensi OpenAPI (355 referensi lokal) lulus.
- Review awal: Standards **0 pelanggaran terdokumentasi**, **1 saran duplikasi TOTP fixture**; Spec **2 temuan** (saldo besar dibulatkan browser; key dibatasi byte alih-alih 128 karakter). Perbaikan memakai helper TOTP bersama, batas rune/char_length, dan field desimal exact tambahan tanpa mengganti tipe integer API lama. Tes HTTP tambahan membuktikan key 128 karakter non-ASCII dan nilai exact di hasil/retry/pencarian/detail/ledger/dashboard. Tes browser tambahan untuk saldo besar dan review ulang/full suite masih berlangsung.
- Regresi terarah Admin/Merchant Atlas/pembelian/inbox `go test -race ./tests -run '^(TestAdmin|TestAtlasMerchant|TestCreditPurchase|TestNotification)' -count=1 -timeout=10m` lulus (316,420 detik); log `/tmp/opencode/atlas-grant-regression.log`.
- Perbaikan presisi mengikuti red→green: key 128 karakter non-ASCII awalnya ditolak 400, lalu hasil exact belum tersedia; setelah perbaikan **9 tes HTTP/PostgreSQL dengan race detector lulus**. Browser boundary lebih dahulu membuktikan angka salah `9.007.199.254.742.492` dibanding nilai benar `9.007.199.254.742.491`; tampilan kemudian memakai BigInt atas field exact.
- Review ulang fresh-context setelah perbaikan: **Standards 0 temuan actionable; Spec 0 temuan**. Semua temuan awal terselesaikan. Review read-only, tanpa menjalankan suite. Regresi browser tiga perjalanan Admin/pembelian/pemberian dan full suite akhir masih berlangsung.
- Regresi browser setelah perbaikan `node web/scripts/test-stack.mjs tests/admin.spec.ts tests/credit-purchase.spec.ts tests/admin-credit-grant.spec.ts` **lulus 3 sebelum restart + 3 sesudah restart + 1 outage**. Termasuk validasi saldo besar tepat, reload hasil, dashboard penerima, dan helper TOTP bersama tanpa konflik counter. Log `/tmp/opencode/atlas-grant-browser-reviewed.log`. Full suite akhir `make test GO_TEST_TIMEOUT=60m` masih berjalan; tidak ada perubahan kode sesudah peluncuran.
- Full suite akhir `make test GO_TEST_TIMEOUT=60m` **lulus** setelah seluruh perbaikan review: Go vet, TypeScript, seluruh paket Go dengan race detector (HTTP/PostgreSQL **913,200 detik**), **47 tes browser sebelum restart + 47 sesudah restart + 1 outage = 95 eksekusi**. Perintah Go benar-benar memakai `-timeout=60m`; default Makefile tidak diubah. Harness membersihkan resource project tes. Log lokal `/tmp/opencode/atlas-notipay-20-full-test.log`. Tidak ada perubahan kode setelah suite diluncurkan; hanya catatan bukti ini.
