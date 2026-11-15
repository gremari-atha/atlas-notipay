# 29: Payment page minimalis dan fokus pembayaran

**What to build:** Pembayar membuka halaman yang bersih dan langsung memahami kepada siapa, berapa, dan bagaimana membayar. QRIS dan status menjadi pusat perhatian, dengan identitas Atlas kecil tanpa navigasi marketing. Rincian dan bantuan tersedia saat diperlukan, bukan mendominasi tampilan.

**Blocked by:** 14 — API pembuatan pembayaran dua mode; 19 — Pembelian Kredit melalui Merchant Atlas.

Status: ready-for-agent

**Acuan:** Revisi UI/UX yang disepakati pengguna pada 2026-11-16; spesifikasi Atlas Notipay, khususnya pengalaman Pembayar dan User Stories 62–72. Keputusan presentasi pada tiket ini memperjelas penyederhanaan UI yang diinginkan setelah pengujian langsung. Perilaku status, expiry, polling, callback, dan kontak bantuan tetap mengikuti kontrak pembayaran.

- [x] Halaman pembayaran mempunyai layout mandiri. Tidak ada navbar marketing, login/daftar, akun, lonceng notifikasi, CTA menuju dashboard, atau footer promosi, termasuk ketika Pembayar kebetulan sudah login sebagai Pengguna/Admin.
- [x] Identitas Atlas tampil kecil sebagai logo/nama tanpa tautan marketing. Nama Merchant dan Total pembayaran langsung terbaca; QRIS, satu status utama, dan countdown merupakan informasi primer.
- [x] Status tidak diulang sebagai heading, badge, dan paragraf yang menyampaikan hal sama. Copy berbicara kepada Pembayar dengan kalimat pendek dan tindakan yang relevan.
- [x] Rincian Nominal pokok/Kode unik, deskripsi panjang, dan informasi pembayaran tambahan dapat dibuka melalui Detail pembayaran. Pembayar tidak harus membuka rincian untuk mengetahui total atau menyelesaikan pembayaran.
- [x] Petunjuk singkat dan kontak WhatsApp tersedia melalui Butuh bantuan atau tindakan bantuan yang mudah ditemukan. Saat expired/gagal memuat, bantuan atau coba lagi tampil sesuai masalah, bukan tersembunyi di tooltip.
- [x] Informasi API, signature webhook, verifikasi callback, namespace provider, dan catatan implementasi tidak menjadi copy Pembayar. Penjelasan batas layanan yang diperlukan ditempatkan ringkas dalam konteks bantuan, tidak diulang pada setiap status.
- [x] Pending menampilkan QRIS dan sisa waktu; QRIS hilang tepat pada expiry meskipun status poll terakhir masih pending. Verifying menampilkan satu pesan pemeriksaan; success/expired mengganti area utama dengan hasil yang jelas.
- [x] Pada expired gunakan makna pembayaran tidak terkonfirmasi, bukan menyatakan uang pasti tidak terkirim. Error jaringan menampilkan masalah koneksi/coba lagi tanpa mengarang hasil pembayaran.
- [x] Polling tetap 10 detik, pause/resume saat visibilitas tab berubah, dan berhenti setelah final. Penyederhanaan UI tidak membuat halaman bergantung pada sesi akun atau polling notifikasi dashboard.
- [x] Callback yang sah tetap mengembalikan Pembayar ke asal pembayaran setelah 5 detik dan menyediakan tombol kembali. Ini tindakan terkait pembayaran, bukan navigasi promosi Atlas. Tanpa callback, hasil tetap ditampilkan.
- [x] Pembelian Kredit memakai tampilan bersih yang sama dengan keterangan hasil Kredit seperlunya dan kontak bantuan Atlas. Pembayaran pelanggan memakai kontak Merchant; tidak tertukar karena layout digabung.
- [x] Loading, link tidak ditemukan/tidak valid, dan error pembayaran tetap menggunakan layout pembayaran tanpa mewarisi tautan umum Kembali ke beranda/Daftar dari shell global.
- [x] QRIS tetap tajam, berkontras baik, dan dapat dipindai pada mobile maupun desktop dan tema terang/gelap. Branding, font, Base UI, dan token Tailwind mengikuti keputusan proyek.
- [x] Disclosure dan tindakan bantuan dapat digunakan dengan keyboard, mempunyai nama yang jelas, dan mengelola fokus dengan benar. Informasi penting tidak hanya dapat dibaca melalui hover.
- [x] Sertakan bukti visual sebelum/sesudah untuk pending dan hasil final pada mobile/desktop, serta review error/verifying. Penilaian mencakup fokus pembayaran dan kepadatan informasi, bukan hanya keberhasilan assertion DOM.

## Pengujian terarah

