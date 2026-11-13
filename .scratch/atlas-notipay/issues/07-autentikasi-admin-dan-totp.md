# 07: Login Admin dan pemulihan TOTP

**What to build:** Satu Admin dapat membuka dashboard dengan token environment dan TOTP, memakai sesi satu jam, serta memulihkan perangkat melalui CLI Go yang mencabut seluruh sesi lama.

**Blocked by:** 01 — Landing page dan aplikasi satu domain.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 111–114, 125–126; Implementation Decisions 9, 13–15. Fondasi sesi Admin berdiri sendiri; tidak perlu menunggu akun Pengguna atau pembayaran.

- [ ] CLI Go menyediakan inisialisasi TOTP dan reset melalui akses server. Konfigurasi tersimpan terenkripsi di PostgreSQL dengan kunci dari environment.
- [ ] Login membutuhkan token Admin environment dan kode TOTP valid. TOTP belum diinisialisasi tidak membuka jalur login tanpa faktor tersebut.
- [ ] Login menghasilkan sesi opaque maksimal 1 jam dan cookie khusus Admin. Token environment tidak dikirim ulang oleh browser pada setiap operasi dashboard.
- [ ] Reset mengganti konfigurasi dan generasi autentikasi serta mencabut seluruh sesi Admin lama secara atomik. Proses/API lain tidak tetap menerima sesi yang telah dicabut.
- [ ] Penggantian token Admin dilakukan melalui environment dan pemuatan ulang proses, bukan lewat penambahan metode login atau akun Admin baru.
- [ ] Dashboard Admin awal menampilkan keadaan autentikasi dan audit inisialisasi/reset yang dapat dibaca. Audit tidak menyimpan token atau secret TOTP.
- [ ] Fondasi audit reusable mencatat actor, tindakan, waktu, sasaran, alasan yang berlaku, dan hasil untuk perluasan tindakan Admin berikutnya.
- [ ] Sesi yang expired/invalid ditolak backend; bentuk credential Pengguna tidak diterima sebagai sesi Admin. Pemeriksaan origin operasi sesi diterapkan.
- [ ] Tes HTTP/PostgreSQL dan CLI menggunakan waktu terkontrol untuk valid/invalid TOTP, expiry, reset, restart, serta pencabutan lintas proses. Browser membuktikan login, error, akses terlindungi, dan logout.
