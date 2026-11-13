# 07: Login Admin dan pemulihan TOTP

**What to build:** Satu Admin dapat membuka dashboard dengan token environment dan TOTP, memakai sesi satu jam, serta memulihkan perangkat melalui CLI Go yang mencabut seluruh sesi lama.

**Blocked by:** 01 — Landing page dan aplikasi satu domain.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 111–114, 125–126; Implementation Decisions 9, 13–15. Fondasi sesi Admin berdiri sendiri; tidak perlu menunggu akun Pengguna atau pembayaran.

- [x] CLI Go menyediakan inisialisasi TOTP dan reset melalui akses server. Konfigurasi tersimpan terenkripsi di PostgreSQL dengan kunci dari environment.
- [x] Login membutuhkan token Admin environment dan kode TOTP valid. TOTP belum diinisialisasi tidak membuka jalur login tanpa faktor tersebut.
- [x] Login menghasilkan sesi opaque maksimal 1 jam dan cookie khusus Admin. Token environment tidak dikirim ulang oleh browser pada setiap operasi dashboard.
- [x] Reset mengganti konfigurasi dan generasi autentikasi serta mencabut seluruh sesi Admin lama secara atomik. Proses/API lain tidak tetap menerima sesi yang telah dicabut.
- [x] Penggantian token Admin dilakukan melalui environment dan pemuatan ulang proses, bukan lewat penambahan metode login atau akun Admin baru.
- [x] Dashboard Admin awal menampilkan keadaan autentikasi dan audit inisialisasi/reset yang dapat dibaca. Audit tidak menyimpan token atau secret TOTP.
- [x] Fondasi audit reusable mencatat actor, tindakan, waktu, sasaran, alasan yang berlaku, dan hasil untuk perluasan tindakan Admin berikutnya.
- [x] Sesi yang expired/invalid ditolak backend; bentuk credential Pengguna tidak diterima sebagai sesi Admin. Pemeriksaan origin operasi sesi diterapkan.
- [x] Tes HTTP/PostgreSQL dan CLI menggunakan waktu terkontrol untuk valid/invalid TOTP, expiry, reset, restart, serta pencabutan lintas proses. Browser membuktikan login, error, akses terlindungi, dan logout.

## Comments

### Implementasi — 2026-11-14

- Pengguna menyetujui tiga seam sebelum TDD: HTTP + PostgreSQL nyata dengan clock terkontrol; CLI Go + PostgreSQL; browser melalui Caddy. Baseline review: `3e106250076967898d956ca9b97bd29cf2255ae4`. Review dilakukan pada diff implementasi staged terhadap baseline tersebut.
- Modul `internal/admin` terpisah dari identitas Pengguna; `/admin/masuk` menerima token environment + TOTP, `/admin` membaca keadaan sesi/audit dari Go melalui SSR tanpa cache. Cookie `atlas_admin_session` opaque 256 bit, host-only/HttpOnly/SameSite Lax/Secure pada HTTPS, satu jam absolut. SHA-256 sesi dan fingerprint token environment saja disimpan; token tidak dikirim ulang pada dashboard/logout atau disimpan di localStorage. Logout mencabut sesi di server.
- Migrasi `007_admin.sql` menyimpan singleton konfigurasi TOTP terenkripsi AES-256-GCM, generasi dan counter; kunci berasal dari `SECRETS_ENCRYPTION_KEY`. Token kosong, key kosong, atau TOTP belum diinisialisasi tidak menyediakan bypass login. TOTP menggunakan pquerna/otp SHA1, enam digit, periode 30 detik, toleransi satu langkah; counter terpakai ditolak. Vektor RFC 6238 menjadi ekspektasi independen melalui HTTP.
- CLI `admin-totp-init` menolak konfigurasi yang sudah ada; `admin-totp-reset` menolak konfigurasi yang belum diinisialisasi. Reset memperbarui secret/generasi, menghapus seluruh sesi, mereset counter/throttle, dan menulis audit dalam satu transaksi. Lock singleton yang sama menyelaraskan login/reset; autentikasi membaca generasi PostgreSQL, tanpa cache proses. URI enrollment hanya stdout operator setelah commit; jika output hilang, lakukan reset baru. Tidak ada endpoint HTTP untuk recovery/reveal.
- `operations.AppendAudit` menerima transaksi perubahan dan mencatat actor, tindakan, waktu, sasaran, alasan, hasil. Dashboard menampilkan 100 kejadian terbaru. Alasan CLI berupa deskripsi tetap, bukan input bebas; audit tidak menyimpan token/secret. Konfigurasi dan aturan pemulihan/rotasi token dijelaskan pada README, `.env.example`, OpenAPI, dan privasi. Reload seluruh proses API setelah mengubah token; Compose memerlukan recreate untuk memuat environment baru.
- Tes terarah mencakup kedua faktor, expiry tepat satu jam dan satu detik sebelumnya, logout/replay cookie, RFC/skew/replay TOTP, origin/cookie Secure/isolasi credential dua arah, key kosong/salah, reset/rollback audit atomik, login bersamaan reset, persistensi/restart, rotasi environment, dan pencabutan lintas dua executable API. SQL hanya mengatur fixture/jadwal; assertion hasil tetap HTTP atau executable CLI.
- Browser Admin terarah lulus sebelum/sesudah restart kelima service: akses terlindungi, error, login dua faktor, keadaan sesi/audit, reload, logout dan penolakan cookie lama. Pemeriksaan axe dashboard lulus. URI enrollment ditangkap harness tanpa dicetak dan trace Admin dimatikan; semuanya credential disposable, **bukan bukti enrollment/login Admin produksi**.
- Review paralel Standards meminta assertion kegagalan CLI melalui executable; diterapkan. Review Spec menemukan token salah dapat menghabiskan throttle global dan mengunci satu-satunya Admin; reproduksi red→green menambah enam token salah sebelum budget TOTP. Kini hanya token environment valid dapat menghabiskan budget lima kegagalan TOTP lalu cooldown satu menit persisten. Pembatasan token salah per-source/edge dan pemantauan tetap tanggung jawab deployment. Review ulang kedua sumbu tanpa temuan tersisa.
- `make check`, sintaks skrip Node, validasi Compose, dan `git diff --check` lulus. Validasi OpenAPI preset `minimal` lulus tanpa error; peringatan metadata mengikuti pola kontrak sebelumnya, bukan klaim lulus semua aturan style.
- Verifikasi akhir `make test` lulus: Go vet, TypeScript, seluruh tes Go dengan race detector/PostgreSQL nyata, serta 45 eksekusi browser (22 sebelum restart, 22 sesudah restart kelima service, 1 saat database mati). Kesepuluh tes Admin juga lulus bersama secara terarah dengan race detector. Stack/container/volume project tes dibersihkan; tidak ada perubahan konfigurasi atau data deployment lokal. Enrollment/login Admin produksi tetap tugas operator, bukan klaim hasil fixture.