- Jalankan typecheck dan build frontend, lalu hanya tes browser pembayaran/top-up/callback/error yang terdampak. Gunakan pemilihan skenario pada harness browser yang sudah ada; jangan memakai target agregat yang otomatis menjalankan suite backend penuh.
- Stack API/PostgreSQL dan provider fixture boleh dijalankan untuk mendukung browser. Menjalankan aplikasi backend sebagai fixture tidak berarti menjalankan seluruh tes backend.
- Tes browser lama boleh diperbarui untuk layout, label, locator, dan disclosure baru. Tetap periksa QRIS hilang pada expiry, polling/finalitas, proyeksi publik, bantuan yang tepat, dan callback. Tes yang memeriksa teks teknis lama diganti dengan perilaku yang setara, bukan dihapus tanpa pengganti.
- Uji ketiadaan navigasi Atlas pada checkout untuk tamu dan pengguna yang sudah login, termasuk error/loading. Bukti tidak boleh hanya berupa screenshot ketika semua request dimock tanpa menguji interaksi yang diubah.
- Tes backend tambahan hanya bila ada perubahan/temuan konkret pada kontrak API atau perilaku backend; pilih tes terdekat dan catat alasannya. Full suite lintas aplikasi dan uji kapasitas dilakukan pada tiket 28 setelah 29–32 selesai.
- Catat skenario yang dijalankan, hasilnya, bukti visual, dan pengujian yang sengaja ditunda ke 28. Setelah pemeriksaan relevan lulus, jangan mengulang suite besar tanpa perubahan atau kegagalan baru.

## Comments

### Implementasi — 2026-11-16

- Baseline `e7aa5a9364387ca03613119c440e13cdb99275f1`, branch `main`. Perubahan pengguna pada tiket 28 dan tiket 30–32 tidak disertakan. Seam TDD disetujui pengguna: checkout browser melalui API/PostgreSQL/provider sintetis nyata, dengan kontrol waktu dan transport hanya untuk skenario gangguan/polling.
- Shell `/pay/*` mandiri termasuk not-found/error/loading, tanpa provider notifikasi atau pembacaan tarif marketing. Total/Merchant/QRIS/status/countdown menjadi primer; detail dan bantuan menggunakan disclosure Base UI. Error status/gambar memiliki tindakan coba lagi, expired menampilkan kontak langsung, callback final tetap manual/otomatis lima detik. Tidak ada perubahan kontrak/backend pembayaran.
- TDD red→green untuk shell, detail/bantuan keyboard, loading/retry/link invalid, dan kegagalan gambar QRIS. Tes lama diperbarui untuk membuka bantuan dan memeriksa proyeksi publik sebelum callback, bukan menghapus perilaku lama. Satu kegagalan konfigurasi trace Playwright saat pengembangan diperbaiki sebelum pengujian perilaku dilanjutkan.
- **Typecheck dan build frontend lulus. Suite browser terarah akhir: 14 skenario + 1 outage PostgreSQL nyata = 15 eksekusi lulus**, tanpa skip. Perintah: `TEST_SINGLE_STAGE=1 TEST_OUTAGE_GREP='checkout service errors' node web/scripts/test-stack.mjs payment.spec.ts credit-purchase.spec.ts payment-history.spec.ts`. Riwayat dipilih karena hook status bersama tetap dipakai detail Pengguna; tidak menjalankan tes backend. Log akhir `/tmp/opencode/atlas-29-final-browser.log`, build `/tmp/opencode/atlas-29-build.log`.
- Verifikasi mencakup tamu/Pengguna/Admin untuk loading/error/link invalid; QRIS tepat expiry (masih tampak 1 ms sebelumnya), polling 10 detik/visibilitas/finalitas, bantuan yang tepat, callback terenkode/manual/otomatis, top-up dan settlement sintetis, serta decoding screenshot QRIS mobile/desktop terang/gelap dan pemeriksaan axe.
- Bukti visual dan review kepadatan/fokus pembayaran: [docs/payment-checkout.md](../../../docs/payment-checkout.md), gambar sebelum/sesudah pada `docs/evidence/29/`. Pending mobile kini muat 360×900 tanpa menggulir menuju QRIS. Hasil expired tidak mengklaim dana gagal terkirim; error/verifying tidak mengarang hasil dan tetap menyediakan bantuan/retry.
- Full suite backend/lintas aplikasi, restart menyeluruh, dan uji kapasitas **sengaja ditunda ke tiket 28**. Provider sintetis tidak diklaim sebagai verifikasi pembayaran Shopee live. Harness membersihkan resource fixture setelah selesai; tidak ada pengulangan suite besar setelah hasil relevan lulus.

#### Review Standards

- Tidak ditemukan pelanggaran standar terdokumentasi atau smell signifikan yang actionable pada diff implementasi.

#### Review Spec

- Tidak ditemukan kekurangan atau perilaku menyimpang yang actionable terhadap tiket 29. Hasil suite dan bukti visual akhir melengkapi review implementasi.
