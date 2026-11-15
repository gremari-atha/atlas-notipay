# 26: Ringkasan dan diagnostik operasional Admin

**What to build:** Admin menelusuri keadaan platform, transaksi, koneksi, pekerjaan, pemberian Kredit, dan audit melalui dashboard operasional. Pengguna mendapat ringkasan notifikasi bila webhook Merchant-nya tetap gagal setelah retry selesai.

**Blocked by:** 10 — Pembayaran end-to-end melalui ShopeePay nyata; 17 — Pemulihan pengiriman webhook; 21 — Pemberian Kredit massal yang dapat dilanjutkan; 22 — Penyesuaian Kredit dan penyelesaian top-up expired; 23 — Blokir transaksi dan pembekuan akun; 24 — Pengaturan tarif dan expiry global.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 108, 115, 124–126; Implementation Decisions 7–9, 11–14.

- [x] Ringkasan Admin menampilkan Pengguna, pembayaran, pembelian Kredit, biaya layanan, dan masalah operasional dari data persisten, dengan pembedaan nominal/jenis aktivitas yang benar.
- [x] Admin dapat mencari pembayaran biasa/top-up dan melihat snapshot, bukti provider, posting Kredit, penyesuaian, event/run webhook, serta hubungan sumbernya tanpa mengubah status final.
- [x] Halaman Operasional menampilkan kondisi koneksi, waktu upaya/keberhasilan terakhir, error tersanitasi, pekerjaan due/running/retry, serta hasil batch pemberian. Bukan dashboard token mentah.
- [x] Navigasi menghubungkan pengguna, transaksi, Merchant Atlas, penyesuaian, batch, dan pengaturan melalui halaman fitur yang sudah ada; daftar besar berhalaman dan berfilter.
- [x] Audit terpadu menampilkan actor, tindakan, sasaran, waktu, alasan, dan hasil dari operasi yang sudah diimplementasikan. Tidak menggandakan audit lama atau memuat secret dalam detail before/after.
- [x] Run webhook yang gagal setelah deadline menghasilkan notifikasi Pengguna terkelompok per Merchant dalam jendela satu jam dengan jumlah dan tautan kegagalan. Tick/retry job ringkasan tidak menggandakan notifikasi.
- [x] Kegagalan sementara sebelum akhir run tidak langsung dilabeli gagal final. Replay manual dan pemulihan tujuan tetap dapat ditelusuri dari event yang sama.
- [x] Informasi diagnostik provider nyata dari tiket 10 memakai sumber data yang sama dengan keputusan worker; data sintetik tidak diberi label hasil provider live.
- [x] API Admin memerlukan sesi Admin dan tidak mengekspos kredensial provider, secret webhook, token sesi, atau konfigurasi TOTP utuh.
- [x] Tes HTTP/PostgreSQL membuktikan agregasi lintas jenis, audit, pagination, sanitasi, dan pengelompokan notifikasi pada run gagal bersamaan. Browser membuktikan penyelidikan dari ringkasan ke sumber masalah dan inbox penerima.

## Comments

### Implementasi — 2026-11-15

