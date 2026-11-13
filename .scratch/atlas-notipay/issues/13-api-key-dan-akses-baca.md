# 13: API key dan akses baca Merchant/Kredit

**What to build:** Pengguna membuat beberapa API key bernama, melihat nilai utuh sekali, dan mencabut akses. Integrator sudah dapat membaca Merchant serta saldo Kredit akun pemilik dengan key tersebut.

**Blocked by:** 04 — Onboarding Merchant pertama dari payload QRIS.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 48–50, 61; Implementation Decisions 3, 9–10, 13.

- [ ] Dashboard membuat key bernama dan hanya menampilkan rahasia pada respons pembuatan. Daftar/detail menampilkan identifier/prefix yang disamarkan dan waktu dibuat/dicabut, bukan tombol membaca ulang.
- [ ] Backend menyimpan hash/verifier key, bukan secret mentah yang dapat diambil kembali. Pencabutan berlaku pada request berikutnya dan tidak menghapus riwayat identitas key.
- [ ] Bearer key mengautentikasi API integrasi versi pertama untuk daftar Merchant dengan kode/readiness serta saldo Kredit termasuk negatif.
- [ ] Semua key satu Pengguna memiliki cakupan yang sama untuk Merchant miliknya. Tidak ada permission granular dan key Pengguna tidak dapat mengakses API Admin.
- [ ] Verifikasi email, onboarding, kepemilikan, dan state pembekuan diperiksa melalui autentikasi bersama. Key tidak dapat menjadi bypass guard dashboard.
- [ ] Kesalahan credential, resource, dan validasi mengikuti error JSON konsisten. Tidak membocorkan rahasia koneksi/provider atau data akun lain.
- [ ] Kontrak operasi baca dan cara memakai bearer key didokumentasikan bersama OpenAPI sejauh tiket ini.
- [ ] Tes membuktikan dua key satu akun, key akun lain, pencabutan, tidak ada readback secret, serta perbedaan kredensial sesi dan API. Browser membuktikan pembuatan, salin sekali, reload, dan cabut.
