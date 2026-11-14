# Webhook pembayaran

## Konfigurasi dan kontrak

Di **Kelola Merchant** isi URL HTTP/HTTPS publik lalu pilih **Buat / rotasi secret webhook**.
Secret baru hanya tersedia di respons rotasi dan tampilan sementara tersebut; salin
ke secret manager server integrasi. Reload/tutup menghilangkannya. Jika respons
hilang, rotasi lagi. Baca konfigurasi tidak mengungkap secret. Rotasi memerlukan
sesi Pengguna terverifikasi/onboarded, kepemilikan Merchant dan Origin tepat:

```http
POST /api/v1/dashboard/merchants/{id}/webhook-secret
Content-Type: application/json
Origin: https://atlas.example

{}
```

Respons `data` berisi `secret` (string UTF-8) dan `configuration_version`.
Jangan decode secret sebagai hex/base64. Secret disimpan terenkripsi memakai
`SECRETS_ENCRYPTION_KEY` yang sama pada API/worker; bukan bagian dari event/log.
Gunakan HTTPS pada produksi. Worker menolak tujuan privat, loopback, link-local,
dan jaringan shared-address serta tidak memakai proxy environment. Resolver
diperiksa saat dial dan alamat yang diperiksa itulah yang dihubungi. URL yang
tidak dapat diakses dicatat sebagai `network_error`, bukan dianggap diterima.

Event dibuat **dalam commit domain yang sama** dengan transaksi/status/biaya.
Jenis event: `payment.pending`, `payment.verifying`, `payment.success`,
`payment.expired`. Body JSON diserialisasi sekali dan tidak berubah ketika retry,
Merchant diubah, atau status transaksi sudah lebih baru. Envelope:

```json
{
  "id": "EVENT_ID",
  "type": "payment.success",
  "contract_version": 1,
  "occurred_at": "2030-01-01T00:01:00Z",
  "payment": {
    "id": "TRANSACTION_ID",
    "status": "success",
    "status_version": 2,
    "reference_id": "order-123",
    "metadata": {"order": "123"}
  }
}
```

Contoh dipersingkat: `payment` juga memuat snapshot privat transaksi, nominal,
tarif/biaya, Merchant, mode/link/payload, serta waktu pembayaran. Jangan
meneruskan seluruh event ke browser publik. `status_version` dimulai dari 1 dan
bertambah setiap transisi aktual, bukan setiap pengiriman. Sukses langsung dari
pending dapat berstatus version 2; tidak harus melalui verifying.

## Verifikasi penerima

Request memakai `POST`, `Content-Type: application/json` dan header:

| Header | Nilai |
| --- | --- |
| `X-Atlas-Event-Id` | Sama dengan `id` pada body yang ditandatangani |
| `X-Atlas-Timestamp` | Waktu pengiriman Unix detik, teks ASCII |
| `X-Atlas-Signature` | `v1=` + digest HMAC-SHA256 hex lowercase |

Pesan HMAC adalah **timestamp + titik + byte body HTTP asli**, dengan key byte
UTF-8 secret. Verifikasi sebelum memproses isi. Jangan parse lalu JSON-encode
ulang: spasi, urutan key, escape, dan newline mengubah signature.

Contoh Node.js untuk body `Buffer` yang ditangkap sebelum middleware JSON:

```js
import { createHmac, timingSafeEqual } from "node:crypto"

export function verifyAtlas(rawBody, headers, secret, now = Date.now()) {
  const timestamp = headers["x-atlas-timestamp"]
  const signature = headers["x-atlas-signature"]
  if (typeof timestamp !== "string" || !/^\d+$/.test(timestamp)) throw new Error("timestamp")
  if (Math.abs(now / 1000 - Number(timestamp)) > 300) throw new Error("stale timestamp")
  if (typeof signature !== "string" || !/^v1=[0-9a-f]{64}$/.test(signature)) throw new Error("signature format")
  const expected = createHmac("sha256", Buffer.from(secret, "utf8"))
    .update(timestamp + ".", "ascii").update(rawBody).digest()
  const received = Buffer.from(signature.slice(3), "hex")
  if (received.length !== expected.length || !timingSafeEqual(received, expected)) throw new Error("signature")
  const event = JSON.parse(rawBody.toString("utf8"))
  if (event.id !== headers["x-atlas-event-id"] || event.contract_version !== 1) throw new Error("event contract")
  return event
}
```

Sinkronkan jam server; toleransi awal **5 menit ke kedua arah**. Waktu kejadian
lama di `occurred_at` tidak membatalkan event: freshness memakai timestamp header
pengiriman, yang ditandatangani ulang pada setiap upaya.

