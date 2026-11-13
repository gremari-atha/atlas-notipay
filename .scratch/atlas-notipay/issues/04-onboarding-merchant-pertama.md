# 04: Onboarding Merchant pertama dari payload QRIS

**What to build:** Pengguna terverifikasi mengisi Merchant pertama dari payload QRIS statis, menyimpan Koneksi provider, dan langsung masuk dashboard dengan saldo serta riwayat bonus. Penyelesaian onboarding hanya membutuhkan data yang valid lokal, bukan keberhasilan akses Shopee.

**Blocked by:** 03 — Registrasi email, verifikasi, dan bonus Kredit.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 18–24, 26–27, 29–32, 79, 89; Implementation Decisions 3–4, 8–9, 13.

- [ ] Form memuat nama, kode, QRIS statis teks, provider ShopeePay, token tidak kosong, filter outlet opsional, rentang Kode unik default 0–999, WhatsApp valid, dan URL webhook opsional.
- [ ] Kode Merchant hanya huruf/angka, minus, underscore, unik dalam akun dan disimpan sebagai identitas tetap. Rentang bilangan bulat inklusif memvalidasi minimum 0 dan maksimum setidaknya minimum.
- [ ] Parser TLV dan validasi CRC/tag wajib menolak payload rusak, duplikasi yang dilarang, mata uang/negara tidak sesuai, atau QRIS dinamis. Error dapat ditindaklanjuti dari form.
- [ ] Merchant dan Koneksi provider merupakan record berbeda dengan kepemilikan jelas. Token dan secret webhook yang dibuat sistem terenkripsi; read API menyamarkannya. Koneksi pertama berstatus belum diuji.
- [ ] Penyimpanan Merchant pertama dan penanda onboarding selesai atomik. Tidak ada request provider atau pembayaran percobaan pada jalur penyimpanan.
- [ ] Sebelum selesai, browser lain tetap mendapat form tanpa draf lintas browser. Setelah selesai, penanda permanen memungkinkan akses dashboard meskipun kesiapan Merchant kelak berubah.
- [ ] Dashboard awal memakai shell responsif dan menampilkan Merchant, saldo 1.000, serta riwayat bonus dari API. Bukan data contoh hardcoded.
- [ ] Backend membatasi akses Merchant/koneksi/ledger pada pemiliknya. Data yang tidak valid tidak meninggalkan koneksi atau Merchant parsial.
- [ ] Tes HTTP/PostgreSQL membuktikan validasi QRIS, atomisitas onboarding, kepemilikan, dan tidak adanya panggilan provider. Browser membuktikan form, error, browser baru, dan dashboard setelah penyimpanan.
- [ ] Pengelolaan beberapa Merchant dilanjutkan tiket 11, input gambar tiket 12, dan pengiriman webhook tiket 16; penyimpanan awal sudah memakai model yang kompatibel tanpa menuntut fitur tersebut selesai.
