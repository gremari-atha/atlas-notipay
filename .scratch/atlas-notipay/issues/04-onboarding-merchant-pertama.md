# 04: Onboarding Merchant pertama dari payload QRIS

**What to build:** Pengguna terverifikasi mengisi Merchant pertama dari payload QRIS statis, menyimpan Koneksi provider, dan langsung masuk dashboard dengan saldo serta riwayat bonus. Penyelesaian onboarding hanya membutuhkan data yang valid lokal, bukan keberhasilan akses Shopee.

**Blocked by:** 03 — Registrasi email, verifikasi, dan bonus Kredit.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 18–24, 26–27, 29–32, 79, 89; Implementation Decisions 3–4, 8–9, 13.

- [x] Form memuat nama, kode, QRIS statis teks, provider ShopeePay, token tidak kosong, filter outlet opsional, rentang Kode unik default 0–999, WhatsApp valid, dan URL webhook opsional.
- [x] Kode Merchant hanya huruf/angka, minus, underscore, unik dalam akun dan disimpan sebagai identitas tetap. Rentang bilangan bulat inklusif memvalidasi minimum 0 dan maksimum setidaknya minimum.
- [x] Parser TLV dan validasi CRC/tag wajib menolak payload rusak, duplikasi yang dilarang, mata uang/negara tidak sesuai, atau QRIS dinamis. Error dapat ditindaklanjuti dari form.
- [x] Merchant dan Koneksi provider merupakan record berbeda dengan kepemilikan jelas. Token dan secret webhook yang dibuat sistem terenkripsi; read API menyamarkannya. Koneksi pertama berstatus belum diuji.
- [x] Penyimpanan Merchant pertama dan penanda onboarding selesai atomik. Tidak ada request provider atau pembayaran percobaan pada jalur penyimpanan.
- [x] Sebelum selesai, browser lain tetap mendapat form tanpa draf lintas browser. Setelah selesai, penanda permanen memungkinkan akses dashboard meskipun kesiapan Merchant kelak berubah.
- [x] Dashboard awal memakai shell responsif dan menampilkan Merchant, saldo 1.000, serta riwayat bonus dari API. Bukan data contoh hardcoded.
- [x] Backend membatasi akses Merchant/koneksi/ledger pada pemiliknya. Data yang tidak valid tidak meninggalkan koneksi atau Merchant parsial.
- [x] Tes HTTP/PostgreSQL membuktikan validasi QRIS, atomisitas onboarding, kepemilikan, dan tidak adanya panggilan provider. Browser membuktikan form, error, browser baru, dan dashboard setelah penyimpanan.
- [x] Pengelolaan beberapa Merchant dilanjutkan tiket 11, input gambar tiket 12, dan pengiriman webhook tiket 16; penyimpanan awal sudah memakai model yang kompatibel tanpa menuntut fitur tersebut selesai.

## Comments

### Implementasi — 2026-11-13

- Dua seam disetujui pengguna sebelum TDD: HTTP Go dengan PostgreSQL nyata dan browser melalui Caddy. Baseline review: `a5ded07`.
- Module `internal/merchant` membungkus validasi konfigurasi/QRIS, penyimpanan Merchant dan koneksi terpisah, serta proyeksi baca privat. Migrasi `004` menambah kepemilikan/FK, kode tetap unik per akun termasuk arsip, dan status koneksi `untested`.
- Simpan pertama mengunci Pengguna dan meng-commit Merchant, koneksi, serta penanda onboarding permanen dalam satu transaksi. Rollback setelah insert kedua record, delapan penyimpanan bersamaan, retry, kode arsip, dan restart diuji melalui HTTP; SQL hanya menyiapkan fixture. Akses dashboard tetap terbuka setelah fixture kredensial ditolak/Merchant diarsipkan.
- Token dan secret webhook acak disimpan memakai AES-256-GCM, envelope berversi, nonce acak, dan authenticated data terikat tujuan/pemilik/record. `SECRETS_ENCRYPTION_KEY` berupa 64 karakter hex diperlukan untuk menulis rahasia; kosong menolak penyimpanan tanpa plaintext, salah format menolak startup. Semua respons menyamarkan rahasia. Enkripsi at-rest diperiksa lewat review kode, bukan assertion format privat pada tes HTTP.
- Validator membaca TLV/nested template, CRC asli, duplikasi/tag wajib, statis/IDR/Indonesia, sintaks GUI, dan field wajib bahasa alternatif. Fixture QRIS sintetis tidak dapat dibayar; CRC literal dihitung independen memakai Python `binascii.crc_hqx`. Tidak ada panggilan provider, webhook, atau pembayaran percobaan; transport HTTP keluar dijebak dalam tes.
- Rentang menerima integer inklusif 0–9223372036854775807. Input browser diserialisasi tanpa pembulatan Number; respons baca mengirim batas sebagai string desimal dan tampilan menggunakan BigInt. HTTP menguji maksimum int64 dan template Unicode; browser menguji batas di atas 2^53.
- Browser membuktikan form/error, penolakan QRIS dinamis, draf tidak terlihat browser kedua, lalu dashboard berisi Merchant/saldo/bonus dari API di kedua browser. Viewport 360/768/1440 tidak overflow; axe tidak mendeteksi pelanggaran pada form/dashboard yang diuji. Tes akun terarah lulus sebelum/sesudah restart stack serta tes outage PostgreSQL.
- Review paralel Standards/Spec menemukan pembulatan rentang dan validasi template kurang ketat; keduanya diperbaiki. Assertion enkripsi terikat detail privat dihapus; defaults rentang dinormalisasi sekali. Review ulang: tidak ada temuan serius di kedua sumbu; duplikasi endpoint baca bertipe berbeda dipertahankan tanpa abstraksi generik spekulatif.
- OpenAPI 0.4 tervalidasi menggunakan Redocly minimal (tanpa error; peringatan metadata operasi/server tetap non-blocking). Konfigurasi enkripsi, keterbatasan dan pemulihan respons terputus didokumentasikan di README/.env.example.
- `make test` lulus: Go vet, TypeScript, seluruh tes Go dengan race detector (17 tes HTTP utama beserta subtest dan kontrak provider offline), serta 25 eksekusi browser (12 awal, 12 sesudah restart, 1 saat database mati). Setelah layout akhir memakai grid bawaan tanpa arbitrary value, tes browser akun diulang dan lulus sebelum/sesudah restart beserta outage (7 eksekusi). Log lokal: `/tmp/opencode/atlas-notipay-04-test.log` dan `/tmp/opencode/atlas-notipay-04-browser-final.log`.
- Pengelolaan beberapa Merchant/rotasi secret, input gambar, integrasi Shopee nyata, pembayaran, serta pengiriman webhook tetap tiket berikutnya. Tidak ada uji pembayaran/provider live yang dijalankan atau diklaim.
