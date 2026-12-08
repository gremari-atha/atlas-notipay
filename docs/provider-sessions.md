# Sesi provider dan pemulihan

Implementasi baru diuji offline dengan fixture HTTP. **Login/refresh ShopeePay baru
belum berhasil diverifikasi; kompatibilitas akun GoPay Merchant belum diuji live.** Uji manual ShopeePay
lama tidak membuktikan alur autentikasi baru. Tidak ada browser automation pada
operasi provider, tidak ada bypass CAPTCHA atau blob fingerprint bersama.

Pembaruan 2026-12-07: pemilik melaporkan OTP Shopee berhasil diterima melalui
alur penghubung, tetapi verifikasi di Atlas berhenti `recovery_required`.
Pengiriman OTP dilaporkan berhasil; login/discovery/refresh belum terbukti.
Percobaan berikutnya dilaporkan mencapai `account_sso/unsafe_redirect/302`:
respons verifikasi dan sesi akun sudah lolos parsing/validasi lokal, tetapi
redirect ditolak sebelum discovery. Tujuan redirect live belum diketahui.

## Menghubungkan akun

1. Verifikasi email Atlas. Dari onboarding atau tambah Merchant, pilih provider.
   Sesi provider boleh dibuat **sebelum** Merchant pertama disimpan.
2. ShopeePay: [siapkan perangkat di browser pemilik](shopee-device-bridge.md),
   lalu **Hubungkan akun**, isi nomor/password dan OTP di Atlas sendiri.
   Password/OTP tidak disimpan. Jangan kirim rahasia lewat chat/tiket.
3. Pilih merchant lalu outlet secara eksplisit. Sistem tidak memilih item pertama.
   Mint token mengikuti merchant terpilih; pilihan outlet membatasi pengenalan.
4. Simpan Merchant dengan koneksi tersebut dan QRIS statis yang valid. Login,
   struktur QRIS valid atau `ready` **bukan** bukti QRIS dimiliki akun itu.
5. GoPay: **Hubungkan akun**, isi nomor GoPay Merchant, lalu OTP. Backend menukar
   OTP menjadi pasangan access/refresh token, membaca identitas akun dan daftar
   merchant/outlet. Pilih **merchant/outlet GoPay** secara eksplisit; satu pilihan
   pun tidak dipilih otomatis. Tidak perlu mencari atau menyalin access token.
   Target uji tetap **GoPay Merchant, satu outlet**, bukan penggantian akun GoBiz.
   Wire login ini belum diverifikasi live.

UI utama tidak memerlukan salinan token portal ShopeePay. Input token ShopeePay
lama tetap menjadi opsi transisi: sesi `legacy` tidak memiliki cookie induk dan
tidak dapat memperoleh kemampuan refresh hanya dari token feed. Hubungkan akun
sekali pada koneksi yang sama agar histori dan deduplikasi tetap dipakai.

## HTTP sesi (bukan API key integrasi)

| Metode / path Pengguna | Fungsi |
| --- | --- |
| POST `/api/v1/provider-auth` | Mulai; `Idempotency-Key` wajib, stabil untuk retry. |
| GET `/api/v1/provider-auth/{id}` | Status lokal, tanpa kontak provider. |
| POST `/api/v1/provider-auth/{id}/verify` | Jawab `otp`. |
| POST `/api/v1/provider-auth/{id}/select_merchant` | Pilih `merchant_id` dari daftar. |
| POST `/api/v1/provider-auth/{id}/select_store` | Pilih `store_id` dari daftar. |

Admin memakai path paralel `/api/v1/admin/provider-auth` dengan cookie Admin,
bukan cookie Pengguna. Semua mutasi memerlukan Origin tepat dan menolak
`Sec-Fetch-Site: cross-site`. Percobaan milik orang lain mendapat 404. Sesi akun
terverifikasi dan tidak dibekukan diperlukan; kredensial Bearer tidak diterima.

Body mulai ShopeePay: `provider`, `phone`, opsional `password`, `channel`, serta
`device_report`, `device_report_at` (epoch ms capture), `device_user_agent` dari
penghubung browser. Metadata dan report harus diberikan bersama, fresh <2 menit.
Body mulai GoPay utama: `provider="gopay"`, `phone`; opsional `device_id` akun,
bila absen dibuat UUID independen yang bertahan selama challenge/login/refresh.
Verifikasi memakai `otp`, lalu `select_merchant` memakai ID dari pilihan respons.
Nomor `08…`, `628…`, `+628…` atau subscriber `8…` dinormalisasi untuk GoID;
provider menerima subscriber dan `country_code="62"` terpisah.

