# Mengintegrasikan Atlas Notipay ke aplikasi Anda

Panduan ini menjelaskan alur dari pesanan di aplikasi Anda sampai pembayaran
terkonfirmasi: membuat transaksi, menampilkan QRIS, menerima hasil, dan memenuhi
pesanan. Contoh menggunakan HTTP sehingga dapat diterapkan pada bahasa atau
framework apa pun.

Diasumsikan Anda sudah memiliki **API key aktif**, **kode Merchant yang siap
menerima pembayaran**, dan Kredit yang cukup. Untuk webhook, URL penerima dan
secret Merchant juga sudah tersedia. API key dan secret webhook adalah dua
kredensial berbeda.

## 1. Tentukan alur checkout

| Mode | Cara kerja | Cocok untuk |
| --- | --- | --- |
| `payment_page` | Backend membuat transaksi, lalu pembayar diarahkan ke halaman pembayaran Atlas. | Integrasi awal yang paling sederhana. |
| `qris_payload` | Backend membuat transaksi, lalu aplikasi Anda mengubah payload menjadi gambar QR dan menampilkan checkout sendiri. | Checkout dengan tampilan dan alur khusus. |

Kedua mode memakai API dan status pembayaran yang sama.

```text
Pembayar → aplikasi Anda → backend Anda → API Atlas Notipay
                              ↓                ↓
                       simpan transaksi    link / payload QRIS
                              ↓
                       tampilkan checkout

Atlas Notipay → webhook backend Anda → simpan hasil → penuhi pesanan
Halaman hasil → backend Anda → GET status Atlas → konfirmasi hasil yang sama
```

**Backend Anda menjadi penghubung ke API Atlas.** API key tidak dikirim ke
browser/aplikasi mobile. Endpoint integrasi tidak menyediakan akses CORS untuk
panggilan langsung dari browser. Pembayar tidak perlu akun Atlas.

Pada contoh berikut:

- `ATLAS_BASE_URL` adalah origin Atlas yang digunakan, misalnya
  `https://notipay.example.com`, tanpa akhiran `/api/v1` atau garis miring terakhir.
- `ATLAS_API_KEY` adalah kredensial yang tersedia di environment backend.
- `toko-saya` adalah kode Merchant Anda.
- `https://toko.example.com` adalah origin aplikasi Anda.

Gunakan HTTPS untuk integrasi produksi.

## 2. Buat transaksi dari backend

Saat pembayar menekan **Bayar**, backend membaca pesanan dan menghitung harganya
dari data aplikasi. Jangan mengambil nominal final dari input browser begitu saja.

Sebelum memanggil Atlas, simpan satu percobaan pembayaran di database aplikasi:

| Data | Contoh / kegunaan |
| --- | --- |
| ID pesanan | `ORDER-123`; hubungan ke pelanggan dan barang/jasa. |
| Nomor percobaan | `1`; satu pesanan dapat mempunyai beberapa percobaan. |
| Idempotency key | `toko-order-123-attempt-1`; tetap sama untuk retry percobaan ini. |
| Body permintaan | Simpan agar retry tidak berubah mengikuti perubahan harga/keranjang. |
| ID transaksi Atlas | Isi dari `data.id` setelah respons diterima. |
| Nominal, total, status, versi, tenggat | Isi dari respons Atlas untuk pemeriksaan dan tampilan. |

### Contoh: checkout di halaman Atlas

Jalankan permintaan ini dari backend atau terminal pengembangan:

```bash
curl --request POST "$ATLAS_BASE_URL/api/v1/transactions" \
  --header "Authorization: Bearer $ATLAS_API_KEY" \
  --header 'Content-Type: application/json' \
  --header 'Idempotency-Key: toko-order-123-attempt-1' \
  --data '{
    "merchant_code": "toko-saya",
    "amount": 25000,
    "mode": "payment_page",
    "callback_url": "https://toko.example.com/pembayaran/hasil?order=ORDER-123",
    "reference_id": "ORDER-123",
    "description": "Pembayaran pesanan ORDER-123",
    "metadata": {"order_id": "ORDER-123", "attempt": 1}
  }'
```

