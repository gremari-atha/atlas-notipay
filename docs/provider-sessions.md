# Sesi GoPay dan pemulihan

GoPay adalah **satu-satunya provider aktif** ([ADR 0004](adr/0004-gopay-satu-satunya-provider.md)).
Adapter, autentikasi, token manual, dan ekstensi ShopeePay telah dihapus.
Pemilik melaporkan login dan transaksi GoPay berhasil; **pemulihan otomatis setelah
logout sebenarnya belum diverifikasi live**. Fixture bukan sertifikasi produksi.

## Menghubungkan akun

1. Verifikasi email Atlas. Dari onboarding atau tambah Merchant, pilih **Hubungkan akun**.
   Sesi dapat dibuat sebelum Merchant pertama disimpan.
2. Isi nomor akun GoPay Merchant dan OTP di Atlas. Tidak perlu menyalin access token,
   memasang ekstensi, atau membuka portal lewat browser automation. Jangan kirim
   rahasia lewat chat/tiket. Password dan OTP tidak disimpan.
3. Pilih **merchant/outlet GoPay** secara eksplisit, termasuk jika hanya satu pilihan.
   Backend membaca identitas akun dan seluruh daftar; tidak memilih item pertama.
4. Simpan Merchant dengan `provider="gopay"`, `connection_id` milik akun yang sama,
   dan QRIS statis valid. Login/`ready` bukan bukti kepemilikan QRIS tersebut.
   QRIS parser tetap lintas issuer; nama issuer dalam fixture bukan dukungan adapter.

## HTTP sesi (bukan API key integrasi)

| Metode / path Pengguna | Fungsi |
| --- | --- |
| POST `/api/v1/provider-auth` | Mulai; `Idempotency-Key` wajib dan stabil untuk retry. |
| GET `/api/v1/provider-auth/{id}` | Status lokal, tanpa kontak provider. |
| POST `/api/v1/provider-auth/{id}/verify` | Jawab `otp`. |
| POST `/api/v1/provider-auth/{id}/select_merchant` | Pilih `merchant_id` dari respons. |

Admin memakai `/api/v1/admin/provider-auth` dengan cookie Admin tersendiri.
Mutasi memerlukan Origin tepat dan menolak `Sec-Fetch-Site: cross-site`. Pengguna
harus terverifikasi/tidak dibekukan; Bearer integrasi bukan autentikasi sesi ini.
Attempt/koneksi milik orang lain mendapat 404. Endpoint token manual dan
`select_store` tidak tersedia.

Body mulai utama: `provider="gopay"`, `phone`, opsional `device_id`. Jika absen,
UUID independen dibuat dan bertahan pada challenge/login/refresh. Nomor `08…`,
`628…`, `+628…`, atau subscriber `8…` dinormalisasi; subscriber dan country code
terpisah di wire GoID. URL provider tidak dapat dipilih oleh request/environment.
HTTP tidak mengikuti redirect atau memakai cookie browser.

Impor backend sesi GoPay yang telah dimiliki tetap tersedia: `access_token`,
`merchant_id`, opsional `refresh_token`, `store_id`, dan `device_id`. Jangan
campurkan dengan `phone`. Ini bukan UI utama atau prasyarat login. Reconnect
memerlukan `connection_id` dan `same_account_confirmed=true`; identitas/scope lama
yang diketahui harus cocok, serta credential version asal belum berubah.

Respons `data` hanya berisi ID, provider, state, expiry, failure, pilihan scope,
dan ID koneksi ketika selesai; bukan token/cookie/OTP. Error tetap envelope `error`,
bukan serializer transaksi integrasi. `failure_detail` memakai label tahap
`verify_otp`, `account_identity`, atau `merchant_discovery`, sebab allowlisted,
dan status HTTP opsional. Tidak menyimpan body, pesan, header, atau URL upstream.

TTL attempt 15 menit, maksimal 10 langkah. Start nomor/OTP dibatasi satu per actor
per menit; impor lokal tidak mengirim SMS. Retry key sama membaca attempt lama.
Lease 90 detik/generation membatasi langkah bersamaan. Marker verifikasi ditulis
sebelum HTTP: crash/timeout setelah OTP mungkin dikonsumsi menghasilkan
`failed/recovery_required`, bukan retry OTP otomatis. Baca status lalu mulai
attempt baru. Penolakan OTP eksplisit sebelum diterima dapat dikoreksi.

## Penyimpanan, refresh, dan insiden

- API/worker wajib memakai `SECRETS_ENCRYPTION_KEY` yang sama. JSON sesi versi 1
  disimpan dengan envelope AES-GCM dan AAD pemilik/koneksi/tujuan. Challenge hanya
  tersimpan terenkripsi; attempt selesai/kedaluwarsa dibersihkan.
- Worker hanya polling pembayaran aktif. Penolakan akses dapat memicu refresh
  token sekali, dengan lease 60 detik, credential-version CAS, dan fencing job.
  Token berotasi disimpan atomik; pekerjaan lama tidak boleh commit.
- Refresh berhasil bukan feed sehat. Token baru yang langsung ditolak sebelum
  feed lengkap berhasil memerlukan reconnect, bukan loop refresh. Jaringan,
  429/5xx, dan format asing adalah gangguan, bukan bukti logout. Hanya feed
  lengkap berhasil yang menutup insiden dan menandai `healthy`.
- Di `/koneksi`, gunakan **Hubungkan ulang akun provider** untuk akun/scope sama.
  Akun berbeda memerlukan koneksi baru. Namespace konsumsi persisten tetap
  `(provider, connection_id, provider_transaction_id)`; dua koneksi untuk satu
  akun masih berisiko memakai bukti ulang lintas koneksi.
- CAPTCHA memerlukan pemilik di portal resmi; tidak ada solver/bypass/OTP otomatis.
  Jika kunci hilang, pulihkan dari backup, jangan reset database/ledger.

Sumber dedicated Merchant Atlas menggunakan sesi Admin dan scope platform. Pergantian koneksi
ditolak selama pembayaran aktif; reconnect akun sama mempertahankan namespace.
Menghubungkan sesi tidak memotong Kredit atau membuat pembayaran.

Merchant Atlas juga dapat memakai [koneksi Pengguna internal](atlas-shared-connection.md)
yang ditunjuk Admin. Pada sumber ini, sesi tetap milik Pengguna: OTP/reconnect
melalui akun pemilik, bukan endpoint auth Admin. Satu refresh/polling melayani
kedua penggunaan. Admin hanya mengubah hubungan, tanpa menyalin kredensial.

## Rollout dan batas verifikasi

Untuk investigasi feed yang menampilkan gangguan/pencarian tidak lengkap, lihat
[diagnostik GoPay dan log worker](gopay-diagnostics.md). Log memuat alasan tetap
serta ringkasan struktur, bukan token atau isi transaksi.

Migrasi 029 menolak provider baru selain GoPay tanpa menghapus row historis.
Migrasi lama, byte event, ledger, dan konsumsi tidak ditulis ulang. Runtime tidak
menerima pembayaran baru atau polling provider yang telah dihapus. Sebelum rollout
instalasi lain, selesaikan pembayaran provider lama, backup database **dan kunci**;
jangan down-migrate atau menghapus riwayat untuk rollback.

Kontak provider asli memerlukan **izin baru dan pemilik standby**. Agen tidak
mengulang login/pembayaran live untuk memverifikasi penghapusan ini. Lihat
[kontrak GoPay](gopay-contract.md) dan [settlement](payment-settlement.md).
