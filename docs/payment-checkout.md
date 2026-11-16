# Checkout publik — tiket 29

## Batas perubahan

Halaman `/pay/*` menggunakan shell pembayaran mandiri, termasuk ketika pembuka
memiliki sesi Pengguna/Admin. Identitas Atlas tidak menjadi tautan; shell tidak
memasang provider notifikasi dashboard atau meminta tarif marketing. Halaman lain
memakai [shell sesuai konteks](navigation.md) sejak tiket 30; penyederhanaan isi
dashboard dilanjutkan pada tiket 31/32.

Total pembayaran, Merchant, QRIS, satu status, dan sisa waktu menjadi informasi
primer. Detail pembayaran dan Butuh bantuan menggunakan disclosure Base UI yang
dapat dioperasikan dengan keyboard. Hasil expired berarti tidak terkonfirmasi,
bukan kepastian dana tidak diterima. Kontak bantuan berasal dari snapshot publik:
Merchant untuk pembayaran pelanggan, Atlas untuk Pembelian Kredit.

Kontrak API, settlement, dan otorisasi backend tidak diubah. Callback tetap
ditentukan backend dan hanya ditampilkan pada hasil final; keterangan integrasi
tetap berada pada dokumentasi API, bukan copy Pembayar.

## Pengujian terarah

Hasil akhir 2026-11-16: **typecheck dan build lulus; 14 skenario browser terarah
dan 1 skenario outage PostgreSQL nyata lulus, tanpa skip**. Perintah akhir memilih
`payment.spec.ts credit-purchase.spec.ts payment-history.spec.ts` dengan
`TEST_SINGLE_STAGE=1 TEST_OUTAGE_GREP='checkout service errors'`. Log lokal:
`/tmp/opencode/atlas-29-final-browser.log` dan `/tmp/opencode/atlas-29-build.log`.

Seam disepakati: checkout melalui browser dengan API/PostgreSQL dan provider
sintetis nyata; jaringan dan waktu browser dikontrol khusus skenario gangguan,
expiry, dan polling. Provider sintetis bukan bukti penerimaan pembayaran live.

Untuk satu lintasan stack tanpa restart/outage lintas aplikasi:

```sh
TEST_SINGLE_STAGE=1 node web/scripts/test-stack.mjs payment.spec.ts credit-purchase.spec.ts
```

Untuk menambahkan hanya error checkout akibat outage PostgreSQL nyata, tambahkan
`TEST_OUTAGE_GREP='checkout service errors'` pada perintah tersebut.

Skenario terarah:

- Tamu, sesi Pengguna, dan sesi Admin: checkout, link tidak valid/tidak ditemukan,
  loading QRIS, gangguan polling, dan error layanan tanpa navigasi umum.
- Total selalu terlihat; rincian nominal/deskripsi hanya saat disclosure dibuka;
  Enter/Space, fokus trigger, Tab ke kontak WhatsApp, dan pemeriksaan axe.
- QRIS hasil screenshot didekode ulang pada 360/1440 px, tema terang/gelap.
- QRIS hilang tepat pada tenggat (masih terlihat 1 ms sebelumnya), meski pending
  dan transport gagal; poll 10 detik, pause/resume tab, berhenti setelah final.
- Coba lagi untuk polling dan pemuatan gambar QRIS tanpa membuat pembayaran baru.
- Settlement melalui worker/provider sintetis, proyeksi publik tanpa bukti privat,
  hasil final setelah reload, callback manual dan otomatis setelah lima detik.
- Pembelian Kredit melalui Merchant Atlas, kontak Atlas, hasil Kredit, dan ledger
  satu kali; riwayat/detail pembayaran tetap dapat dibuka Pengguna.
- Error SSR akibat PostgreSQL dihentikan tidak mengarang hasil pembayaran dan
  tetap menawarkan pemuatan ulang halaman pembayaran.

Tanpa `TEST_SINGLE_STAGE=1`, perilaku harness lengkap tidak berubah. Flag ini tidak
menjalankan tes backend; API, PostgreSQL, dan worker hanya menjadi fixture.

Full suite lintas aplikasi, persistensi restart menyeluruh, dan uji kapasitas
sengaja ditunda ke tiket 28. Tidak ada alasan perubahan kontrak backend untuk
menambahkan tes Go pada tiket presentasi ini.

## Bukti visual

Sebelum perubahan (checkout nyata melalui Caddy):

| Status | Mobile 360 px | Desktop 1440 px |
| --- | --- | --- |
| Pending | [gambar](evidence/29/before/pending-360.png) | [gambar](evidence/29/before/pending-1440.png) |
| Expired | [gambar](evidence/29/before/expired-360.png) | [gambar](evidence/29/before/expired-1440.png) |

Pada mobile sebelum perubahan, QRIS baru terlihat setelah navbar, heading,
pengulangan status, rincian nominal, dan tenggat; tinggi halaman sekitar 1.440 px.
Sesudah penyederhanaan, seluruh alur pending muat dalam viewport 360 × 900,
dengan QRIS langsung di bawah total dan status. Pada desktop, lebar checkout
dibatasi agar tidak tampak seperti dashboard dan bantuan tidak mendominasi hasil.

Sesudah perubahan:

| Status | Mobile 360 px | Desktop 1440 px |
| --- | --- | --- |
| Pending | [gambar](evidence/29/after/pending-360.png) | [gambar](evidence/29/after/pending-1440.png) |
| Expired | [gambar](evidence/29/after/expired-360.png) | [gambar](evidence/29/after/expired-1440.png) |
| Pembelian Kredit pending | [gambar](evidence/29/after/credit-pending-360.png) | [gambar](evidence/29/after/credit-pending-1440.png) |
| Pembelian Kredit sukses | [gambar](evidence/29/after/credit-success-360.png) | [gambar](evidence/29/after/credit-success-1440.png) |
| Gangguan layanan | [gambar](evidence/29/after/service-error-360.png) | [gambar](evidence/29/after/service-error-1440.png) |

Review keadaan khusus: [verifying ketika koneksi gagal](evidence/29/after/verifying-network-error.png)
tetap menampilkan satu status pemeriksaan, tanpa QRIS atau klaim expired;
[gangguan koneksi awal](evidence/29/after/connection-error.png) menawarkan Coba lagi
tanpa mengarang hasil. QRIS [terang mobile](evidence/29/after/qris-light-360.png)
dan [gelap desktop](evidence/29/after/qris-dark-1440.png) tetap hitam di atas putih
dengan quiet zone dari gambar asli, bukan bergantung warna latar tema.
