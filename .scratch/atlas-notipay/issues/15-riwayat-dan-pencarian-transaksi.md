# 15: Pencarian dan riwayat transaksi

**What to build:** Pengguna dan integrator mencari pembayaran dengan filter serta pagination yang konsisten, kemudian melihat snapshot, status, dan bukti pencocokan yang tersedia tanpa mengakses data akun lain.

**Blocked by:** 14 — API pembuatan pembayaran dua mode.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 60, 76, 89; Implementation Decisions 9–10 dan 13. Bukti sukses ditampilkan bila ada; daftar dapat dibuktikan dengan transaksi pending/expired sehingga tiket 09 bukan blocker tambahan.

- [x] Dashboard dan API menyediakan filter Merchant, status, rentang waktu, ID transaksi, dan reference ID; pencarian tidak mensyaratkan referensi unik.
- [x] Pagination berbatas dengan urutan/cursor stabil bekerja ketika transaksi baru masuk di antara request; halaman tidak memuat seluruh riwayat ke memori.
- [x] Detail menampilkan Nominal pokok, Kode unik, Total pembayaran, tarif/biaya snapshot, deadline, mode, referensi, dan informasi Merchant historis.
- [x] Bukti Transaksi provider yang dikaitkan ditampilkan sebagai referensi terotorisasi bila tersedia, tanpa kredensial atau respons mentah berlebihan. Kondisi belum ada bukti dibedakan dari error baca.
- [x] Tindakan salin link/payload menggunakan snapshot hasil asli dan menjelaskan status/expiry; tidak membuat transaksi atau kode baru.
- [x] Loading, kosong, tidak ditemukan, error, serta filter aktif dapat dipahami di layar mobile/desktop. Data privat tidak masuk proyeksi halaman pembayaran publik.
- [x] Filter/otorisasi dijalankan backend dan didukung query/index yang sesuai. Tidak ada pencarian lintas akun melalui ID atau cursor akun lain.
- [x] Kontrak list diperbarui pada OpenAPI. Tes HTTP/PostgreSQL mencakup kombinasi filter, pagination saat ada insert, referensi duplikat, dan isolasi; browser membuktikan pencarian/detail/copy.

## Comments

### Implementasi — 2026-11-14

- Pengguna mengonfirmasi seam HTTP Go + PostgreSQL nyata dan browser sebelum TDD. Baseline clean `81e62dfb7e19796a51fa0d8daae0c6c0998c759d`; review memakai working-tree diff terhadap baseline, termasuk file baru.
- `GET /api/v1/transactions` (Bearer) dan `GET /api/v1/dashboard/transactions` (sesi) memakai satu interface domain untuk filter tepat `merchant_code`, `status`, `id`, `reference_id`, serta rentang waktu dibuat inklusif `created_from` / eksklusif `created_before`. Referensi tetap tidak unik. Unknown/repeated parameter, waktu/rentang tidak valid, limit di luar 1–100, dan cursor invalid menjadi `validation_error`.
- Urutan `(created_at,id)` descending memakai keyset, `LIMIT limit+1`, default 50/maksimum 100; bukan OFFSET atau pemuatan seluruh riwayat. Cursor opaque terikat filter dan mengacu anchor immutable yang dicari ulang dengan kepemilikan pemanggil. Anchor akun lain/tidak ada ditolak sama; cursor bertahan setelah restart/perubahan status. Status bukan snapshot beku. Migrasi 013 menambah index pemilik/status, pemilik/kode Merchant snapshot, dan pemilik/referensi snapshot dengan urutan waktu/ID.
- Halaman `/transaksi` menampilkan 10 item per halaman dengan filter aktif, waktu input WIB eksplisit, navigasi sebelumnya/berikutnya, loading, hasil kosong, error dan retry. Dashboard menautkan riwayat. Detail menampilkan mode/referensi/identitas Merchant historis dan membedakan bukti belum dikaitkan dari error baca. Not-found menjadi hasil eksplisit terpisah dari gangguan layanan, bukan pencocokan pesan error.
- Salin link/payload memakai snapshot asli dan menjelaskan status/finalitas/tenggat tanpa membuat transaksi, mengalokasikan nominal, atau memperpanjang waktu. Bukti provider memakai proyeksi normalized yang sudah terotorisasi; ID string tetap mempertahankan leading zero/presisi. Proyeksi publik tetap terpisah tanpa metadata, referensi privat, biaya, atau bukti provider.
- TDD membuktikan red list masih 405, cursor belum tersedia, Allow belum mengiklankan GET/POST, dan tautan riwayat browser belum ada sebelum implementasi terkait. Tujuh tes HTTP riwayat terakhir lulus dengan `-race`: kombinasi filter/referensi duplikat, tie timestamp + insert + restart, 101 record berbatas, invalid filter/cursor/isolasi/freeze, snapshot expired/error baca, bukti sukses privat melalui worker sintetis, batas waktu/Merchant dan status expired/verifying. Fixture sintetis bukan bukti pembayaran Shopee live.
- Browser terarah lulus sebelum dan sesudah restart: pencarian/detail/copy, duplicate reference, pagination, kosong/not-found, aksesibilitas dan viewport 360/1440. Tes ditambah transport tertunda/503/retry dan serialisasi waktu WIB. Satu pengulangan berhenti sebelum tes karena race startup fixture PostgreSQL (API sempat gagal migrasi lalu restart berhasil), bukan assertion fitur; verifikasi lengkap dijalankan berurutan.
- Review Standards: satu pelanggaran tes (menghitung request) diperbaiki menjadi pembandingan ID riwayat melalui HTTP. Catatan nama collection, error berbasis pesan, tipe filter, dan duplikasi validator juga diperbaiki. Review Spec: tidak ada blocker tiket 15; cakupan ledger Kredit Story 89 yang lebih luas tetap milik tiket lanjutan, bukan perluasan pekerjaan ini.
- OpenAPI 0.15.0 dan `docs/payment-api.md` mendokumentasikan filter/cursor/batas dan otorisasi. Lint OpenAPI valid dengan dua pengecualian lama (`no-empty-servers`, `security-defined`); 33 warning dokumentasi lama tetap ada. `make check` dan `git diff --check` lulus.
- Review akhir setelah perbaikan: **Standards: 0 pelanggaran/catatan actionable tersisa; Spec: 0 blocker tiket 15**.
- Percobaan `make test` pertama mencapai batas kumulatif paket Go 30 menit saat membangun binary fixture tes lease, tanpa laporan assertion gagal. Tes lease itu sendiri lulus terpisah sekitar 10 detik dan build sekitar 1 detik; tidak mengubah harness atau timeout bawaan repo. Pengulangan lengkap `make test GO_TEST_TIMEOUT=60m` **lulus**: Go vet, TypeScript, seluruh paket Go dengan race detector (paket HTTP/PostgreSQL 748,161 detik), 41 tes browser sebelum restart + 41 sesudah restart + 1 outage (**83 eksekusi**). Tes browser riwayat final juga membuktikan WIB, loading/503/retry, dan hasil riwayat tidak bertambah setelah copy. Harness membersihkan container/network/volume project tes; `git diff --cached --check` lulus.