Sesudah signature valid:

1. Validasi jenis/kontrak/snapshot sesuai aplikasi Anda.
2. Dalam satu transaksi database penerima, deduplikasi **event ID** persisten
   dengan unique constraint dan simpan efek bisnis. Request duplikat tetap
   di-acknowledge `2xx`, tanpa memproses efek dua kali.
3. Per transaksi pembayaran, terapkan pembaruan status hanya bila
   `status_version` lebih besar dari versi yang sudah diproses. Event lama yang
   datang setelah sukses tidak boleh mengembalikan transaksi menjadi pending.
4. Balas `2xx` setelah event/efek tersimpan secara durable; proses berat boleh
   memakai antrean persisten penerima sendiri. Jangan menganggap query callback
   browser sebagai bukti pembayaran; gunakan webhook terverifikasi/API status.

Rotasi berlaku pada upaya berikutnya. Request yang sudah dimulai bisa membawa
signature secret lama; koordinasikan rotasi dengan penerima, dan bila perlu
terima secret sebelumnya secara terbatas selama transisi.

## Retry, restart, dan riwayat

- URL tersedia saat event dicatat: satu run otomatis, upaya awal segera, tenggat
  absolut **satu jam sejak waktu kejadian event**. Tanpa URL: event tetap ada,
  tanpa run. Menambah URL kemudian **tidak backfill** event lama.
- Sesudah kegagalan, jeda dari selesainya upaya adalah **10, 20, 40, 80, 160,
  320, 640, 1280 detik**, lalu eksponensial sampai jendela habis. Worker tidak
  memulai request pada/setelah deadline. Timeout default **10 detik**, dibatasi
  lagi oleh sisa waktu run; HTTP lambat dan restart tidak menambah deadline.
- `2xx` mengakhiri run sebagai `delivered`; non-2xx (termasuk redirect), timeout,
  atau respons hilang di-retry. Redirect **tidak diikuti**. Tidak ada janji
  exactly-once atau urutan kedatangan. Crash setelah penerima memproses event
  tetapi sebelum hasil tersimpan dapat menghasilkan request yang sama lagi.
- PostgreSQL menyimpan run, due time, lease/generation dan attempt sebelum I/O.
  Lease kedaluwarsa dapat diambil worker baru; attempt tanpa hasil menjadi
  `interrupted`. Hasil pemilik lease lama tidak menimpa claimant baru.
- Setiap upaya mengambil URL/secret terbaru dan mencatat versi konfigurasi,
  tanpa mengganti event/body. URL dihapus: menunggu konfigurasi dalam sisa
  jendela, tidak mengirim ke URL lama. Run tetap berakhir pada deadline asli.
- Detail transaksi → **Riwayat webhook** memakai
  `GET /api/v1/dashboard/transactions/{id}/events` dengan otorisasi pemilik.
  Menampilkan event/run, waktu, tujuan tanpa query/kredensial URL, nomor upaya,
  versi konfigurasi, HTTP status, dan outcome tersanitasi. Response body,
  raw error jaringan, signature dan secret tidak disimpan dalam log attempt.
- `accepted` berarti penerima membalas 2xx; `http_error`, `timeout`,
  `network_error`, `credential_unavailable` adalah kegagalan terklasifikasi;
  `sending` belum mempunyai hasil, `interrupted` hasil tidak diketahui;
  `deadline_elapsed` berarti request tidak dimulai karena deadline terlewati.

Pengiriman tidak memegang transaksi DB domain dan tidak memotong Kredit atau
mengubah status pembayaran. Pembelian Kredit diposting oleh settlement internal,
bukan callback eksternal. Kirim ulang manual tetap tiket 17; notifikasi ringkasan
kegagalan tetap tiket 26. Kebijakan pembersihan log 30 hari mengikuti tiket
retensi, bukan menghapus body event immutable.

## Bukti otomatis

`go test -race ./tests -run '^TestWebhook' -count=1` memakai PostgreSQL nyata,
HTTP API dan worker produksi dengan waktu/receiver terkontrol: signature
valid/invalid/tamper/stale, retry, konfigurasi, tanpa URL, rollback outbox,
restart/lease, duplikasi, event terbalik, timeout/respons hilang/redirect, dan
penolakan tujuan privat oleh worker proses produksi.
`node web/scripts/test-stack.mjs webhook.spec.ts` membuktikan riwayat request
nyata, secret sekali tampil, tanpa URL, error riwayat, aksesibilitas dan layout
mobile/desktop melalui Caddy sebelum/sesudah restart stack. Endpoint uji bukan
bukti penerimaan pada infrastruktur pihak ketiga atau pembayaran Shopee live.