- Baseline bersih `b24506daf954b19a55cfcb43a274d4c3b6cf17ec`, branch `main`. Seam yang disetujui: HTTP Go/PostgreSQL nyata, worker produksi dengan waktu/transport terkontrol, dan perjalanan browser melalui Caddy. Tidak ada klaim verifikasi pembayaran Shopee live oleh agen.
- Ringkasan seluruh waktu memakai snapshot PostgreSQL; nominal pokok/total sukses pelanggan dan pembelian Kredit dipisah dari posting biaya, pemberian, bonus, serta penyesuaian. Total nominal dikirim sebagai string decimal exact, bukan penjumlahan preview browser.
- Penyelidikan transaksi menautkan identitas, snapshot, bukti otomatis, penyesuaian manual, posting, dan event immutable. Koneksi memakai diagnostik worker yang sama beserta sumber adapter/retensi; waktu klaim upaya, hasil terakhir, sukses terakhir, dan gagal terakhir dipersistenkan. Daftar transaksi/koneksi/job/audit/riwayat Kredit berhalaman 50; run webhook 20. Audit memakai tabel lama, tanpa duplikasi.
- Job ringkasan memproses maksimal 100 run gagal final per tick dengan row lock `SKIP LOCKED`. Marker run dan upsert inbox `(user_id,source_id)` commit bersama; bucket adalah jam UTC deadline per Merchant, bukan waktu restart. Tambahan kegagalan memperbarui jumlah tanpa mereset tanda dibaca; replay sukses mempertahankan kegagalan run historis. Link pemilik menuju daftar kegagalan terotorisasi.
- TDD red→green mencakup agregasi lintas jenis, pencarian/pagination, diagnostik worker, bukti manual terpisah, upaya in-flight, waktu gagal setelah recovery, serta riwayat Kredit di luar 100 entri. Sepuluh tes terfokus utama lulus dengan race detector; tiga tes koreksi/incremental (timestamp, pagination Kredit, update ringkasan yang sudah dibaca) juga lulus dengan race detector.
- `make check`, pemeriksaan whitespace, dan parsing OpenAPI 3.1 beserta seluruh referensi lokal lulus (67 path). Browser penyelidikan dan inbox lulus sebelum/sesudah restart serta outage; perjalanan tambahan riwayat Kredit diuji ulang setelah koreksi review.

#### Review Standards

- Tidak ditemukan pelanggaran standar terdokumentasi atau konflik ADR. Satu catatan heuristik nonblocking: encode/decode cursor waktu+ID Admin dan webhook memiliki bentuk mirip. Validasi/batas endpoint sengaja tetap lokal pada perubahan ini; tidak memperluas refactor ke seluruh cursor lama.

#### Review Spec

- Dua temuan P2 diperbaiki: persistensi `last_failure_at` yang bertahan sesudah recovery, dan riwayat Kredit pengguna berhalaman/filter melampaui preview 100 entri. Review ulang menyatakan tidak ada temuan actionable atau scope creep pada koreksi.
- Suite penuh akhir dijalankan memakai `make test GO_TEST_TIMEOUT=90m` dengan batas eksekusi 90 menit sesuai permintaan; hasil akhir dicatat setelah selesai.
- Suite penuh pertama: seluruh paket Go/race lulus, HTTP/PostgreSQL **1379,184 detik**; browser **54 lulus/2 gagal**. Dua tes lama menemukan tautan fitur ganda dari navigasi legacy dan navigasi baru. Repro terfokus kedua tes gagal dengan gejala identik (`/tmp/opencode/atlas-26-navigation-red.log`). Perbaikan menyatukan navigasi produksi dan mempertahankan seluruh nama/tujuan fitur lama, tanpa melonggarkan locator. Review ulang menyatakan tidak ada regresi navigasi; `make check` lulus. Suite penuh akan diulang sesudah verifikasi terfokus koreksi.
- Koreksi navigasi lulus dalam tiga tes browser terkait (pemberian, penyesuaian, operasional) **3 sebelum restart + 3 sesudah restart + 1 outage**, log `/tmp/opencode/atlas-26-navigation-green.log`.
- **Suite penuh final lulus**: `make test GO_TEST_TIMEOUT=90m`, batas eksekusi 90 menit; Go vet/TypeScript dan seluruh paket Go/race lulus (HTTP/PostgreSQL **1683,030 detik**), browser **56 sebelum restart + 56 sesudah restart + 1 outage = 113 eksekusi**. Log `/tmp/opencode/atlas-26-full-test-final.log`. Timeout default Makefile tidak diubah. Setelah hasil final hanya bukti tiket ini ditambahkan; tidak ada perubahan implementasi/tes. Harness membersihkan resource tes.
