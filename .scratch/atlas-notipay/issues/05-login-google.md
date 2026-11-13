# 05: Login Google dengan satu metode per email

**What to build:** Pengguna dapat mendaftar/login Google dengan aturan email terverifikasi, satu metode login per email, bonus sekali, dan tujuan onboarding/dashboard yang sama dengan akun email/password.

**Blocked by:** 03 — Registrasi email, verifikasi, dan bonus Kredit.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 10–12; Implementation Decisions 3, 13, 15. Tiket ini memakai state onboarding dari tiket 03; form Merchant bukan prasyarat penambahan metode login.

- [x] Tombol Google memulai alur autentikasi dan callback melalui origin publik yang dikonfigurasi; identitas Google dan klaim email diverifikasi, bukan dipercaya dari input browser.
- [x] Email Google yang terverifikasi dapat memperoleh bonus dan masuk onboarding. Email yang belum terverifikasi tidak otomatis mendapat hak atau bonus tersebut.
- [x] Email yang sudah terdaftar dengan password menolak login Google dengan error metode berbeda; akun Google juga menolak jalur password. Tidak ada penggabungan atau penautan otomatis.
- [x] Identitas provider dan email unik mencegah callback serentak membuat akun ganda. Callback/retry login tidak menggandakan bonus 1.000 atau posting ledger.
- [x] Akun baru memakai onboarding belum selesai; akun lama menuju tujuan sesuai verifikasi/onboarding. Sesi, expiry, logout, dan kepemilikan menggunakan aturan akun yang sudah ada.
- [x] Kegagalan, pembatalan, atau callback invalid menampilkan error yang jelas tanpa mengubah metode login akun yang ada.
- [x] Tes memakai adapter identitas terkontrol untuk klaim terverifikasi/tidak, konflik metode, callback berulang/serentak, dan session isolation; browser membuktikan perjalanan serta callback origin.
- [x] Konfigurasi Google deployment dan bukti uji live dicatat terpisah dari hasil adapter uji, tanpa rahasia nyata dalam source/log.

## Comments

### Implementasi — 2026-11-13

