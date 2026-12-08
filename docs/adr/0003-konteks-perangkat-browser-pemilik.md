# Konteks perangkat ShopeePay melalui browser pemilik

> **Digantikan [ADR 0004](0004-gopay-satu-satunya-provider.md):** provider dan
> ekstensi dihapus. Dokumen ini hanya catatan keputusan historis.

Pada 2026-12-05 pemilik menyetujui tahap verifikasi perangkat melalui browser
pengguna, tanpa browser automation, setelah inspeksi aset resmi tidak menemukan
generator report HTTP-only yang sah. Ini memperluas ADR 0002 **hanya untuk tahap
perangkat**: portal resmi menjalankan SDK-nya di perangkat nyata pengguna;
penghubung lokal yang diaktifkan pengguna meneruskan report tanpa membaca
password/OTP/cookie atau respons token. Autentikasi lanjutan, discovery,
pembacaan transaksi dan refresh tetap HTTP langsung.

Pairing singkat dipatok ke origin, tab, dokumen, dan nonce; pengiriman sekali
pakai serta TTL membatasi kebocoran salah tujuan dan replay tak sengaja. Ini
bukan attestation server atau bukti bahwa Shopee mendukung integrasi pihak
ketiga. Report/UA/waktu dari pemilik tidak membuktikan kesamaan cookie/IP/TLS;
validasi provider tetap menentukan. Tidak memuat SDK obfuscated ke origin Atlas,
tidak memalsukan telemetry, tidak membagikan fingerprint antar pengguna, dan
tidak menganggap HTTP 200 sebagai OTP terkirim. Distribusi ekstensi produksi
dan login/refresh live tetap belum terverifikasi. Lihat
[runbook](../shopee-device-bridge.md) serta [bukti inspeksi](../../research-docs/shopee-device-context-public-assets.md).
