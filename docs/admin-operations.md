# Ringkasan dan diagnostik Admin

## Tampilan UX Desember 2026

Daftar investigasi memakai tabel desktop/item mobile. Filter/cursor efektif
tersimpan dalam URL dan dipulihkan setelah Back/reload. Detail baca-saja membuka
dialog, tidak memperbesar baris tabel. Operasional menampilkan satu tab area kerja,
mempertahankan pilihannya dalam parameter `area`, dan memisahkan
parameter per kelompok; mengganti filter kembali ke awal. Cursor tetap opaque,
tanpa total hasil/sorting global baru. Audit menyediakan pilihan tindakan
Indonesia dan input kode tepat lanjutan; kode asli/hasil/alasan tetap di rincian.
Tautan dari daftar membuka sumber, sedangkan alur Transaksi → Pengguna →
pemberian → kembali menjaga konteks. Lihat [catatan UX](dashboard-merchant-contextual.md) untuk
verifikasi baru; kontrak backend dan hasil historis berikut tetap berlaku.

`/admin` menampilkan agregasi seluruh waktu dari satu snapshot PostgreSQL, bukan
jumlah dari preview terbatas. Pembayaran pelanggan dan pembelian Kredit dipisah:
nominal pokok/total hanya menjumlahkan yang sukses; jumlah permintaan mencakup
semua status. Biaya layanan berasal dari posting ledger, bukan estimasi transaksi
pending. Pemberian Admin (termasuk batch), bonus pendaftaran, dan penyesuaian bersih
tidak dianggap pembelian atau pendapatan. Semua total nominal dikirim sebagai
string decimal `*_exact` agar agregasi tidak kehilangan presisi di browser.

## Penyelidikan

- `/admin/transaksi`: pencarian lintas pengguna/jenis berdasarkan email (substring
  literal, case-insensitive), ID transaksi/Pengguna, atau Reference ID tepat.
  Filter `kind`, `status` (`active` = pending + verifying), `user_id`, dan
  `connection_id` digabungkan. 50 hasil per halaman, terbaru dahulu.
- `/admin/transaksi/{id}`: snapshot historis, status/version terkini, identitas
  pengguna/Merchant/koneksi, bukti pencocokan otomatis, posting Kredit dan
  penyesuaian manual tertaut, serta event immutable. Penyesuaian pembelian expired
  tidak mengubah status expired atau menyamar sebagai bukti settlement otomatis.
- Run/upaya webhook dibaca terpisah lewat `/api/v1/admin/webhook-runs`, maksimal
  20 run per halaman. Filter event/transaksi/Merchant/Pengguna/status tersedia.
  Replay menggunakan event ID/body lama dengan run baru dan deadline tersendiri;
  kegagalan run sebelumnya tetap terlihat. Admin tidak memperoleh mutasi status
  final atau bypass pengiriman lewat halaman diagnostik.
- Detail pengguna menghubungkan riwayat Kredit berhalaman/filter jenis lewat
  `/api/v1/admin/users/{id}/credits` (50 posting per halaman), termasuk posting
  lama di luar preview kompatibilitas 100 entri. Transaksi/penyesuaian tertaut
  dapat dibuka dari posting.

## Operasional

`/admin/operasional` menghubungkan koneksi, antrean pekerjaan, webhook dan hasil
batch dengan fitur pengguna, transaksi, Merchant Atlas, batch, penyesuaian dan
pengaturan yang sudah ada.

- Koneksi: 50 per halaman, filter ID/email/Pengguna dan kondisi. `problem` juga
  mencakup insiden kredensial terbuka setelah rotasi, walaupun status `untested`.
- `last_attempt_at` berasal dari klaim job worker, termasuk upaya yang masih
  berjalan atau terinterupsi. `last_checked_at` adalah waktu hasil upaya worker terakhir; `last_success_at`
  dipersistenkan oleh worker pada commit akses berhasil, tetap tersedia sesudah
  kegagalan berikutnya. `last_failure_at` menyimpan waktu gagal terakhir meski
  sudah pulih; kode `last_failure` tetap menjelaskan hasil terkini. Koneksi lama
  hanya dibackfill bila hasil terakhir memang sesuai; jangan
  mengarang waktu keberhasilan dari status gagal atau waktu token disimpan.
