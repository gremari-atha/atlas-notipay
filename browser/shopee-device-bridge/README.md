# Atlas — perangkat ShopeePay

Ekstensi lokal **untuk uji berizin**, bukan rilis produksi/store. Meneruskan
report dari browser pemilik, tanpa membaca password, OTP, cookie, atau token.
Tidak menjalankan browser automation atau memuat kode jarak jauh ke Atlas.

Panduan pemasangan, alur pengguna, izin, dan batas keamanan:
[docs/shopee-device-bridge.md](../../docs/shopee-device-bridge.md).

```sh
node --test browser/shopee-device-bridge/bridge.test.mjs browser/shopee-device-bridge/background.test.mjs
node web/scripts/test-shopee-device-extension.mjs
```

Metode belum terverifikasi terhadap issuer perangkat/OTP Shopee asli. Jangan
menghapus guard degraded atau memakai report pihak lain untuk membuat uji lulus.
