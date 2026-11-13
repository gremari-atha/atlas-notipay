# 06: Pemulihan password dan pengelolaan akun

**What to build:** Pengguna melihat email/metode login dan memulihkan password akun email/password melalui tautan email sekali pakai. Reset membatalkan sesi lama tanpa menambahkan metode password ke akun Google.

**Blocked by:** 03 — Registrasi email, verifikasi, dan bonus Kredit.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 13–14, 17; Implementation Decisions 3 dan 13. Model metode login berasal dari tiket 03; integrasi Google live tidak diperlukan untuk menguji penolakan reset bagi identitas Google.

- [ ] Halaman Akun menampilkan email dan metode login aktual melalui API. Pengelolaan password hanya tersedia untuk identitas email/password.
- [ ] Alur lupa/reset password menggunakan Resend dan token sekali pakai dengan expiry 1 jam. Token mentah tidak disimpan sebagai rahasia yang dapat dibaca ulang.
- [ ] Reset berhasil memperbarui hash password dan mencabut seluruh sesi lama secara atomik. Password baru dapat dipakai login kembali; sesi lama tidak hidup kembali.
- [ ] Dua request reset menggunakan token sama hanya dapat menerapkan satu perubahan. Token expired/invalid/terpakai mendapat hasil yang konsisten dan tampilan yang jelas.
- [ ] Permintaan pada identitas Google tidak membuat password atau metode login kedua, sekalipun emailnya sama.
- [ ] Read API Akun dan operasi password membatasi pemilik serta autentikasi yang sesuai; token reset bukan kredensial untuk membaca dashboard.
- [ ] Pengujian HTTP/PostgreSQL mencakup expiry terkontrol, satu kali pakai, request bersamaan, pencabutan sesi, serta identitas non-password. Browser mencakup meminta link, mengganti password, error, dan login ulang.
