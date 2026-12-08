# GoPay OTP: portal publik, 2026-12-08

## Bukti dan batasnya

Pemilik melaporkan akun terdaftar lewat GoPay Merchant (bukan GoFood), tetapi
nomor sama berhasil login portal GoFood Merchant dan menerima OTP SMS. Ini
melemahkan dugaan akun tidak kompatibel dengan portal, bukan bukti semua
endpoint discovery/feed GoBiz sesuai. Metadata SQL lokal sebelumnya menemukan
satu attempt Atlas `awaiting_challenge`, failure kosong, attempts=0. Raw response
tidak disimpan; challenge valid bukan konfirmasi pengiriman SMS.

Inspeksi hanya sembilan GET publik di bawah, tanpa cookie/kredensial, tanpa
follow redirect, bounded time/size; seluruhnya HTTP 200. JavaScript dibaca sebagai
teks, tidak dijalankan. Tidak ada POST/login/OTP/telemetry/CAPTCHA, API akun/feed,
replay sesi, atau perubahan stack/database live.

## Temuan

- S1: `REACT_APP_DOCKER_IMAGE_TAG=platform-v3.131.0-93e290ae`,
  `REACT_APP_GOID_CLIENT_ID=go-biz-web-new`, API host `https://api.gobiz.co.id`,
  remote auth `/micro-app/auth`. S2/S7 memetakan URL chunk yang diambil.
- S9 phone login `rZ`: POST `/goid/login/request` dengan `client_id`,
  `phone_number`, `country_code`; setelah respons OK mengambil `data.otp_token`
  dan `data.next_state.timer_in_seconds`, lalu menampilkan OTP. Tidak ditemukan
  request SMS terpisah pada jalur phone yang dibaca. Ini inspeksi statis satu
  build, bukan pembuktian seluruh perilaku runtime.
- S9 helper `oD`: versi environment, bahasa tersimpan (fallback `id`), browser ID
  stabil, model/OS browser asli, locale, timezone, merchant user type dan app ID
  dashboard. Atlas tidak mereplikasi fingerprint browser asli.
- Atlas/MerchantID pinned memakai versi lama `platform-v3.109.0-d4b20f12`.
  YURIPAY pinned punya fallback `v3.129.0` dan mengambil tag dari HTML portal.
- YURIPAY menyediakan Origin `https://portal.gofoodmerchant.co.id`, Referer root,
  dan Accept-Language `id`; Atlas sebelumnya tidak menyertakannya. Penambahan
  konteks tersebut mengikuti source YURIPAY, **bukan** capture terautentikasi
  yang membuktikan seluruh header persis sama dengan portal.

Atlas kini memin tag build teramati dan menambahkan tiga header konteks auth.
Tidak mengambil tag setiap login, menyalin model/UA Windows referensi, cookie,
shared fingerprint, atau telemetry; tidak menambahkan channel SMS tak terbukti.
Empat perbedaan diselaraskan sebagai kandidat kompatibilitas, bukan eksperimen
live satu-variabel. Belum bisa menentukan mana (jika ada) memengaruhi delivery,
dan **belum mengklaim akar masalah SMS ditemukan/diperbaiki**.

## Ledger GET

Prefix `https://portal.gofoodmerchant.co.id`. Hash mengidentifikasi observasi ini.

| Sumber | Path | SHA-256 body |
| --- | --- | --- |
| S1 | `/login` | `d218f3709348dbb1305a44bf44b9f5baa1760d60fb98b6bcc51ac57aad7bfa59` |
| S2 | `/static/js/index.84999ee7.js` | `18be0080ed2c6d66423a038068ce1adaea7274174abbc17101fe39f3d15aaac0` |
| S3 | `/static/js/8151.504c7fd0.js` | `44eb36a93bdbd2992427f5130bfe316c1c28c919274375702b79012def515918` |
| S4 | `/static/js/async/9985.5218b21f.js` | `7b4ac6e846cadffde0bfc0035b47e89e8674fc01c907218bf38846826e406945` |
| S5 | `/static/js/async/6849.80cac32a.js` | `86f1c4782f1fe6876484295faaa2230191d00e31f1ded9f64b9dada878e0b606` |
| S6 | `/static/js/async/5432.a47302d5.js` | `ea5fda096fe2e62a2786a7225abaa187744c9ad7bfd158dc6f2b87c577cef115` |
| S7 | `/micro-app/auth/remoteEntry.js` | `7d995c167723bcc8e03bd71bf6c63213334f1a99223b8257f047eb847210afb1` |
| S8 | `/micro-app/auth/static/js/async/8735.bbfe4108.js` | `c5ef3b8326daf43bf755eba2b51ff9cf630467d557647fcef47aef6b3e0754a9` |
| S9 | `/micro-app/auth/static/js/async/5696.2ae68ef7.js` | `b48e4ccbf8beb9211b3186747d4c7f4afec45afd8be8034379ad0393fea02a65` |

Artefak `/tmp/opencode/gofood-public-*`, bukan capture sesi akun. S3/S5/S6/S8
tidak menambah bukti wire OTP. Tidak mengambil source map, asset CAPTCHA atau
CDN polyfill. Sumber sekunder pinned: [perbandingan](provider-reference-comparison.md).
