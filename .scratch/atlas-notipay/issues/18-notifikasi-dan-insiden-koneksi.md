# 18: Inbox notifikasi dan insiden koneksi

**What to build:** Pengguna melihat notifikasi operasional melalui inbox dan lonceng, menandainya dibaca, serta memperoleh satu pesan per insiden token dan pesan saat koneksi benar-benar pulih atau saldo menjadi negatif.

**Blocked by:** 09 — Kenali pembayaran dan potong biaya tepat sekali.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 103–107, 109; Implementation Decisions 7–9, 12–13. Pemicu pembelian/pemberian/pembatasan dan ringkasan webhook dilengkapi oleh tiket fitur masing-masing.

- [x] Notifikasi persisten memiliki jenis, judul, isi, waktu, read state, tautan objek, serta identitas deduplikasi yang dapat digunakan pemicu berikutnya.
- [x] Inbox menyediakan daftar berhalaman, filter belum dibaca, tandai satu dan semua dibaca. Header menampilkan unread count yang konsisten dengan daftar.
- [x] Jumlah notifikasi diperbarui tiap 30 detik saat dashboard aktif dan segera saat tab kembali terlihat. Polling ini tidak memicu provider.
- [x] Penolakan kredensial terkonfirmasi memulai satu insiden/notifikasi, bukan pesan per tick. Token baru yang tetap ditolak tidak memulai spam insiden baru sebelum pemulihan.
- [x] Notifikasi pulih hanya muncul setelah provider/adapter berhasil diakses, bukan saat token disimpan. Gangguan sementara tidak diberi judul token invalid.
- [x] Status koneksi yang perlu diperbaiki dan tautannya dapat dilihat dari dashboard; inbox memakai sumber insiden yang sama dengan worker, bukan interpretasi ulang di browser.
- [x] Saldo melintasi dari tidak negatif ke negatif menghasilkan satu notifikasi bersama commit posting. Saldo yang tetap negatif tidak menghasilkan notifikasi per biaya berikutnya.
- [x] Tidak ada notifikasi individual untuk setiap sukses pembayaran pelanggan. Tidak mengirim email operasional tambahan.
- [x] Read/unread, daftar, dan tautan objek tunduk pada kepemilikan akun. Objek arsip atau data diagnostik yang nanti dibersihkan memiliki tampilan yang jelas.
- [x] Tes HTTP/PostgreSQL membuktikan deduplikasi/retry/concurrency, pulih nyata, crossing saldo, isolasi, serta read-all. Browser membuktikan inbox, badge, filter, dan interval terkontrol.

## Comments

### Implementasi — 2026-11-14

- Baseline bersih `cf5b6d2475d859867614caae1f19f339f3196b45`; Pengguna menyetujui seam HTTP Go + PostgreSQL nyata + worker produksi/provider/waktu terkontrol, serta browser melalui stack nyata. Full suite akhir memakai `make test GO_TEST_TIMEOUT=60m` sesuai permintaan, tanpa mengubah default Makefile.
- API sesi `/api/v1/dashboard/notifications`: daftar keyset 20 item, filter unread, count, tandai satu/semua dengan Origin tepat. Repeatable-read menyatukan daftar/count; read-all satu statement meliputi semua halaman, retry aman. Target dibentuk ulang dari objek milik pemanggil; arsip diberi label, target hilang/asing tidak diberi link. Teks pesan tidak diinterpretasikan sebagai HTML.
- Migrasi 016 menyimpan satu insiden kredensial terbuka per koneksi (unique index parsial), memproyeksikan insiden yang sama ke dashboard/detail, dan memberi backfill untuk kredensial yang sudah ditolak. Worker menerapkan insiden/notifikasi bersama status/penjadwalan dalam commit terfence. Rotasi yang ditolak/gangguan sementara tidak membuka spam insiden; penutupan dan pesan pulih menunggu akses lengkap berhasil, juga bila tidak ada kandidat pembayaran. Koneksi idle tetap tidak dipoll.
- `notification.Record` menerima transaksi domain dan sumber operasi stabil dengan deduplikasi `(user_id,source_id)`, dapat dipakai pemicu fitur berikutnya. Posting saldo memakai helper yang sama; crossing nonnegatif→negatif atomik dengan settlement, saldo tetap negatif tidak memberi pesan per biaya. Tidak ada email operasional atau notifikasi sukses pembayaran pelanggan.
- `/notifikasi` dan lonceng header menyediakan read/filter/pagination/loading/empty/error. Inbox menyuplai badge dari respons daftar yang sama, tanpa polling count tandingan. Refresh 30 detik saat tab terlihat, segera saat kembali; fetch lama dibatalkan pada perubahan/hidden/unmount. Dashboard menampilkan insiden terbuka dan tautan form koneksi.
- Red→green tercatat untuk endpoint inbox (404), notifikasi insiden pertama (belum ada), metadata target objek (kolom belum ada), serta browser lonceng (belum ada). `go test -race ./tests -run '^TestNotification|^TestSettlementConcurrentFees' -count=1 -timeout=15m` lulus **6 tes**: restart/read-all/isolasi/Origin/credential type/freeze, worker concurrent, rotasi ditolak/temporary/pulih nyata, rollback insiden dan recovery, stale result terfence, link arsip/asing/hilang/unsafe, crossing negatif bersama rollback/concurrency serta biaya berikutnya saat tetap negatif.
- Browser terarah `node web/scripts/test-stack.mjs notification.spec.ts` lulus **2 sebelum restart + 2 sesudah restart + 1 outage**: insiden dari worker sintetis, lonceng, interval 30 detik/hidden/visible/keluar dashboard, read/filter/read-all, perbaikan token dan recovery nyata, pagination 23 pesan, plain text, target tidak tersedia, kegagalan fetch dan pemulihan, Axe dan lebar 360/1440. Fixture bukan bukti Shopee live.
- README, `docs/notifications.md`, dan OpenAPI 0.18.0 mendokumentasikan kontrak dan extension point. `make check`, build web, diff whitespace, serta lint OpenAPI lulus (dua pengecualian dan 33 warning lama tetap).
- Review awal Standards: tidak ada pelanggaran aturan; satu saran maintainability untuk parameter string berurutan dan parsing link pada interface produsen. Diperbaiki menjadi input `Message` bernama dengan `Target{Type,ID}` bertipe; hanya proyeksi inbox membentuk URL. Kolom link lama dipertahankan untuk migrasi. Review Spec awal: 0 temuan. Sesudah perbaikan, 6 tes Go terarah dan browser 2+2+1 diulang lulus; review Standards dan Spec ulang masing-masing **0 temuan actionable**.
- Full suite akhir `make test GO_TEST_TIMEOUT=60m` **lulus** sesudah perbaikan review: Go vet, TypeScript, seluruh paket Go dengan race detector (HTTP/PostgreSQL **1147,658 detik**), **45 tes browser sebelum restart + 45 sesudah restart + 1 outage = 91 eksekusi**. Harness membersihkan resource project tes. Log lokal: `/tmp/opencode/atlas-notipay-18-full-test.log`.