Impor sesi GoPay terdahulu tetap dapat dibaca. Jalur backend impor eksplisit
(`access_token`, opsional `refresh_token`, `merchant_id`, opsional `store_id`)
dipertahankan untuk pemulihan/sesi yang sudah dimiliki, **bukan** UI utama atau
prasyarat login. Jangan mencampur `phone` dengan impor atau mengganti refresh
token dengan access token. Untuk reconnect tambahkan `connection_id`
dan `same_account_confirmed=true`. Jangan memberikan URL provider: destination
tetap milik server. `device_report` berasal dari perangkat pemilik, tidak dibuat
atau dipalsukan Atlas. UI kini menerima handoff sekali pakai dari penghubung
browser; tanpa report tombol Hubungkan ShopeePay tidak diaktifkan. Seam transport
lama masih dapat memanggil issuer dengan report kosong untuk fixture/caller
terdahulu; guard degraded tetap berhenti sebagai `device_context_required`.

Penelusuran publik berizin 2026-12-05 atas portal resmi menemukan inisialisasi
SDK keamanan dengan dependensi browser/native, tetapi belum menemukan mekanisme
pembentukan report perangkat yang sah untuk backend HTTP-only. Tidak menjalankan
SDK, mengirim telemetry, login, atau meminta OTP. Bukti dan URL aset dicatat pada
[hasil inspeksi](../research-docs/shopee-device-context-public-assets.md).
Pemilik kemudian menyetujui tahap perangkat browser (ADR 0003). Penghubung
diimplementasikan dan diuji offline; OTP kemudian dilaporkan diterima pemilik,
tetapi login penuh/refresh belum terbukti. [Runbook dan batas pengujian](shopee-device-bridge.md).

Respons tetap `data`: ID percobaan, provider, state, failure terklasifikasi,
expiry, pilihan merchant/store, dan ID koneksi bila selesai. Tidak ada token,
cookie, nonce, password atau OTP pada respons. Error sesi tetap envelope
`error`, tidak memakai serializer transaksi integrasi.

Kegagalan terminal pada langkah OTP Shopee baru menyertakan `failure_detail`:
`stage` (`verify_otp`, `authenticate_otp`, `account_identity`, `account_sso`, atau
`merchant_discovery`), `cause`, opsional HTTP status dan kode provider yang sudah
dikenal. UI menampilkan **Diagnosis aman**. Tidak menyimpan body/message/URL/
header provider; detail disimpan terenkripsi bersama sesi **sebelum** verifikasi,
bukan kredensial parsial sesudah OTP. Percobaan lama/crash bisa tanpa detail;
ketiadaan detail tidak membuktikan OTP ditolak/diterima. Diagnosis tidak membuka
ulang challenge `recovery_required` atau membuat retry otomatis.

Penolakan redirect kini dapat menyertakan `failure_detail.redirect` berisi label
tetap `reason`, `host`, `route`, dan nomor `hop` (1–8). `host=partner` berarti
`partner.shopee.co.id`, `account` berarti `partner.business.accounts.shopee.co.id`;
`route=login` adalah `/login`, `account_login` adalah `/account/login`, `root`
adalah `/`. Rute callback dikenal dilabeli `partner_auth`, `account_auth`,
`account_tob_auth`, `passport_login`, atau `passport_token`. Tujuan tak dikenal
menjadi `other`, parsing gagal/tidak ada tujuan menjadi `unknown`; tidak pernah
menyimpan raw Location/host/path/query/fragment/userinfo. Label hanya diagnosis,
bukan izin mengikuti rute login/tak dikenal atau fragment. Attempt lama tidak
bisa mendapatkan detail redirect secara retrospektif. Jangan unggah HAR/log
respons provider untuk mengganti detail yang hilang.

GoPay memakai ID hasil merchant search sebagai scope merchant/outlet pada feed.
POP ID QRIS tidak dianggap identik dengan `store_id` transaksi. UI tidak meminta
ID manual atau memilih POP pertama. Identitas akun diketahui dari `/v1/users/me`;
reconnect menolak akun/scope berbeda meskipun dikonfirmasi pemilik. Discovery
dibatasi 100 halaman/10.000 pilihan dan wajib total konsisten serta semua halaman
lengkap; data malformed/duplikat/kosong nonterminal tidak menghasilkan koneksi.

State percobaan: `starting`, `awaiting_challenge`, `verifying_challenge`, `selecting_merchant`,
`selecting_store`, `complete`, `failed`, `expired`. TTL **15 menit**, maksimal
**10** langkah, maksimal satu start baru per actor per menit. Retry key sama
membaca percobaan lama, bukan mengirim OTP lagi. Klik langkah bersamaan dilindungi
lease 90 detik dan generation. Timeout tidak membuktikan OTP terkirim/tidak
terkirim: baca status sebelum mulai ulang. Jika proses mati sebelum menyimpan
hasil network, jangan terus mengirim OTP; tunggu lease/TTL dan mulai flow baru.
Jika respons verifikasi hilang atau tahap setelah OTP diterima gagal, percobaan
berakhir dengan `recovery_required`: OTP mungkin sudah dikonsumsi. Jangan
mengirim OTP itu lagi; periksa status lalu mulai percobaan baru bila tetap gagal.
Ini bukan bukti sesi induk logout. Penolakan OTP eksplisit sebelum diterima tetap
dapat dikoreksi dalam batas percobaan, tanpa pengiriman OTP baru otomatis.
Marker `verifying_challenge` disimpan sebelum HTTP: crash pada verifikasi tidak
membuat OTP dapat dikirim ulang sesudah lease habis. Status baca menjadi
`failed/recovery_required` saat lease tersebut habis, hingga TTL dibersihkan.

