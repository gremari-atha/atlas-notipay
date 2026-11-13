# Login Google — konfigurasi dan bukti

## Deployment

Rujukan: [Google OpenID Connect](https://developers.google.com/identity/openid-connect/openid-connect)
dan [parameter authorization](https://developers.google.com/identity/openid-connect/reference).

1. Di Google Cloud/Google Auth Platform, siapkan branding, audience/test users,
   domain, tautan privasi/syarat, dan consent screen sesuai status aplikasi.
2. Buat OAuth client **Web application**. Daftarkan redirect URI persis
   `https://domain-anda/api/v1/auth/google/callback`; untuk lokal gunakan
   `http://localhost:8080/api/v1/auth/google/callback` bila itu `APP_ORIGIN`.
   Skema, domain, port, dan path harus sama, tanpa slash tambahan.
3. Isi `APP_ORIGIN`, `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` di environment
   API/Compose. Jangan memberi secret kepada web, meng-commit `.env`, atau
   menaruh secret pada URL/log. Client ID bukan secret, tetapi tetap konfigurasi
   server. Scope hanya `openid email`; tidak meminta akses offline/refresh token.
4. Restart API dan cek readiness. Jika dikonfigurasi, startup membaca discovery
   Google melalui HTTPS; kegagalan discovery menolak startup dengan pesan tanpa
   data rahasia. API membutuhkan egress HTTPS untuk discovery, token, dan JWKS.
   Kedua kredensial kosong berarti tombol memberi `google_unconfigured`, bukan
   login simulasi. Konfigurasi separuh menolak startup.
5. Uji login menggunakan akun uji milik operator, callback di origin publik,
   bonus satu kali, logout/login lagi, konflik akun password, serta tujuan
   onboarding/dashboard. Catat hasil di bagian live di bawah tanpa email/token
   nyata. Hapus/redaksi query `code`/`state`, cookie, dan ID token dari capture.

`GOOGLE_ISSUER_URL` **tidak diteruskan oleh Compose produksi** dan tidak perlu
diisi di deployment. Binary menerima override itu hanya agar harness dapat
menggantikan batas eksternal dengan issuer terkendali. Mengubahnya berarti
mengubah otoritas identitas yang dipercaya; jangan mengarahkannya ke pihak lain
atau mengaktifkan override fixture di produksi. Tidak ada bypass signature,
issuer, audience, nonce, expiry, atau email verification untuk fixture.

## Perilaku dan keamanan

- POST start diperiksa terhadap `APP_ORIGIN` dan `Sec-Fetch-Site`; tidak menerima
  redirect dari browser. Callback top-level GET memang datang dari Google dan
  memakai state sekali pakai + cookie host-only `HttpOnly; SameSite=Lax`.
- Flow berlaku sepuluh menit. PostgreSQL menyimpan hash state dan browser;
  PKCE verifier hanya di cookie callback dan kode dipertukarkan di server.
  Nonce mengikat ID token pada flow. Cookie `Secure` pada origin HTTPS.
- RS256/JWKS, issuer, audience/`azp`, expiry, `iat` (toleransi clock masa depan
  satu menit), subject, email, `email_verified`, dan nonce diperiksa.
  Klaim verifikasi menerima boolean OIDC atau string literal `"true"`/`"false"`
  seperti contoh payload resmi Google; nilai truthy lain tidak diterima.
  Tidak menerima token/klaim identitas dari form, query, atau frontend.
- Google belum terverifikasi ditolak tanpa akun/bonus/sesi. Pengguna memperbaiki
  verifikasi di Google lalu memulai lagi; jalur Resend tidak digunakan untuk
  mendaftarkan akun Google yang tidak terverifikasi.
- Email unik (trim/lowercase; titik/plus dipertahankan), subject unik, satu
  metode login. Password↔Google tidak digabung. Subject sama dengan email baru,
  atau email sama dengan subject baru, menghasilkan konflik tanpa mengubah akun.
- Bonus, saldo, akun, dan sesi commit bersama. Login baru ke akun yang sama
  tidak memposting bonus lagi. Sesi opaque tujuh hari, logout per sesi, freeze
  tiap penggunaan; onboarding tersimpan menentukan tujuan seperti akun password.
- Callback replay/expired/invalid dan pembatalan menuju error tetap di `/masuk`.
  State dikonsumsi sebelum jaringan; sesudah timeout/respons hilang, mulai flow
  baru. Akun/bonus yang sudah commit dapat dipulihkan tanpa penggandaan.
  Satu flow aktif per browser; memulai ulang mengganti cookie flow sebelumnya.
- Callback memakai `no-store` dan `no-referrer` termasuk melalui Caddy.
  Respons redirect hanya memuat kode error aman, bukan error/token mentah Google.
  Jangan aktifkan access log atau analytics yang menyimpan query callback.
  Flow expired dibersihkan pada start berikutnya. Rate limit/anti-abuse operasional
  dan monitoring tetap harus disiapkan sebelum membuka layanan publik.

## Bukti adapter terkontrol (bukan live Google)

- `tests/google_test.go`: HTTP Go produksi, PostgreSQL 18 nyata, discovery/token/
  JWKS issuer uji dengan RSA, klaim terverifikasi/tidak, signature/issuer/audience/
  nonce/expiry/iat invalid, konflik metode/subject/email, login serentak, bonus
  tepat sekali, rollback, restart API, expiry flow/sesi dengan clock terkontrol,
  logout, freeze, dan isolasi akun/ledger.
- `web/tests/google.spec.ts`: Chromium melalui Caddy dan issuer bertanda tangan
  di `web/scripts/google-fixture.mjs`, terpisah dari lima service produksi.
  Membuktikan perjalanan dan redirect URI origin publik, bukan Google consent
  screen asli. Fixture dilabeli eksplisit **NOT live Google**.
- Hasil eksekusi dan review dicatat pada komentar tiket 05 setelah verifikasi.

## Bukti live Google

### Uji manual pengguna — 2026-11-14

Pengguna telah mengonfigurasi environment dan OAuth client Google Cloud, lalu
melaporkan dua skenario berhasil dengan Google nyata:

- Login Google berhasil dan diarahkan ke onboarding.
- Registrasi email/password dengan email yang sama ditolak dengan pesan bahwa
  akun memakai metode login Google, sesuai aturan satu metode per email.

Ini bukti manual yang dilaporkan pengguna, terpisah dari fixture otomatis;
agen tidak menjalankan login live atau mencatat email, client secret, token,
cookie, maupun URL callback lengkap. Bonus tepat sekali, logout/login ulang,
tujuan dashboard setelah onboarding, dan skenario negatif lain tidak termasuk
laporan manual ini; bukti otomatisnya tetap berada pada pengujian terkontrol.
Hasil ini bukan klaim bahwa konfigurasi produksi DNS/TLS atau persetujuan
publikasi Google telah divalidasi.
