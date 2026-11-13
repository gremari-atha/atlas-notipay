# 12: Konfigurasi Merchant dari gambar QRIS

**What to build:** Pengguna dapat memilih gambar QRIS pada onboarding atau form Merchant, melihat hasil dekode, dan menyimpan payload melalui aturan validasi yang sama dengan input teks.

**Blocked by:** 04 — Onboarding Merchant pertama dari payload QRIS.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 24–26; Implementation Decisions 4 dan 13. Form input yang dibangun di sini dapat dipakai pengelolaan Merchant tiket 11 tanpa ketergantungan balik.

- [ ] Kontrol gambar tersedia pada form Merchant/onboarding, memiliki loading/error yang jelas, dan menghasilkan payload teks sebagai konfigurasi kanonis.
- [ ] Payload hasil dekode melewati validasi TLV/CRC/statis yang sama; decoding gambar tidak menjadi jalan pintas untuk melewati validasi backend.
- [ ] Gambar tanpa QR yang terbaca, payload invalid, atau lebih dari satu kandidat yang ambigu meminta koreksi/pemilihan eksplisit, bukan menyimpan QR yang kebetulan terbaca pertama.
- [ ] Batas format/ukuran input terdokumentasi dan error dapat ditindaklanjuti. Gambar tidak menjadi state bisnis persisten tambahan atau membutuhkan object storage.
- [ ] Beralih antara gambar dan teks mempunyai keadaan form yang jelas; kegagalan decoding tidak menimpa konfigurasi yang sudah tersimpan.
- [ ] Tes memakai fixture gambar berisi QRIS valid/invalid dan memastikan hasil tersimpan sama dengan input teks. Browser mobile/desktop membuktikan upload, koreksi, serta onboarding selesai tanpa request provider.
