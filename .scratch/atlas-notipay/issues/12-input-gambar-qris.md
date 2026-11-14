# 12: Konfigurasi Merchant dari gambar QRIS

**What to build:** Pengguna dapat memilih gambar QRIS pada onboarding atau form Merchant, melihat hasil dekode, dan menyimpan payload melalui aturan validasi yang sama dengan input teks.

**Blocked by:** 04 — Onboarding Merchant pertama dari payload QRIS.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 24–26; Implementation Decisions 4 dan 13. Form input yang dibangun di sini dapat dipakai pengelolaan Merchant tiket 11 tanpa ketergantungan balik.

- [x] Kontrol gambar tersedia pada form Merchant/onboarding, memiliki loading/error yang jelas, dan menghasilkan payload teks sebagai konfigurasi kanonis.
- [x] Payload hasil dekode melewati validasi TLV/CRC/statis yang sama; decoding gambar tidak menjadi jalan pintas untuk melewati validasi backend.
- [x] Gambar tanpa QR yang terbaca, payload invalid, atau lebih dari satu kandidat yang ambigu meminta koreksi/pemilihan eksplisit, bukan menyimpan QR yang kebetulan terbaca pertama.
- [x] Batas format/ukuran input terdokumentasi dan error dapat ditindaklanjuti. Gambar tidak menjadi state bisnis persisten tambahan atau membutuhkan object storage.
- [x] Beralih antara gambar dan teks mempunyai keadaan form yang jelas; kegagalan decoding tidak menimpa konfigurasi yang sudah tersimpan.
- [x] Tes memakai fixture gambar berisi QRIS valid/invalid dan memastikan hasil tersimpan sama dengan input teks. Browser mobile/desktop membuktikan upload, koreksi, serta onboarding selesai tanpa request provider.

## Comments

### Implementasi — 2026-11-14

- Pengguna menyetujui seam browser desktop/mobile dan HTTP Go + PostgreSQL nyata sebelum TDD. Baseline: `0ed2b29dbcefb95085168b24591559d0cde00c63`; perubahan direview sebelum commit melalui diff staging terhadap baseline ini.
- `QRISInput` dipakai onboarding serta tambah/ubah Merchant. ZXing WASM berjalan pada Web Worker browser; aset worker/WASM disajikan origin aplikasi, bukan CDN. Gambar tidak diunggah/disimpan dan tidak menambah endpoint, database state, atau object storage. Satu hasil mengisi field teks kanonis; beberapa payload berbeda memerlukan pilih kandidat, pratinjau, dan konfirmasi eksplisit. Dekode tidak mengklaim validitas atau kepemilikan.
- Header PNG/JPEG dan dimensi diperiksa sebelum decoding raster: maksimal 5 MiB, 8.192 piksel per sisi, 16.000.000 piksel; PNG animasi ditolak. Timeout 15 detik menghentikan worker. Batas dan langkah koreksi ada pada form dan README. Format lain perlu diekspor sebagai PNG/JPEG statis.
- Membaca/error/pilihan belum dikonfirmasi memblokir simpan termasuk requestSubmit, bukan hanya tombol. Gunakan teks, pengeditan teks, pemilihan gambar baru, dan penutupan form membatalkan worker; hasil tertunda tidak menimpa draf. Kegagalan decoding mempertahankan teks serta konfigurasi tersimpan. Kedua input terkunci saat transaksi aktif dan penguncian backend tetap otoritatif.
- Tidak ada validator QRIS duplikat di frontend. Penyimpanan memakai JSON `qris_payload` dan jalur validasi Go TLV/CRC/statis/Indonesia/IDR yang sama dengan teks. Fixture PNG/JPEG valid, CRC rusak, QRIS dinamis, non-QRIS, ambigu, tanpa QR dan dimensi berlebih beserta generator independen ada di `web/tests/fixtures/qris/`.
- Tes browser memeriksa kesetaraan payload tersimpan melalui HTTP, onboarding/koreksi desktop dan emulasi mobile Chromium, tidak ada request provider atau origin eksternal, tambah/ubah Merchant, validasi backend, field terkunci, pembatalan dekode lambat, kegagalan aset WASM dan timeout. Ini bukan bukti Safari/perangkat fisik atau penerimaan pembayaran provider; decoder hanya menawarkan simbol yang berhasil terbaca, bukan jaminan menemukan seluruh QR rusak/tersembunyi.
- TDD membuktikan red kontrol gambar belum tersedia, red kandidat ambigu belum dapat dipilih, dan red format/batas belum ditolak dengan instruksi spesifik, lalu green masing-masing. `make check` dan tes Go terarah invalid QRIS/no outbound/penguncian Merchant lulus. Review independen **Standards: 0 temuan** dan **Spec: 0 temuan**; tidak ada perubahan scope atau aturan backend.
- Verifikasi akhir `make test` lulus: Go vet, TypeScript, seluruh Go `-race ./... -count=1` (paket integrasi PostgreSQL 619,700 detik), serta 36 tes browser sebelum restart + 36 sesudah restart + 1 outage (**73 eksekusi**). Delapan skenario gambar lulus pada kedua tahap; seluruh container/network/volume project tes dibersihkan tanpa mengubah data deployment lokal. `git diff --check` lulus.