| Field | Ketentuan |
| --- | --- |
| `merchant_code` | Wajib. Kode Merchant milik akun API key, maksimal 64 karakter: huruf, angka, `_`, `-`. |
| `amount` | Wajib. Nominal pokok dalam rupiah bulat, Rp1–Rp10.000.000. Total termasuk kode unik juga harus ≤ Rp10.000.000. |
| `mode` | Wajib. `payment_page` atau `qris_payload`. |
| `callback_url` | Wajib pada `payment_page`, opsional pada `qris_payload`. URL HTTP/HTTPS absolut, maksimal 2048 byte, tanpa kredensial atau fragmen `#`. |
| `reference_id` | Opsional, maksimal 128 karakter. Gunakan ID pesanan untuk korelasi; nilainya **tidak unik** di Atlas. |
| `description` | Opsional, maksimal 255 karakter. Teks ini dapat terlihat oleh pembayar. |
| `metadata` | Opsional. Objek JSON privat, maksimal 4096 byte setelah dipadatkan; bukan `null`, array, atau string. |

Jangan menaruh secret dalam deskripsi atau URL callback. `reference_id` dan
`metadata` tersedia pada API privat/webhook, bukan proyeksi checkout publik.

Transaksi baru menghasilkan HTTP **201**. Retry identik menghasilkan HTTP **200**.
Berikut contoh respons **dipersingkat**; ID, kode unik, tarif, dan waktu hanyalah
ilustrasi:

```json
{
  "data": {
    "id": "TRANSACTION_ID",
    "kind": "payment",
    "merchant_code": "toko-saya",
    "mode": "payment_page",
    "reference_id": "ORDER-123",
    "amount": 25000,
    "unique_code": 123,
    "total": 25123,
    "rate_percent": "0.500000",
    "fee": 125,
    "payment_url": "https://notipay.example.com/pay/PUBLIC_TOKEN",
    "status": "pending",
    "status_version": 1,
    "created_at": "2026-11-16T10:00:00Z",
    "expires_at": "2026-11-16T10:15:00Z",
    "checking_ends_at": "2026-11-16T10:17:00Z"
  }
}
```

- `amount` adalah harga pesanan; **`total` adalah jumlah yang harus dibayar**.
  Atlas mengalokasikan kode unik. Jangan menghitung atau menggantinya sendiri.
- `fee` adalah biaya layanan dalam Kredit, terpisah dari kode unik. Kredit
  diperiksa saat pembuatan dan dipotong ketika pembayaran sukses.
- Simpan `data.id` sebagai identitas transaksi; token pada `payment_url` bukan ID
  untuk endpoint detail transaksi.
- Nilai uang berupa integer rupiah. Waktu menggunakan RFC 3339 UTC.

### Retry tanpa membuat transaksi ganda

`Idempotency-Key` wajib, tidak kosong, maksimal 128 karakter, dan peka huruf besar/
kecil. Buat satu key unik **per percobaan pembayaran**, termasuk antar-aplikasi
yang memakai akun Atlas yang sama.

Jika timeout, koneksi putus, atau respons `503`, kirim ulang **key dan body yang
sama** dengan jeda retry bertahap. Respons yang hilang tidak berarti transaksi
gagal dibuat. Key yang sama dengan body berbeda menghasilkan
`409 idempotency_conflict`.

Retry mengembalikan transaksi semula dengan status terbaru dan tenggat semula;
tidak memperpanjang waktu pembayaran. Untuk percobaan baru setelah hasil akhir
`expired`, gunakan key baru. `reference_id` boleh tetap ID pesanan yang sama.

## 3. Tampilkan pembayaran

### Pilihan A — Halaman pembayaran Atlas

Setelah menyimpan respons, backend mengembalikan `payment_url` kepada frontend,
lalu frontend mengarahkan pembayar ke URL tersebut. Gunakan URL dari respons apa
adanya. Atlas menangani gambar QRIS, total, countdown, dan pembaruan status.

Saat hasil final `success` atau `expired`, halaman Atlas menampilkan hasil selama
lima detik lalu kembali ke `callback_url`. Pembayar juga dapat memilih kembali
segera. Parameter lama dipertahankan, sedangkan `transaction_id` dan `status`
ditambahkan atau diganti:

```text
https://toko.example.com/pembayaran/hasil?order=ORDER-123&transaction_id=TRANSACTION_ID&status=success
```

