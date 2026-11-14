# 21: Pemberian Kredit massal yang dapat dilanjutkan

**What to build:** Admin memberikan Kredit kepada daftar Pengguna atau seluruh akun terverifikasi pada saat mulai, memantau progres, dan melanjutkan pekerjaan sesudah gangguan tanpa pemberian atau pesan ganda.

**Blocked by:** 20 — Pemberian Kredit individual dengan pesan opsional.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 121–125; Implementation Decisions 7–9, 12–14.

- [x] Form memilih beberapa Pengguna atau semua akun terverifikasi; daftar penerima disnapshot pada awal tindakan dan tidak berubah ketika akun baru terverifikasi.
- [x] Daftar pilihan dideduplikasi. Penerima yang memang termasuk snapshot tidak hilang hanya karena proses dijalankan bertahap.
- [x] Jumlah, alasan internal, serta pasangan pesan opsional mengikuti aturan individual; pesan sama untuk seluruh penerima batch.
- [x] Tindakan dan penerima tersimpan di PostgreSQL. Worker memproses bertahap dengan hasil per penerima dan constraint unik tindakan/penerima.
- [x] Posting, hasil penerima, dan notifikasi dibuat atomik; crash sebelum/sesudah commit tidak menyebabkan kredit ulang. Retry submit batch dengan identitas operasi sama tidak membuat batch baru.
- [x] Dashboard menampilkan total, selesai, gagal, sisa, dan detail hasil berhalaman. Kegagalan satu penerima tidak menghilangkan hasil penerima lain.
- [x] Pekerjaan dapat dilanjutkan setelah restart atau kegagalan terpulihkan dengan hanya mengerjakan penerima yang belum berhasil. Alasan/audit batch dan hasil tetap dapat ditelusuri.
- [x] Tidak memuat seluruh volume penerima besar dalam satu transaksi HTTP panjang; proses persisten tidak membutuhkan Redis/broker.
- [x] Tes PostgreSQL/worker membuktikan snapshot saat registrasi berjalan, deduplikasi daftar, parallel claim, restart di beberapa titik, pesan opsional, dan akurasi progres. Browser membuktikan mulai batch dan inspeksi hasil.

## Comments

### Implementasi — 2026-11-14