- Pengguna menyetujui dua seam sebelum TDD: HTTP Go + PostgreSQL nyata dengan identitas/waktu terkontrol; browser melalui Caddy dengan issuer fixture. Baseline review: `69cec915bb31444b546afa987f0edaba862f8b20`.
- `internal/identity/google.go` memakai authorization code + PKCE S256, state hash persisten sekali pakai (10 menit), cookie browser host-only/HttpOnly/SameSite Lax, nonce, dan ID token RS256/JWKS dengan issuer/audience/azp/expiry/iat. Origin callback selalu dari `APP_ORIGIN`, tidak dari Host/header proxy/input browser. Tidak ada skip verifikasi untuk fixture.
- Email Google belum terverifikasi ditolak tanpa membuat akun/sesi/bonus; pengguna memperbaiki verifikasi di Google lalu mencoba lagi. Email/password dan Google tidak digabung/ditautkan. Konflik subject/email juga tidak mengubah email/metode akun tersimpan.
- Akun, bonus 1.000, saldo, ledger bersumber unik, dan sesi commit atomik; uniqueness email/subject dan account lock menangani login serentak. Replay callback ditolak, retry login memakai flow baru. Sesi, freeze, logout, kepemilikan, dan penanda onboarding memakai aturan akun yang sudah ada.
- Pengujian terarah membuktikan delapan flow login serentak, delapan salinan callback sama (satu sesi), konflik subject lintas email, rollback posting, respons callback diputus sesudah commit, persistensi flow/sesi sesudah restart API, expiry flow/sesi pada clock terkontrol, isolasi akun/ledger, klaim invalid dan signature salah. Browser Google lulus sebelum/sesudah restart serta pemeriksaan outage; error callback dan origin publik terbukti melalui Caddy.
- TDD menemukan dua kekurangan yang diperbaiki: `iat` tidak diperiksa verifier bawaan; Caddy menimpa `no-referrer` upstream. Verifikasi waktu ditambah dan header Caddy dijadikan default agar kebijakan halaman sensitif bertahan.
- Konfigurasi dan bukti: [Google](../../../docs/google-login.md), [OpenAPI](../../../docs/openapi.yaml), `.env.example`, README. **Uji live Google belum dijalankan**; tidak ada OAuth client/kredensial nyata yang dibuat/dipakai. Compose produksi tidak meneruskan override issuer fixture. Pengaturan consent screen/client/domain/TLS dan uji live tetap kewajiban operator, terpisah dari bukti adapter.
- Review paralel: Standards meminta pemisahan tes multi-perilaku; tes dipisah, nama PKCE diperjelas, dan atribut cookie disatukan. Review ulang Standards tanpa temuan tersisa. Spec tanpa temuan implementasi; gap validasi live deployment diakui. Lookup pesan frontend tetap lokal karena callback hanya membawa kode aman, bukan pesan provider mentah.
- Pemeriksaan dokumentasi resmi Google menemukan contoh `email_verified` berupa string literal selain boolean OIDC. Adapter menerima hanya `true`/`false` dan `"true"`/`"false"` dari ID token yang sudah diverifikasi, tanpa truthy coercion; tes red→green membuktikan kompatibilitas dan penolakan nilai lain.
- Suite penuh awal menemukan race navigasi pada tes Google: sesudah klik logout, tes langsung membuka dashboard sementara `window.location.assign('/masuk')` belum selesai. Pengulangan terarah mereproduksi 4/8 kegagalan `ERR_ABORTED`; trace membuktikan request logout sukses diikuti dua navigasi bersaing. Tes sekarang menunggu URL login sebelum membuka dashboard lagi, tanpa sleep/retry yang menutupi masalah atau perubahan logika sesi.
- Verifikasi perbaikan race: 8/8 perjalanan browser sebelum restart dan 8/8 sesudah restart lulus, ditambah pemeriksaan outage. Kebijakan privasi diperbarui untuk subject Google, pertukaran identitas, tidak adanya persistensi token Google, serta cookie flow sementara. Review akhir kedua sumbu atas kompatibilitas klaim, privasi, dan sinkronisasi navigasi tanpa temuan.
- Verifikasi akhir `make test` lulus: Go vet, TypeScript, seluruh tes Go dengan race detector dan PostgreSQL nyata, serta 35 eksekusi browser (17 sebelum restart, 17 sesudah restart kelima service, 1 outage). File Google sendiri memiliki 25 tes/subtes HTTP yang lulus. Validasi OpenAPI, Caddyfile, Compose, sintaks skrip Node, dan `git diff --check` juga lulus. Tidak ada uji live Google yang dijalankan atau diklaim.

### Uji live manual pengguna — 2026-11-14

- Pengguna melaporkan konfigurasi environment dan Google Cloud telah diisi, login dengan Google nyata berhasil, dan aplikasi mengarahkan ke onboarding.
- Registrasi email/password dengan email yang sama ditolak dengan pesan akun dibuat menggunakan metode login Google, sesuai ekspektasi satu metode per email.
- Hasil berasal dari pengujian manual pengguna, bukan eksekusi live agen atau fixture. Tidak ada rahasia atau identitas akun nyata yang dicatat. Bonus, logout/login ulang, dan dashboard pasca-onboarding tidak termasuk skenario live yang dilaporkan.
- Detail bukti live diperbarui pada `docs/google-login.md` dan README; catatan implementasi sebelumnya tetap merupakan riwayat hasil pada saat itu.
- Atas permintaan pengguna, stack Compose lokal `atlas-notipay` dihentikan dengan `down` tanpa `--volumes`: kelima container dan kedua network dibersihkan, volume PostgreSQL/Caddy serta `.env.local` dipertahankan. Tidak ada volume stack pengujian Atlas sementara yang tersisa untuk dibersihkan; data proyek Docker lain tidak diubah.