**Callback adalah navigasi browser, bukan notifikasi server atau bukti bayar.**
Pada halaman hasil, minta backend membaca status Atlas dan memeriksa hubungan
transaksi dengan pesanan serta pelanggan. Jangan melunasi pesanan berdasarkan
`status=success` dari URL; parameter tersebut dapat diedit.

Pembayar dapat menutup tab sebelum kembali. Gunakan webhook atau rekonsiliasi
backend agar pemenuhan pesanan tidak bergantung pada callback.

### Pilihan B — Checkout di aplikasi sendiri

Gunakan endpoint dan header yang sama, dengan body berikut dan idempotency key
untuk percobaan tersebut. Jangan mengganti body pada key yang sudah dipakai mode A.

```json
{
  "merchant_code": "toko-saya",
  "amount": 25000,
  "mode": "qris_payload",
  "reference_id": "ORDER-123",
  "description": "Pembayaran pesanan ORDER-123"
}
```

Respons menyertakan `data.qris_payload`, yaitu **teks QRIS, bukan URL gambar**.
Encode teks tersebut apa adanya memakai pembuat QR di aplikasi Anda; jangan
mengubah nominal atau isi payload. Tampilkan QR berkontras tinggi dengan ruang
putih di sekelilingnya, nama Merchant, `total`, status, dan sisa waktu.

Tampilkan QR **hanya jika status `pending` dan waktu belum mencapai `expires_at`**.
Sembunyikan tepat pada tenggat, termasuk ketika request status gagal atau respons
terakhir masih `pending`. API privat menyimpan payload historis setelah expired;
payload yang masih ada bukan izin untuk tetap menampilkannya.

Frontend dapat meminta status ke backend Anda setiap **10 detik**. Backend
membaca status Atlas atau hasil webhook yang sudah tersimpan. Jeda polling saat
tab tersembunyi, periksa lagi saat tab aktif, dan hentikan setelah status final.
Terus pantau hasil selama `verifying`; tidak ada tambahan waktu untuk membayar.
Gunakan tenggat respons, bukan countdown 15 menit yang di-hardcode.

## 4. Baca dan terapkan status pembayaran

```bash
curl "$ATLAS_BASE_URL/api/v1/transactions/TRANSACTION_ID" \
  --header "Authorization: Bearer $ATLAS_API_KEY"
```

Respons berbentuk `{"data": {...}}` dengan snapshot transaksi dan status terbaru.
Pembacaan ini tidak memicu pengecekan langsung ke provider; Atlas melakukan
pengecekan pembayaran di background.

| Status | Perlakuan di aplikasi |
| --- | --- |
| `pending` | Menunggu pembayaran. Tampilkan QR hanya sebelum `expires_at`. |
| `verifying` | Waktu membayar sudah habis; Atlas menyelesaikan pengecekan pembayaran tepat waktu. Sembunyikan QR dan tunggu hasil. |
| `success` | Final. Pembayaran terkonfirmasi; pesanan boleh dipenuhi setelah validasi hubungan dan nominal. |
| `expired` | Final. Pembayaran tidak terkonfirmasi dalam jendela Atlas; jangan memenuhi pesanan otomatis. |

Status dapat langsung berubah dari `pending` ke `success`. Jangan mensyaratkan
event `verifying` lebih dulu. Jendela pengecekan saat ini dua menit setelah
expiry; gunakan `checking_ends_at` dari respons. Jika pengecekan gagal atau layanan
terlambat memperbarui status, jangan menetapkan hasil final sendiri dari timer.

`expired` tidak membuktikan uang pasti tidak masuk. QRIS tidak dapat dicabut di
provider setelah tenggat; laporan pembayaran terlambat memerlukan penanganan
terpisah dan tidak mengubah status final transaksi Atlas.

Sebelum melunasi pesanan, cocokkan data terverifikasi dengan catatan backend:
`id`, `kind=payment`, `merchant_code`, `reference_id`, `amount`, dan `total`
percobaan tersebut. Pastikan pesanan memang milik pelanggan yang mengaksesnya.
ID transaksi valid saja belum membuktikan pembayaran untuk pesanan yang sedang
dibuka.

## 5. Terima webhook di backend