## Penyimpanan, refresh dan insiden

- `SECRETS_ENCRYPTION_KEY` yang sama wajib di API/worker. Session JSON berversi
  memakai envelope AES-GCM yang sudah ada dengan AAD pemilik/koneksi/tujuan.
  Cookie/risk token/nonce/challenge GoID hanya ada terenkripsi; password/OTP tidak
  dipersistenkan. Auth selesai menghapus duplikat sesi dari row percobaan.
  Worker membersihkan material percobaan kedaluwarsa, batch 100 per menit.
- `auth_state`: `legacy`, `ready`, `refreshing`, `reauth_required`,
  `temporary_failure`. Ini berbeda dari kondisi feed `untested`, `healthy`,
  `temporary_failure`, `credentials_rejected`.
- Worker hanya membaca feed untuk pembayaran aktif. Saat akses ditolak, sesi
  terstruktur boleh mencoba refresh: Shopee memeriksa sesi induk dan mint ulang;
  GoPay memakai refresh token. Tidak ada pengiriman OTP otomatis di worker.
- Claim refresh persisten 60 detik, generation + credential version CAS, tanpa
  transaksi database saat I/O. Simpan pasangan token/cookie atomik; naikkan versi
  dan job generation lalu hentikan polling lama. Poll berikutnya memakai sesi baru.
- Jika token hasil refresh langsung ditolak lagi sebelum feed berhasil, **tidak
  ada loop refresh**; minta autentikasi ulang. Jaringan/429/5xx/format asing
  adalah gangguan, bukan bukti logout. Refresh tidak menutup insiden; hanya
  pencarian feed lengkap berhasil yang menandai `healthy` dan memulihkan insiden.
- Reconnect wajib akun/merchant/outlet sama bila identitas lama diketahui serta
  konfirmasi pemilik. Versi koneksi asal dipatok: reconnect/rotasi lebih baru
  membatalkan hasil flow lama. Akun berbeda harus memakai koneksi baru.
- Satu akun yang didaftarkan sebagai dua koneksi masih berisiko dipakai ulang:
  key konsumsi `(provider, connection_id, provider_transaction_id)`, bukan dedup
  lintas koneksi. Batas ADR 0001 tetap berlaku.

## Runbook

| Kondisi | Tindakan |
| --- | --- |
| temporary_failure | Tunggu retry/backoff. Jangan menghapus sesi atau menganggap logout. |
| reauth_required / credentials_rejected | Di `/koneksi`, **Hubungkan ulang**, akun yang sama, OTP/pilih scope kembali. |
| CAPTCHA | Selesaikan autentikasi di portal resmi; tidak ada solver/bypass. Mulai kembali hanya setelah hambatan teratasi. |
| device_context_required | Hentikan permintaan OTP. Periksa tahap browser pemilik dan freshness melalui runbook penghubung; penerimaan provider belum terbukti, jangan menyalin blob upstream. |
| Hasil refresh hilang setelah token provider berotasi | Baca status/koneksi. Jangan menjanjikan token lama dapat dipakai ulang; reconnect bila recovery tidak terbukti. |
| Kunci enkripsi hilang/berubah | Pulihkan kunci yang benar dari secret manager/backup. Jangan reset database atau menghapus ledger. |

Merchant Atlas memakai sesi Admin tersendiri pada `/admin/merchant-atlas`.
Untuk mengganti provider/akun, pilih **Hubungkan akun platform berbeda** setelah
seluruh pembayaran aktif final; ini membuat koneksi baru, bukan rotasi akun lama.
Pembelian Kredit memakai worker/settlement/ledger yang sama untuk kedua provider.
Menghubungkan sesi tidak memotong Kredit atau membuat pembayaran.

## Uji live dan rollback

Sebelum kontak provider asli, **minta izin baru dan pemilik standby**, baru atur
provisioning akses melalui UI/secret manager pada environment terisolasi. Jangan
menyimpan rahasia di capture, issue, browser trace atau chat. Uji pembayaran kecil
dengan QR/link Atlas; pemilik sendiri membayar. Catat ID tersanitasi, bruto,
waktu/scope dan hasil restart/refresh; pisahkan fakta live dari fixture.

Migrasi 026–028 additive terhadap data historis: order uniqueness, sesi kedua
provider, proyeksi waktu sukses dari event. Tidak mengganti ID koneksi/konsumsi
atau body event lama. Backup database **dan kunci** sebelum rollout. Rollback
menghentikan pembuatan baru terlebih dahulu sambil mempertahankan worker yang
mampu menyelesaikan GoPay dan ShopeePay aktif. Jangan down-migrate/menghapus
order/session/event/ledger atau kembali ke worker Shopee-only saat GoPay aktif.