- Baseline bersih `5a2048c70f7166fbd27556efcf43a9dab7955ab3`. Pengguna menyetujui seam HTTP Go + PostgreSQL nyata + worker produksi, dan browser melalui Caddy. Instruksi eksplisit: full suite akhir `make test GO_TEST_TIMEOUT=60m`; default Makefile tidak diubah.
- `/admin/kredit-massal`: pilihan beberapa Pengguna atau semua terverifikasi, pencarian/daftar terdeduplikasi, pesan opsional bersama, intent/key tersimpan sebelum submit, pemulihan respons hilang/reload, progres dan hasil per 50 penerima, serta riwayat batch persisten.
- PostgreSQL menyimpan batch, snapshot visibilitas transaksi, cursor cohort, penerima unik, hasil/counter dan retry. Cohort append-only diproduksi trigger verifikasi password/Google dengan xid8 top-level; worker membangun snapshot per 100 record tanpa transaksi HTTP panjang atau exported snapshot/vacuum pin. Verifikasi yang masih in-flight pada cut dikecualikan walaupun sequence lebih rendah dari record committed; timestamp aplikasi tidak digunakan.
- Worker `notipay worker` memakai claim row lock/`SKIP LOCKED`, savepoint untuk mengisolasi kegagalan, dan commit atomik ledger/saldo/hasil/notifikasi/audit/counter. Sukses tidak diproses ulang; retry gagal otomatis 5–320 detik atau dipercepat lewat resume. Browser harness memakai worker batch produksi yang sama, berdampingan dengan adapter provider sintetis; adapter Shopee nyata tetap tidak dijalankan terhadap fixture.
- Bukti red→green awal: submit batch masih 404; worker belum memproses; pilihan semua belum diterima; riwayat batch masih 405; batas JSON 16 KiB menolak daftar 1.000 ID. Endpoint, worker, snapshot bertahap, riwayat dan decoder khusus submit 160 KiB kemudian ditambahkan. Batas JSON endpoint lain tetap 16 KiB.
- Tes terarah mencakup 12 submit serentak, konflik intent, key 128 karakter Unicode, deduplikasi, otorisasi/Origin/expiry, snapshot 206 penerima/5 halaman, verifikasi in-flight, kill proses di ledger/notifikasi/hasil/audit dan sesudah commit, dua worker paralel, rollback setiap write penerima, restart PostgreSQL saat snapshot baru 100/205 penerima, retry otomatis/manual, pesan opsional, saldo negatif/overflow/exact. Assertion domain melalui HTTP; SQL hanya fixture/fault injection/koordinasi gangguan.
- `make check`, build web, whitespace, serta parsing OpenAPI dan **386 referensi lokal** lulus. Tes HTTP terbaru, browser/regresi, dua review terpisah dan full suite akhir masih berlangsung.
- Review awal: Standards menemukan empty state yang belum eksplisit dan duplikasi validasi pemberian; Spec menemukan cursor halaman hasil bisa bergeser saat snapshot tumbuh. Perbaikan memakai `Empty`, satu validator isi/key bersama individual/massal, dan menunda halaman berikutnya hingga `snapshot_done`. Fence progres dibaca sebelum halaman hasil agar respons halaman lama tidak mengaktifkan pagination final. Browser fixture memperlambat chunk snapshot nyata untuk memverifikasi tombol belum aktif.
- Review ulang Spec: **0 temuan**. Standards mengonfirmasi perbaikan awal dan menemukan guard/loading pagination riwayat belum ada; kini memakai in-flight ref/state, status loading dan tombol disabled. Ditambahkan perjalanan browser dengan 51 submit batch nyata serta request pagination asli ditahan untuk membuktikan double-click hanya satu request dan tidak menggandakan hasil. Verifikasi review terakhir dan tes browser tambahan masih berlangsung.
- Regresi terarah individual/inbox/verifikasi `go test -race ./tests -run '^(TestAdminCreditGrant|TestNotification|TestVerificationPosts)' -count=1 -timeout=10m` **lulus** (192,611 detik). Batch+individual setelah validator bersama **lulus** (318,970 detik); tambahan tes audience kosong, rollback audit pembuatan dan 54 batch bertimestamp sama/dua halaman juga lulus.
- Browser regresi setelah perbaikan snapshot/empty/validator `node web/scripts/test-stack.mjs tests/admin.spec.ts tests/admin-credit-grant.spec.ts tests/zz-admin-credit-batch.spec.ts` **lulus 3 sebelum restart + 3 sesudah restart + 1 outage**; log `/tmp/opencode/atlas-batch-browser-reviewed.log`. Perubahan guard riwayat sesudahnya sedang diuji terarah sebelum full suite akhir.
- Verifikasi akhir review read-only: **Standards 0 temuan tersisa; Spec 0 temuan**. Guard/loading riwayat dikonfirmasi selesai tanpa regresi baru. Tes browser terakhir `node web/scripts/test-stack.mjs tests/zz-admin-credit-batch.spec.ts` **lulus 1 sebelum restart + 1 sesudah restart + 1 outage**, termasuk 51 batch melalui HTTP, double-click hanya satu request asli, loading/disabled, dan hasil tanpa duplikasi; log `/tmp/opencode/atlas-batch-browser-history.log`.
- Full suite akhir `make test GO_TEST_TIMEOUT=60m` **lulus** setelah semua perbaikan review: Go vet, TypeScript, seluruh paket Go dengan race detector (HTTP/PostgreSQL **1079,959 detik**), **48 tes browser sebelum restart + 48 sesudah restart + 1 outage = 97 eksekusi**. Log membuktikan `go test -race ./... -count=1 -timeout=60m`; default Makefile tidak diubah. Harness membersihkan resource project tes. Log lokal `/tmp/opencode/atlas-notipay-21-full-test.log`. Tidak ada perubahan kode sesudah full suite dimulai; hanya catatan bukti dan checklist ini.