Sediakan endpoint publik, misalnya `POST https://toko.example.com/webhooks/atlas`.
Endpoint ini menerima request server Atlas, tanpa sesi browser. Tujuan loopback
atau jaringan privat seperti `localhost` tidak dapat dipakai; untuk pengembangan
lokal gunakan endpoint HTTPS publik yang meneruskan request ke server Anda.

Atlas mengirim event `payment.pending`, `payment.verifying`, `payment.success`,
dan `payment.expired`. Contoh body berikut **dipersingkat**:

```json
{
  "id": "EVENT_ID",
  "type": "payment.success",
  "contract_version": 1,
  "occurred_at": "2026-11-16T10:02:00Z",
  "payment": {
    "id": "TRANSACTION_ID",
    "kind": "payment",
    "merchant_code": "toko-saya",
    "reference_id": "ORDER-123",
    "amount": 25000,
    "unique_code": 123,
    "total": 25123,
    "status": "success",
    "status_version": 2
  }
}
```

Body sebenarnya memuat snapshot privat pembayaran, termasuk metadata jika ada.
Jangan meneruskan seluruh event ke browser.

### Verifikasi signature sebelum memproses event

| Header | Isi |
| --- | --- |
| `X-Atlas-Event-Id` | ID event, harus sama dengan `id` pada body. |
| `X-Atlas-Timestamp` | Waktu pengiriman dalam Unix detik. |
| `X-Atlas-Signature` | `v1=` diikuti 64 karakter hex lowercase hasil HMAC-SHA256. |

Tangkap **byte body HTTP asli sebelum middleware mem-parse JSON**. Algoritme
berikut adalah pseudocode, bukan pemanggilan library tertentu:

```text
timestamp = header X-Atlas-Timestamp sebagai teks digit ASCII
signature = header X-Atlas-Signature
tolak jika format header tidak valid
tolak jika selisih absolut waktu server dan timestamp lebih dari 300 detik

message = ASCII(timestamp + ".") || raw_body_bytes
expected = HMAC_SHA256(key=UTF8(webhook_secret), message=message)
received = HEX_DECODE(signature setelah prefix "v1=")
tolak jika digest berbeda, gunakan perbandingan constant-time

event = JSON_PARSE(raw_body_bytes)
pastikan event.id == header X-Atlas-Event-Id
pastikan event.contract_version == 1
pastikan event.type sesuai payment.status dan kontrak yang didukung
```

`||` berarti penggabungan byte. Secret dipakai sebagai teks UTF-8, **tidak**
di-decode sebagai hex/base64. Jangan membuat ulang JSON untuk menghitung HMAC:
perbedaan spasi atau urutan field akan menghasilkan signature berbeda.

Sinkronkan jam server. Freshness diperiksa dari timestamp header pengiriman,
bukan `occurred_at`; event lama dapat dikirim ulang dengan signature dan timestamp
baru. Ketika secret dirotasi, request yang sedang berjalan mungkin masih memakai
secret sebelumnya; koordinasikan penerimaan secret lama selama transisi singkat.

### Simpan hasil secara idempoten

Pengiriman bisa berulang dan tidak dijamin berurutan. Setelah signature valid:

1. Simpan event secara persisten dengan **unique constraint pada event ID**.
2. Cocokkan pembayaran dengan pesanan seperti pada bagian 4. Webhook dapat tiba
   sebelum respons pembuatan berhasil disimpan. Simpan event yang belum terhubung
   untuk direkonsiliasi; jangan menghilangkannya dengan menganggapnya selesai.
3. Terapkan perubahan hanya jika `payment.status_version` lebih besar daripada
   versi yang tersimpan. Event `pending` terlambat tidak boleh menimpa `success`.
4. Untuk `success`, tandai pesanan lunas dan catat pekerjaan pemenuhan secara
   atomik. Deduplikasi juga **pada tingkat pesanan**, karena dua percobaan berbeda
   dapat sama-sama sukses. Tangani pembayaran tambahan tanpa mengirim barang dua kali.
5. Balas **HTTP 2xx setelah penyimpanan durable berhasil**. Duplikat yang sudah
   tersimpan juga dibalas 2xx. Jika penyimpanan gagal, balas non-2xx agar dapat di-retry.

