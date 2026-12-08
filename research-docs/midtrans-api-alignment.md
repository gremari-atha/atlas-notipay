# Penyelarasan API Atlas Notipay dengan Midtrans

Tanggal pemeriksaan: 2026-12-04. Riset dokumentasi dan source lokal, bukan uji
transaksi Midtrans atau provider. Usulan belum merupakan keputusan implementasi.

Pembaruan keputusan pemilik 2026-12-05: belum ada konsumen API/webhook dan belum
dideploy; perubahan kontrak dilakukan langsung pada v1, bukan menambah v2.
[Rencana aktif](../.scratch/midtrans-multiprovider/spec.md) mencatat scope terbaru.

## Sumber primer

- [M1: indeks referensi](https://docs.midtrans.com/reference/quick-start-1).
- [M2: QRIS charge dan notifikasi](https://docs.midtrans.com/reference/qris).
- [M3: status transaksi](https://docs.midtrans.com/reference/get-transaction-status).
- [M4: transaction details](https://docs.midtrans.com/reference/transaction-details-object).
- [M5: verifikasi notifikasi](https://docs.midtrans.com/docs/https-notification-webhooks).
- [M6: FAQ teknis](https://docs.midtrans.com/docs/technical-faq).
- [M7: kode error](https://docs.midtrans.com/docs/error-code-and-response-code).
- [M8: QRIS POS, termasuk contoh `qr_string`](https://docs.midtrans.com/docs/gopay-qris-pos-integration).

Context7 `/websites/midtrans` diperiksa, lalu halaman resmi di atas dibaca
langsung. Contoh respons pada dokumentasi dapat berbeda antar-metode; jangan
menyimpulkan kontrak semua metode dari contoh kartu kredit. OpenAPI tertanam M2
bahkan menaruh contoh body `status_code="201"` pada respons HTTP 200: status HTTP
dan kode dalam body tidak boleh diasumsikan selalu identik.

## Temuan terverifikasi

| Area | Midtrans | Atlas saat ini |
| --- | --- | --- |
| Respons charge | Objek langsung: `status_code` string, `status_message`, `transaction_id`, `order_id`, `gross_amount` string desimal, `currency`, `payment_type`, `transaction_status`, waktu, dan `actions` [M2]. Contoh POS juga menyediakan `qr_string` [M8]. | `{"data": Payment}`; uang integer rupiah; `qris_payload` dan `payment_url` [L1, L2]. |
| Baca status | `GET /v2/{order_id OR transaction_id}/status` [M3]. | `GET /api/v1/transactions/{id}`; tidak memanggil provider [L1]. |
| Status pembayaran | Untuk QRIS: `pending`, `settlement`, `expire`, `deny` [M2]. `status_code` bukan pengganti `transaction_status` [M6]. | `pending`, `verifying`, `success`, `expired` [L3, L4]. |
| Nominal | `transaction_details.gross_amount` request adalah total integer; respons `gross_amount` berupa string, misalnya `"275000.00"` [M2, M4]. | Request `amount` adalah Nominal pokok; `total = amount + unique_code`; biaya dari pokok [L2]. |
| ID pesanan | `order_id` dari integrator; dokumentasi menyebut panjang 50 dan simbol `-`, `_`, `~`, `.` [M4]. Pemakaian ulang ID aktif/sudah dibayar ditolak [M7]. | `reference_id` opsional dan tidak unik; bukan ID pesanan unik [L2]. |
| Waktu | Contoh `YYYY-MM-DD HH:mm:ss`; tabel menjelaskan GMT+7 [M2, M3]. | Timestamp RFC 3339 UTC [L2]. |
| Notifikasi | Body memuat data transaksi dan `signature_key`; rumus yang didokumentasikan `SHA512(order_id + status_code + gross_amount + ServerKey)` [M5]. | Event berversi dan immutable; autentikasi HMAC body mentah + timestamp, deduplikasi event, replay byte asli [L5, L6]. |

## Rekomendasi pemetaan respons

Ini desain Atlas yang terinspirasi Midtrans, **bukan klaim kompatibel penuh**.

| Field baru | Sumber / aturan yang disarankan |
| --- | --- |
| `status_code` | String hasil operasi HTTP Atlas; HTTP sukses membaca tidak berarti pembayaran sukses. Jangan menyalin kode bisnis Midtrans satu per satu. |
| `status_message` | Pesan hasil operasi, tidak memuat error mentah provider. |
| `transaction_id` | ID Transaksi pembayaran Atlas; bukan ID Transaksi provider. |
| `order_id` | Field baru dari integrator, unik per Pengguna untuk setiap percobaan. Jangan alias `reference_id` yang tidak unik. |
| `merchant_id` | ID Merchant Atlas Notipay; jelaskan bukan MID Midtrans atau ID merchant portal. |
| `gross_amount` | **Total pembayaran**, string tepat dua desimal tanpa floating point. |
| `currency`, `payment_type` | `IDR`, `qris`; penggunaan koneksi GoPay tidak mengubahnya menjadi pembayaran wallet/deeplink GoPay. |
| `transaction_status` | `pending`/`verifying` → `pending`; `success` → `settlement`; `expired` → `expire`. Status internal tetap tersedia dalam ekstensi. |
| `transaction_time`, `expiry_time` | Waktu snapshot dalam format contoh Midtrans, secara eksplisit WIB. Timestamp RFC 3339 tetap tersedia dalam ekstensi. |
| `settlement_time` | Hanya bila ada waktu konfirmasi yang durable; jelaskan sebagai pengakuan pembayaran oleh Atlas, bukan pencairan dana provider. Jangan mengarang dari waktu baca. |
| `qr_string` | Payload QRIS tersimpan, bukan URL gambar. Ketersediaannya bukan izin membayar setelah expiry. |
| `actions` | URL gambar QR Atlas yang memang tersedia; jangan membuat URL contoh provider atau action refund/cancel palsu. |
| `redirect_url` | Payment link Atlas, bukan token/SDK Snap. |
| `atlas` | Ekstensi untuk pokok, Kode unik, biaya Kredit, status/versi internal, tenggat pengecekan, referensi, metadata, dan timestamp kanonis. |

### Batas penyelarasan

1. **Kode unik adalah perbedaan substantif.** Jika pokok Rp25.000 dan kode 123,
   `gross_amount` respons wajib `"25123.00"`. Request nominal pokok jangan dinamai
   `gross_amount`, karena hasilnya bertambah. Versi awal sebaiknya tetap memakai
   request Atlas `amount` dan `merchant_code`, bukan berpura-pura menerima request
   Core API secara identik [M4, L2].
2. `verifying` tetap nonfinal walaupun expiry membayar sudah lewat. Respons perlu
   `atlas.status`, `expiry_time`, dan batas pengecekan agar integrator tidak
   menawarkan QR sepanjang `transaction_status=pending` [L3, L4].
3. `settlement` berarti pembayaran dikenali Atlas. Atlas tidak memegang atau
   mencairkan dana pembayar; `expire` juga tidak membatalkan QR di provider [L2].
4. Jangan menerbitkan `fraud_status="accept"`: Atlas tidak menyediakan penilaian
   FDS yang dijelaskan Midtrans [M3]. Jangan mengarang `issuer`, `acquirer`, MID,
   atau nomor referensi provider dari nama koneksi. `atlas.provider` cukup sampai
   sumber atribut tersebut benar-benar terbukti.
5. Jangan mengganti HMAC Atlas menjadi `signature_key` demi kemiripan payload.
   Skema autentikasi merupakan kontrak terpisah; format respons mirip tidak
   membuat SDK/plugin Midtrans otomatis kompatibel [M5, L5].
6. Error dapat mengikuti bentuk datar `status_code`, `status_message`,
   `error_messages`, ditambah `atlas.error_code`, `request_id`, dan kesalahan field.
   HTTP Atlas tetap jujur, misalnya 401/403/404/409/503; bukan semua error HTTP 200.

## Seam dan migrasi lokal

- Serializer API integrasi baru di `internal/httpapi` memetakan hasil module
  `payment`. Jangan mengubah struct domain `Payment` untuk mengganti nama JSON
  global: struct yang sama juga dipakai dashboard dan event persisten [L1–L6].
- Sesuai klarifikasi pemilik, ubah kontrak integrasi `/api/v1/transactions` secara
  langsung tanpa v2/kompatibilitas publik ganda. Dashboard, akun, Admin, ledger dan
  checkout publik tetap memakai proyeksi masing-masing, bukan semuanya gaya charge.
- Field `order_id` memerlukan penyimpanan durable; waktu konfirmasi dapat memakai
  waktu event sukses yang sudah persisten bila cukup untuk proyeksi, tanpa kolom
  duplikat yang tidak perlu. Migrasi additive, transaksi historis lokal tidak
  dipaksa memiliki ID pesanan palsu. Representasi baru membaca transaksi lama
  dengan `order_id` dihilangkan dan keterbatasan didokumentasikan.
- Format webhook baru langsung selaras respons integrasi, tanpa opt-in per
  Merchant. Skema event tetap ditandai dan payload disimpan immutable; replay
  tidak boleh memformat ulang event historis lokal [L5, L6].
- Tetap gunakan otorisasi API key Atlas dan idempotensi persisten. Tidak perlu
  menambahkan Basic Auth, ServerKey/ClientKey, atau kompatibilitas Snap untuk
  tujuan penyelarasan respons ini.

## Referensi lokal

- L1: [`internal/httpapi/integration.go`](../internal/httpapi/integration.go).
- L2: [`docs/payment-api.md`](../docs/payment-api.md).
- L3: [`internal/payment/lifecycle.go`](../internal/payment/lifecycle.go).
- L4: [`internal/payment/worker.go`](../internal/payment/worker.go).
- L5: [`docs/webhooks.md`](../docs/webhooks.md).
- L6: [`internal/payment/payment.go`](../internal/payment/payment.go),
  [`internal/payment/webhook.go`](../internal/payment/webhook.go).
