# Pemberian Kredit massal (tiket 21)

## Tampilan UX Desember 2026

Sebelum **Mulai batch**, UI menyebut lingkup penerima dan jumlah per penerima.
Untuk semua akun terverifikasi, jumlah final menunggu snapshot selesai, bukan
perkiraan dari hasil pencarian. Jumlah/alasan internal terpisah dari pesan inbox.
Progres tetap primer; hasil per penerima dan riwayat batch tersedia dalam dialog
tabel responsif. Memilih batch tersimpan menutup dialog dan membuka progresnya.
Kontrak snapshot/worker/key berikut tidak berubah. Bukti terkini:
[catatan UX](dashboard-merchant-contextual.md).

Admin → **Pemberian Kredit massal** (`/admin/kredit-massal`) mencari dan
menambahkan beberapa Pengguna, atau memilih **Semua terverifikasi**. Jumlah,
alasan internal wajib, serta pasangan judul/isi opsional mengikuti
[pemberian individual](credit-grants.md). Pesan sama untuk seluruh penerima.
Tanpa pesan tidak ada notifikasi. Kredit tetap saldo layanan, bukan pembelian.

## Snapshot tetap, HTTP terbatas

- `audience: selected`: 1–1.000 ID, diurutkan/dideduplikasi sebelum mengikat
  intent. Seluruh ID harus ada; satu ID tidak ditemukan menolak seluruh
  submit tanpa efek. JSON submit batch dibatasi 160 KiB untuk menampung
  hingga 1.000 ID (maksimal 128 byte per ID) dan pesan. Akun belum verifikasi,
  belum onboarding, diblokir, atau dibekukan boleh dipilih secara eksplisit.
- `audience: all_verified`: tanpa daftar ID. HTTP hanya menyimpan tindakan,
  `pg_current_snapshot()` dan batas sequence cohort, bukan menyalin semua
  penerima atau memposting saldo dalam transaksi HTTP panjang.
- Cohort append-only `verified_credit_recipients` merekam ID/email dan
  `pg_current_xact_id()` top-level saat akun pertama kali terverifikasi.
  Trigger mencakup verifikasi password dan Google, termasuk insert akun
  terverifikasi. Migrasi melakukan backfill akun lama. Timestamp aplikasi
  tidak dipakai sebagai bukti verifikasi sudah commit saat tindakan dimulai.
- Worker menyalin maksimal 100 record cohort per transaksi dan memeriksa
  `pg_visible_in_snapshot`. Verifikasi yang masih in-flight pada cut tetap
  dikecualikan sesudah commit, termasuk bila sequence-nya lebih rendah dari
  record yang sudah commit. Akun baru terverifikasi tidak menambah audience.
- Snapshot yang disimpan adalah nilai visibilitas transaksi biasa, **bukan**
  exported/live MVCC snapshot: tidak memerlukan transaksi terbuka, koneksi
  tertahan, atau vacuum pin. Nilai xid8 menghindari wraparound xid 32-bit.
- Sebelum snapshot selesai, `total`/`remaining` adalah jumlah sementara yang
  sudah disalin; UI melabelinya jelas. Setelah `snapshot_done: true`, total
  final tetap. Pembatasan akun yang berubah tidak menghapus penerima snapshot.

## Worker dan efek tepat sekali

Proses `notipay worker` menjalankan worker batch di samping worker pembayaran
dan webhook. Tidak ada HTTP provider, transport pesan luar, Redis, atau broker
dalam pemrosesan pemberian. Inbox menggunakan penyimpanan PostgreSQL yang sama.

Satu penerima per transaksi singkat:

1. Claim row penerima dengan `FOR UPDATE SKIP LOCKED`. Row lock menjadi claim
   sekaligus fence; tidak ada lease yang bisa kedaluwarsa di tengah HTTP luar.
2. Tambah signed balance dan ledger `admin_grant`, tulis notifikasi opsional,
   hasil sukses, audit penerima, serta counter batch dalam satu commit.
3. Primary key `(batch_id,user_id)`, source ledger unik
   `admin_grant/batch/<batch_id>/<user_id>`, serta source notifikasi stabil
   mencegah posting/pesan kedua.

Savepoint mempertahankan claim tetapi me-rollback seluruh efek penerima bila
posting, notifikasi, hasil, atau audit gagal. Hasil gagal menyimpan kode aman,
waktu, jumlah percobaan, dan waktu berikutnya; tidak menyimpan error PostgreSQL
mentah/kredensial. Alasan internal tetap pada batch dan audit sukses.
Kegagalan satu penerima tidak menghapus hasil penerima lain.