Pola yang disarankan adalah inbox event persisten, lalu pemroses background yang
menerapkan status, menandai pesanan lunas, dan menulis pekerjaan pemenuhan dalam
satu transaksi database. Gunakan identitas pesanan yang sama untuk retry pekerjaan
eksternal seperti pengiriman barang atau aktivasi layanan. Jalur webhook dan
pengecekan status harus memakai logika pemenuhan idempoten yang sama.

Atlas me-retry kegagalan pengiriman otomatis dengan jeda bertahap hingga satu jam
sejak event dibuat. Non-2xx, timeout, dan redirect dianggap gagal; redirect tidak
diikuti. Balas segera setelah penyimpanan, karena timeout request default adalah
10 detik. Gunakan pembacaan status sebagai pemulihan jika webhook terlewat.

## 6. Rekonsiliasi dan penanganan error

Jalankan rekonsiliasi backend untuk percobaan yang masih belum final, terutama
setelah gangguan aplikasi atau webhook. Baca tiap ID tersimpan melalui endpoint
detail dan terapkan hasil dengan logika yang sama. Jangan hanya mengandalkan
browser pembayar tetap terbuka.

Untuk mencari percobaan berdasarkan pesanan:

```bash
curl --get "$ATLAS_BASE_URL/api/v1/transactions" \
  --header "Authorization: Bearer $ATLAS_API_KEY" \
  --data-urlencode 'kind=payment' \
  --data-urlencode 'merchant_code=toko-saya' \
  --data-urlencode 'reference_id=ORDER-123' \
  --data-urlencode 'limit=25'
```

Responsnya `{"data":{"items":[...],"next_cursor":"..."}}`. Referensi dicocokkan
persis dan peka huruf besar/kecil; beberapa percobaan dapat dikembalikan. Untuk
halaman berikutnya, kirim `cursor` berisi `next_cursor` tanpa diubah dengan filter
yang sama, sampai cursor kosong. Jangan menganggap item terbaru selalu satu-satunya
pembayaran pesanan.

Error API berbentuk:

```json
{
  "error": {
    "code": "insufficient_credit",
    "message": "Saldo Kredit tidak cukup untuk biaya layanan pembayaran ini.",
    "request_id": "REQUEST_ID"
  }
}
```

| HTTP / kode | Tindakan aplikasi |
| --- | --- |
| `400 validation_error` | Perbaiki input; `error.fields` dapat berisi rincian field. |
| `401 unauthenticated` | Periksa API key backend; jangan meminta pembayar login ke Atlas. |
| `403 account_frozen`, `email_unverified`, `onboarding_incomplete`, `payments_blocked` | Tampilkan pembayaran belum tersedia; masalah akses/kesiapan akun perlu diselesaikan pengelola integrasi. |
| `404 not_found` | Periksa ID/kode dan kepemilikan. ID asing dan tidak ditemukan menghasilkan respons yang sama. |
| `409 insufficient_credit` | Pembuatan belum dapat dilanjutkan karena Kredit layanan tidak cukup. |
| `409 merchant_not_ready` | Merchant belum dapat digunakan; beri tahu pengelola integrasi. |
| `409 amount_unavailable` | Total yang dapat dialokasikan tidak tersedia; coba lagi kemudian tanpa mengubah harga pesanan secara diam-diam. |
| `409 idempotency_conflict` | Key sudah dipakai untuk body berbeda; periksa percobaan tersimpan sebelum membuat percobaan baru. |
| `503 database_unavailable` / gangguan jaringan | Retry dengan jeda; untuk pembuatan, pertahankan key dan body. Jangan menyimpulkan pembayaran gagal atau sukses. |

Catat `request_id` untuk penelusuran masalah. Untuk kebutuhan backend tambahan,
`GET /api/v1/merchants` membaca kode/kesiapan Merchant dan
`GET /api/v1/credit-balance` membaca Kredit, keduanya memakai Bearer API key.
Pemeriksaan awal tersebut tidak menggantikan hasil validasi saat membuat transaksi.

**Alur selesai:** pesanan dibuat → percobaan disimpan → transaksi Atlas dibuat →
pembayar membayar QRIS → backend menerima hasil terverifikasi → pesanan dipenuhi
sekali → halaman hasil menampilkan status dari backend.

Referensi kontrak lengkap: [OpenAPI](openapi.yaml),
[Payment API](payment-api.md), dan [Webhook](webhooks.md).
