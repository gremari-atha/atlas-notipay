# Kosakata QRIS ala Midtrans, sesi HTTP dan dua provider

> Dukungan dua provider digantikan [ADR 0004](0004-gopay-satu-satunya-provider.md).
> Kontrak integrasi dan fencing tetap berlaku; runtime hanya GoPay.

Pada 2026-12-05 pemilik memilih mengubah kontrak transaksi `/api/v1` langsung,
karena belum ada konsumen eksternal, serta mewajibkan login dan pemulihan sesi
ShopeePay lewat HTTP langsung. Respons/webhook baru memakai kosakata QRIS
Midtrans, tetapi request, Bearer keys, HMAC, tenggat dan pengenalan pembayaran
tetap Atlas; tidak menjanjikan kompatibilitas SDK, Snap atau signature Midtrans.

Sesi induk/cookie dan token provider disimpan terenkripsi, dipisahkan dari adapter
feed. Refresh memakai lease dan version fencing; berhasil refresh bukan berhasil
membaca transaksi. Sesi induk dicabut/OTP/CAPTCHA memerlukan reconnect pemilik,
tanpa menyimpan password/OTP, browser automation, atau fingerprint bersama.
GoPay menjadi provider kedua dengan scope eksplisit. Implementasi awal hanya
impor sesi; setelah koreksi pemilik pada 2026-12-05, alur utama diganti login
nomor/OTP dan discovery merchant/outlet menggunakan referensi MerchantID yang
sudah menyediakan endpoint tersebut. Impor hanya jalur backend sesi terdahulu,
bukan kewajiban pemilik memperoleh access token sendiri. ID merchant search
menjadi scope feed, bukan menganggap POP QRIS sama dengan `store_id`. Wire GoBiz
source tetap hipotesis untuk target **GoPay Merchant satu outlet** sampai uji live
berizin, bukan alasan mengganti target.

Keputusan ini memperluas batas list-only/token manual ADR 0001; tidak mengganti
aturan uang/waktu, complete-search gate, namespace konsumsi koneksi persisten,
atau efek keuangan atomik. ID koneksi, histori ledger dan byte event lama tetap
utuh. Alternatif format publik ganda/v2 ditolak untuk menghindari kompleksitas
kompatibilitas sebelum rilis; hanya replay internal yang mempertahankan skema
event historis. Lihat [kontrak](../payment-api.md), [sesi](../provider-sessions.md),
dan [GoPay](../gopay-contract.md) untuk batas bukti serta operasi.
