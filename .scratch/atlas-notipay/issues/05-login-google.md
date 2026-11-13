# 05: Login Google dengan satu metode per email

**What to build:** Pengguna dapat mendaftar/login Google dengan aturan email terverifikasi, satu metode login per email, bonus sekali, dan tujuan onboarding/dashboard yang sama dengan akun email/password.

**Blocked by:** 03 — Registrasi email, verifikasi, dan bonus Kredit.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 10–12; Implementation Decisions 3, 13, 15. Tiket ini memakai state onboarding dari tiket 03; form Merchant bukan prasyarat penambahan metode login.

- [ ] Tombol Google memulai alur autentikasi dan callback melalui origin publik yang dikonfigurasi; identitas Google dan klaim email diverifikasi, bukan dipercaya dari input browser.
- [ ] Email Google yang terverifikasi dapat memperoleh bonus dan masuk onboarding. Email yang belum terverifikasi tidak otomatis mendapat hak atau bonus tersebut.
- [ ] Email yang sudah terdaftar dengan password menolak login Google dengan error metode berbeda; akun Google juga menolak jalur password. Tidak ada penggabungan atau penautan otomatis.
- [ ] Identitas provider dan email unik mencegah callback serentak membuat akun ganda. Callback/retry login tidak menggandakan bonus 1.000 atau posting ledger.
- [ ] Akun baru memakai onboarding belum selesai; akun lama menuju tujuan sesuai verifikasi/onboarding. Sesi, expiry, logout, dan kepemilikan menggunakan aturan akun yang sudah ada.
- [ ] Kegagalan, pembatalan, atau callback invalid menampilkan error yang jelas tanpa mengubah metode login akun yang ada.
- [ ] Tes memakai adapter identitas terkontrol untuk klaim terverifikasi/tidak, konflik metode, callback berulang/serentak, dan session isolation; browser membuktikan perjalanan serta callback origin.
- [ ] Konfigurasi Google deployment dan bukti uji live dicatat terpisah dari hasil adapter uji, tanpa rahasia nyata dalam source/log.
