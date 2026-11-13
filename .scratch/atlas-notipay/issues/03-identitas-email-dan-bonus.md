# 03: Registrasi email, verifikasi, dan bonus Kredit

**What to build:** Pengguna dapat mendaftar dan masuk dengan email/password, memverifikasi email melalui Resend, serta memperoleh bonus 1.000 Kredit tepat sekali. Akun terverifikasi diarahkan ke onboarding yang belum selesai, bukan dashboard.

**Blocked by:** 01 — Landing page dan aplikasi satu domain.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 7–9, 12, 15–16, 79; Implementation Decisions 3, 8–9, 15. Tiket 04 mengisi form Merchant; tiket ini menyediakan state dan guard onboarding, bukan bypass sementara.

- [ ] Form registrasi/login/logout, verifikasi dan kirim ulang email berjalan melalui HTTP Go dengan identitas email unik serta normalisasi konsisten; plus-tag dan titik khusus provider email tidak dihapus.
- [ ] Password di-hash; token verifikasi dan sesi tidak disimpan sebagai kredensial mentah yang dapat dibaca ulang. Model identitas sudah membatasi satu metode login per email untuk perluasan Google.
- [ ] Resend mengirim tautan verifikasi berlaku 24 jam. Link invalid/expired menghasilkan tampilan dan jalur kirim ulang yang jelas; pengulangan verifikasi tidak membuat akun atau bonus kedua.
- [ ] Verifikasi memposting bonus 1.000 tepat sekali melalui ledger dan memperbarui saldo secara atomik. Jenis bonus dibedakan dari pembelian; sumber posting mempunyai identitas unik.
- [ ] Sesi opaque persisten di PostgreSQL berlaku maksimal 7 hari; logout mencabut sesi terkait. Cookie dan pemeriksaan request berbasis sesi sesuai origin deployment.
- [ ] Guard backend dan frontend menolak dashboard/pembuatan pembayaran bagi akun belum terverifikasi atau onboarding belum selesai. Tujuan onboarding dapat berupa layar pengantar terkunci sampai tiket 04 tersedia.
- [ ] Tidak ada akses data akun lain melalui ID atau sesi; state pembatasan akun tersedia untuk diterapkan pada setiap autentikasi ketika tiket 23 menambah tindakan Admin.
- [ ] Retry, verifikasi bersamaan, dan respons hilang setelah commit tetap menghasilkan satu bonus dengan saldo/ledger konsisten. Restart tidak menghilangkan akun, sesi, atau token yang masih berlaku.
- [ ] Pengujian HTTP dengan PostgreSQL nyata dan transport email terkontrol membuktikan registrasi, expired link, resend, bonus sekali, guard, login/logout, serta persistensi. Browser membuktikan perjalanan pengguna dan error form.
- [ ] Jalur Resend dapat dikonfigurasi nyata; keberhasilan fixture dibedakan dari pengiriman live yang memerlukan konfigurasi deployment.