Crash/disconnect sebelum commit membatalkan claim dan semua efek, termasuk
counter. Sesudah commit, row sukses tidak dipilih lagi. Restart PostgreSQL/API/
worker tidak membutuhkan in-memory checkpoint. Snapshot cursor juga commit
bersama penerima yang baru disalin sehingga restart tidak melompati chunk.

Retry otomatis mulai 5 detik, eksponensial hingga 320 detik, tanpa menghapus
penerima setelah sejumlah percobaan. Perbaiki penyebabnya (misalnya saldo
overflow atau dependency database) lalu tunggu retry, atau tekan **Lanjutkan
penerima gagal** untuk menjadikannya eligible segera. Operasi resume berulang
tidak menyentuh penerima sukses dan tidak mengubah intent batch.

## HTTP, progres, pemulihan

Semua endpoint khusus sesi Admin aktif. Mutasi memerlukan Origin tepat,
menolak `Sec-Fetch-Site: cross-site`, dan tidak menerima API key pengguna.

- `POST /api/v1/admin/credit-batches`, `Idempotency-Key` wajib:
  `{audience, user_ids?, amount, reason, title?, body?}`.
  Pertama 201, retry intent sama 200; perubahan intent 409
  `idempotency_conflict`. Scope key terpisah dari pemberian individual.
- `GET /api/v1/admin/credit-batches[?cursor=…]`: 50 batch terbaru per halaman,
  keyset `(created_at,id)`; cursor adalah ID terakhir, termasuk saat timestamp
  sama. Riwayat memungkinkan pemulihan dari tab/perangkat berbeda.
- `GET /api/v1/admin/credit-batches/{id}`: alasan/pesan, status, dan counter
  atomik. `total = succeeded + failed + remaining` setiap saat.
  Status `snapshotting`, `running`, `completed`, `completed_with_errors`;
  status terakhir tetap dapat pulih lewat retry otomatis/manual.
- `GET /api/v1/admin/credit-batches/{id}/recipients[?cursor=…]`: maksimal 50
  hasil, keyset ID Pengguna eksklusif; status `pending|success|failed`, ID
  ledger, saldo exact string/null, attempts, error aman dan waktu retry/hasil.
  UI hanya menampilkan halaman pertama selama snapshot tumbuh; navigasi
  berikutnya diaktifkan setelah snapshot selesai agar batas keyset tetap.
- `POST /api/v1/admin/credit-batches/{id}/resume`: eligible-kan hasil gagal
  segera. Tidak membuat batch, tidak meresnapshot, tidak mengganti alasan.

Form menyimpan intent/key dalam sessionStorage **sebelum** submit dan mengunci
editing pada respons hilang/503/sesi kedaluwarsa/konflik. Reload dan submit
ulang memakai key/input sama. Setelah respons dipastikan, ID batch dibaca
ulang dari server; **Batch baru** membuat intent terpisah. Tanpa browser
storage, key tetap hanya selama form terbuka. Jangan menghapus intent tak
pasti tanpa merekonsiliasi riwayat batch terlebih dahulu.

Progres dibaca setiap 2 detik, bukan pemicu pekerjaan; halaman boleh ditutup.
Saldo penerima ditampilkan dari `balance_after_exact` melalui BigInt, tidak
dibulatkan lewat Number meskipun akumulasi melebihi safe-integer browser.

## Verifikasi

Seam yang disepakati: HTTP Go + PostgreSQL nyata + worker produksi yang
dikendalikan harness; browser Chromium melalui Caddy. SQL hanya menyiapkan
fixture, fault injection dan koordinasi gangguan, bukan assertion domain.

Tes `TestAdminCreditBatch*` mencakup deduplikasi, concurrent submit, otorisasi,
validasi, snapshot saat verifikasi berjalan, pagination, proses paralel,
rollback pada setiap write penerima, kill sebelum/sesudah commit, restart
snapshot parsial dan database, pesan opsional, saldo negatif/overflow/exact,
retry otomatis/manual, serta akurasi progres. Browser memulai kedua audience,
memulihkan submit kehilangan respons, reload hasil dan inspeksi pagination,
serta memeriksa aksesibilitas/mobile. Ini bukan bukti perangkat fisik lain
atau pengiriman pesan melalui email/WhatsApp.
