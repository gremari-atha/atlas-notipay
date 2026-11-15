# Retensi operasional

Worker Go menjalankan cleanup persisten terpisah dari pengecekan pembayaran,
delivery webhook, dan pemberian Kredit massal. Tidak memerlukan UI Admin untuk
berjalan atau diperiksa.

| Data | Batas (UTC server) | Yang dipertahankan |
| --- | --- | --- |
| Log upaya webhook | `started_at + 30 hari <= waktu cleanup` | Run, jumlah upaya, hasil, `pruned_attempts`, event ID/body dan intent replay |
| Notifikasi | `created_at + 90 hari <= waktu cleanup` | Jumlah pesan dibersihkan per Pengguna, insiden dan sumber operasi domain |
| Diagnostik provider | `diagnostic_expires_at <= waktu cleanup` (7 hari sejak direkam) | Timestamp/state diagnostik dan bukti minimum pembayaran |

Satu hari berarti 24 jam, bukan pergantian tanggal lokal. Tepat pada batas data
memenuhi syarat; tidak ada penghapusan sebelum batas. Waktu berasal dari server
(clock terkontrol pada tes), bukan browser atau input request. Cleanup fisik
berlangsung pada batch terjadwal berikutnya, bukan jaminan penghapusan seketika.
Proyeksi diagnostik juga menyembunyikan payload kedaluwarsa menurut jam database
walaupun worker berhenti; sinkronkan jam API/worker/PostgreSQL.

## Pekerjaan dan pemulihan

Migrasi `025_retention.sql` membuat tiga row `retention_jobs`. Tiap tick satu
detik memproses maksimal 100 row per kategori dalam transaksi terpisah, dengan
budget dua detik termasuk lock wait. Job dan target memakai `SKIP LOCKED`.
Batch penuh dijadwalkan lagi pada tick berikutnya; batch tidak penuh diperiksa
lagi satu menit kemudian, termasuk row yang sebelumnya terkunci. Tidak ada
transaksi atau cursor lokal yang harus bertahan selama seluruh backlog.

Cleanup dan kemajuannya commit bersama. Gagal/interupsi sebelum commit rollback;
restart/retry tidak menghitung penghapusan dua kali. Kategori lain tetap dapat
berjalan ketika satu kategori gagal. Shutdown menghentikan klaim baru.
Run webhook `pending`, termasuk lease kedaluwarsa/attempt `sending` setelah crash,
tidak dibersihkan sampai recovery menyelesaikan run. Run dengan lease yang masih
berlaku juga dilewati. Nomor upaya tidak direset atau didaur ulang.

Operator dapat memeriksa melalui koneksi database tepercaya:

```sql
SELECT id, due_at, batches, last_completed_at, last_cleaned, total_cleaned
FROM retention_jobs ORDER BY id;
```

Atau sesi Admin: `GET /api/v1/admin/operations/jobs?kind=retention`, serta
`/admin/operasional` → jenis pekerjaan Retensi. `attempts` untuk kategori ini
berarti jumlah batch berhasil, bukan kegagalan. `due_at` adalah jadwal selanjutnya;
`last_completed_at`, `last_cleaned`, `total_cleaned` berasal dari commit persisten.
Job singkat memakai row lock, bukan lease/heartbeat proses yang dibuat-buat.

## Riwayat dan data permanen

Riwayat webhook Pengguna/Admin menampilkan jumlah log yang dibersihkan terpisah
dari jumlah seluruh upaya, dengan counter dan log dibaca dari satu snapshot
meskipun cleanup berjalan bersamaan. Link notifikasi ke run lama tetap dapat dibuka karena
run/event tidak dihapus; riwayat kosong setelah cleanup bukan klaim tidak pernah
mengirim request. Inbox memakai satu snapshot daftar, unread count, dan
`pruned_count`, termasuk bila seluruh pesan sudah dibersihkan. Cursor keyset tidak
bergantung pada row anchor yang masih ada.

Tidak ada penghapusan otomatis untuk transaksi, saldo/ledger Kredit, penyesuaian,
audit, bukti minimum pencocokan, ikatan idempotensi, konsumsi identitas provider,
insiden, atau body event. Retry pembayaran masih mengembalikan transaksi asli;
provider ID lama tetap terpakai. Replay lama memakai body/event ID asli dengan
timestamp/signature pengiriman baru, tanpa mengulang posting finansial.

Diagnostik hanyalah satu proyeksi respons allowlist maksimal 8 KiB per koneksi,
bukan capture penuh. Request credentials, arbitrary response message, token,
secret dan signature tidak disimpan dalam diagnostik/log upaya. Snapshot identik
tidak diakumulasi atau memperpanjang retensi pada setiap polling.

## Bukti otomatis

`go test -race ./tests -run '^TestRetention' -count=1 -timeout=10m` memakai
PostgreSQL nyata, HTTP, worker produksi dan waktu terkontrol: sebelum/pada/sesudah
batas, batch terbatas, rollback/cancel/retry/restart/konkurensi, run terkunci dan
recovery aktif, integritas finansial, deduplikasi/idempotensi, replay lama.
`node web/scripts/test-stack.mjs retention.spec.ts` memeriksa inbox/badge, link
riwayat dibersihkan, replay tersedia, diagnostik serta pekerjaan Pengguna/Admin
melalui Caddy sebelum/sesudah restart. Provider/receiver terkontrol bukan uji
pembayaran Shopee live. Suite lengkap: `make test GO_TEST_TIMEOUT=90m`.
