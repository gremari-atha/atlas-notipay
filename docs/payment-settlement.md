# Settlement pembayaran — tiket 09–10

Settlement diuji melalui provider sintetis serta **adapter HTTP Shopee/GoPay
terhadap fixture**. Ini bukan pengujian pembayaran live. Worker deployment
memakai dispatcher `provider/dispatch`, feed HTTP kedua provider dan modul sesi
terpisah sesuai [ADR 0002](adr/0002-integrasi-qris-dan-sesi-multiprovider.md).
Binary/image produksi
tidak mengimpor `provider/synthetic`, tidak menerima URL fixture lewat environment,
dan tidak menyediakan endpoint paksa sukses. Pengguna melaporkan uji pembayaran
dan pencocokan live terbatas lulus pada 2026-11-16; lihat
[cakupan laporan dan panduan manual](shopeepay-testing.md). Ini bukan verifikasi
live oleh agen atau bukti dukungan semua aplikasi Pembayar.

## Batas modul

- `provider.Adapter.Fetch(ctx, Request)` menerima provider, ID koneksi persisten,
  kredensial terbaru, rentang waktu, dan cursor. Hasil halaman ternormalisasi
  membawa identitas string, sumber/outlet, nominal IDR bruto, status dikenal,
  waktu diterima beserta raw/presisi/makna, dan provenance/hash body.
- `provider.Search` menyelesaikan seluruh pagination sebelum mengembalikan
  `Result{Complete:true}`. Adapter harus mengenali terminal berdasarkan bukti
  kontrak, bukan asumsi panjang halaman. Pada Shopee, cursor berulang diperbolehkan dengan tuple
  merchant/outlet/ID valid baru. GoPay memakai offset dan total konsisten antar
  halaman. Tuple progres bukan namespace konsumsi.
- Timeout, penolakan kredensial, respons belum lengkap, dan error tidak dikenal
  dibedakan. Data parsial dibuang. Batas pencarian: 100 halaman, 10.000 record,
  20 detik; adapter HTTP membatasi body tiap halaman hingga 1 MiB.
- `payment.Worker.Poll` menjalankan satu batch konkurensi terbatas (1–32,
  melalui `WorkerConfig`; wiring produksi memilih 4). `Run` menjalankan batch
  tersebut dan loop deadline secara independen. Browser/API baca tidak memanggil
  adapter atau worker.

## Penjadwalan dan fencing

Pembuatan pembayaran menyimpan pekerjaan koneksi dalam commit yang sama. Due
awal tersebar 1–9.999 ms menurut hash ID koneksi; satu pekerjaan dipakai bersama
semua Merchant/transaksi pada koneksi tersebut. Hanya koneksi yang masih punya
pembayaran aktif dengan jendela tersisa yang diambil. Pekerjaan idle tetap
tersimpan tetapi tidak memicu HTTP.

Claim PostgreSQL memakai `FOR UPDATE SKIP LOCKED`, generasi monotonik dan lease
30 detik. Claim commit **sebelum** HTTP; tidak ada transaksi/lock/koneksi pool
yang ditahan selama HTTP. Batas seluruh attempt 25 detik, termasuk menunggu lock
database; batas HTTP 20 detik menyisakan waktu untuk penerapan;
lease tidak diperpanjang untuk melegalkan hasil lambat. Penerapan memeriksa ulang
generasi, versi kredensial dan lease setelah lock, lalu memeriksa batas lease
dan seluruh jendela settlement sekali lagi sebelum commit. Hasil stale dibuang.

Sesudah hasil lengkap, due berikutnya 10 detik dari awal penerapan. Gangguan
memakai backoff 10, 20, 40, 80, 160, maksimal 320 detik. Kredensial ditolak
memicu refresh sekali pada sesi terstruktur. Berhasil refresh menaikkan versi/job
generation dan menghentikan claim lama; token baru yang langsung ditolak sebelum
feed lengkap berhasil memerlukan reconnect, bukan loop refresh. Penolakan final
menghentikan pengambilan token yang sama; rotasi pada modul pengelolaan koneksi
harus menaikkan `credential_version` dan mengembalikan kondisi `untested`.
Kondisi sehat hanya ditetapkan setelah pencarian lengkap berhasil. API privat
menyajikan `status`, `last_checked_at`, dan `last_failure` tanpa error/token
mentah. Kegagalan satu koneksi tidak membatalkan hasil koneksi lain.