- Diagnostik menggunakan `provider_connection_details.active_diagnostic`, sumber
  yang sama dengan detail transaksi/hasil worker dan retensi tujuh hari yang
   sudah ada. Payload historis dipertahankan sampai retensi; adapter GoPay saat
   ini tidak menghasilkan payload diagnostik tersebut. Transport sintetik tidak
   diberi label live. Tidak ada klaim verifikasi provider nyata oleh agen.
- Tidak ada token mentah/terenkripsi, secret webhook, signature, sesi atau
  konfigurasi TOTP dalam DTO operasional. Detail provider tetap proyeksi allowlist
  adapter; URL attempt menghilangkan userinfo, query, dan fragment; outcome hanya
  kode terklasifikasi, tanpa body/error transport mentah.
- Pekerjaan: 50 per halaman; jenis `connection`, `deadline`, `webhook`, `batch`,
  `webhook_summary`, `retention`. Status `running` hanya untuk lease belum kedaluwarsa;
  `retry` berarti pernah gagal/menunggu percobaan selanjutnya, `due` siap,
  `scheduled` belum jatuh tempo, `paused` kredensial ditolak, `idle` tidak memiliki
  pembayaran aktif. Pekerjaan batch/deadline singkat menggunakan transaksi/row
  lock, bukan lease yang diada-adakan; daftar adalah keadaan antrean, bukan
  heartbeat proses. Due time dan jumlah upaya disertakan.
  [Retensi](retention.md) menyertakan `last_completed_at`, `last_cleaned`,
  `total_cleaned`; `attempts` adalah jumlah batch berhasil untuk jenis ini.

## Audit terpadu

`/admin/audit` membaca **tabel audit yang sama**, tidak membuat duplikasi. Maksimal
50 per halaman, urutan ID turun; filter kode tindakan dan ID sasaran tepat.
Actor, tindakan, sasaran, waktu, alasan internal dan hasil berasal dari operasi
yang sudah menerbitkannya (TOTP CLI, Merchant Atlas, pengaturan, pembatasan akun,
pemberian individual/batch dan penyesuaian). Detail before/after mentah tidak
ditambahkan. Jangan memasukkan kredensial ke alasan internal atau teks bebas.
Dashboard menampilkan tiga aktivitas terbaru dan tautan ke Audit lengkap.
DTO dashboard tetap kompatibel, tetapi daftar panjang tidak ditampilkan pada halaman awal.

## Ringkasan webhook di inbox

Worker pengiriman menjalankan job ringkasan setelah klaim/pengiriman. Hanya
`webhook_runs.status=failed` yang dihitung; error sementara sebelum deadline tidak
menghasilkan notifikasi. Bucket tetap **awal jam UTC dari deadline run**, interval
`[jam, jam+1 jam)`, per Merchant. Restart terlambat tidak memindahkan bucket.

Satu notifikasi `webhook_failed` menyimpan jumlah run (bukan jumlah pembayaran
unik), dan tautan `/webhook-gagal?merchant_id=…&window=…`. Daftar hanya mengizinkan
pemilik Merchant, termasuk Merchant arsip. Setiap job mengambil maksimal 100 run
belum diringkas dengan `SKIP LOCKED`; marker run dan upsert notifikasi unik
`(user_id,source_id)` commit bersama. Worker bersamaan, restart dan retry tidak
menggandakan hitungan/notifikasi. Kegagalan tambahan dalam bucket yang sama
memperbarui jumlah tanpa membuat item baru atau mereset tanda dibaca. Jam deadline
berikutnya membuat item baru. Run manual yang gagal juga dihitung pada deadline
sendiri; pemulihan yang sukses tidak menghapus kegagalan historis.

`GET /api/v1/dashboard/webhook-failures` memerlukan sesi Pengguna terverifikasi
dan onboarding, `merchant_id`, serta `window` opsional (RFC3339 awal jam). 20 run
per halaman. Freeze menolak akses, blokir transaksi tidak menutup riwayat.

Semua API Admin memerlukan sesi Admin aktif pada backend; sesi Pengguna dan API
key tidak berlaku. Daftar baru memakai cursor berbatas; transaksi/run memakai
cursor berisi waktu+ID sehingga anchor yang hilang karena retensi tidak merusak
halaman berikutnya. Semua pembacaan `no-store` dan tidak memicu provider HTTP.