Tiket 10 menambah satu diagnostik respons tersanitasi per koneksi, maksimal 8 KiB,
tanpa pesan, nama, ID, cursor, atau field tidak dikenal. Snapshot identik tidak
diakumulasi atau diperpanjang retensinya. Payload dihapus setelah tujuh hari
dalam batch maksimal 100 oleh [job retensi independen](retention.md), juga ketika koneksi idle/ditolak; read API
menyembunyikan payload kedaluwarsa walau worker mati. Timestamp/status retensi
tetap tersedia. Bukti minimum/konsumsi provider tidak ikut dihapus. Detail
pembayaran menyertakan kondisi koneksi terkini hanya pada proyeksi privat, bukan
snapshot event atau halaman Pembayar.

Rentang pencarian selalu mengulang minimum waktu dibuat sampai maksimum expiry
transaksi aktif, dengan overlap satu detik di kedua sisi. Tidak ada checkpoint
yang melompati bukti yang terlambat muncul. Batas waktu pembayaran tetap
`[created_at, expires_at)` dan penerapan harus sebelum `checking_ends_at`.

## Satu commit finansial

Pencocokan memerlukan provider/koneksi yang sama, ID merchant/store sesi yang
sama bila tersedia, nama outlet persis bila difilter,
status sukses dikenal, nominal total tepat, dan waktu dalam rentang. Tidak ada
agregasi pembayaran kecil. Semua halaman harus lengkap sebelum memilih waktu
terawal, kemudian ID menurut urutan string Go yang deterministik.

Commit sukses menyimpan konsumsi unik `(provider, connection_id, provider_id)`,
bukti minimum immutable, debit `service_fee/<payment_id>`, perubahan saldo,
status/version, event immutable/outbox bila relevan, pelepasan nominal, dan
penghapusan pekerjaan deadline. Bonus/biaya memakai lock akun Kredit yang sama.
Tidak ada pemeriksaan kecukupan baru pada settlement: saldo 1.000 dengan dua
biaya 750 menjadi −500. Pembuatan baru menolak saldo yang tidak cukup; riwayat
tetap dapat dibaca.

Perubahan dari saldo nonnegatif menjadi negatif menyimpan `user_notifications`
dengan jenis `negative_balance`, sumber unik, waktu dan tautan transaksi dalam
commit yang sama. Inbox/read-state UI tetap tiket 18; kejadian finansial tidak
ditunda sampai inbox tersedia. Koreksi/pembelian Kredit tetap tiket selanjutnya.

Bukti terlihat sebagai `provider_evidence` pada detail/dashboard pemilik dan
event sukses. Halaman Pembayar hanya membaca status/nominal publik, bukan bukti
privat. Label sintetis ditampilkan jelas pada detail; bukan klaim Shopee nyata.

## Pengujian

```sh
go test -race ./tests -run '^TestSettlement' -count=1
go test -race ./internal/provider/synthetic -count=1
go test -race ./internal/provider/shopeepay -count=1
go test -race ./internal/provider/gopay ./internal/providersession -count=1
go test -race ./tests -run '^TestProviderSession' -count=1
go test -race ./tests -run '^TestShopee' -count=1
node web/scripts/test-stack.mjs tests/payment.spec.ts
make test
```

HTTP memakai PostgreSQL 18, clock terkontrol, adapter HTTP sintetis, serta worker
yang sama dengan wiring produksi. Cakupan meliputi pagination/kandidat/limit,
duplikasi dan rotasi token, lease takeover, lock saldo melewati deadline/lease,
race expiry, retry setelah rollback/restart, saldo negatif dan fault notifikasi,
isolasi gangguan koneksi, serta idle/read tanpa polling provider.

Harness browser membangun `tests/fixtures/settlement-worker` pada host dan
memasangnya ke database Compose tes melalui port loopback ephemeral. Worker
produksi di-scale nol hanya pada override tes agar tidak mengirim token fixture
ke provider live. Konfigurasi
`web/tests/compose.fixture.yaml` saja yang menambah jaringan/port database itu;
Compose produksi tetap internal tanpa port PostgreSQL. Endpoint fixture hanya
terikat loopback dan konfigurasi record memakai kunci disposable. Setelah
restart database/API/web, worker fixture dimulai ulang dengan state bisnis sama.
Tidak ada kredensial atau pembayaran Shopee nyata pada suite ini.
