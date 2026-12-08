# 11 — Login GoPay Merchant melalui nomor dan OTP

Status: ready-for-agent
Progress: verified-offline; full-race-passed; browser-Google-flake-documented; live-unverified

Pemilik meminta mengganti alur utama impor access token dengan login HTTP GoPay
seperti source MerchantID. Tidak ada izin baru untuk akses provider asli.

- OTP request → token exchange → identitas akun → discovery lengkap → pilihan
  merchant/outlet eksplisit; token/OTP challenge terenkripsi, OTP tidak disimpan.
- Gunakan claim/lease/TTL/throttle/fencing dan guard sesi Pengguna/Admin yang ada.
- Jangan resend OTP setelah hasil ambigu atau discovery gagal sesudah exchange.
- UI onboarding/Merchant/koneksi/Merchant Atlas berbagi flow nomor/OTP baru.
- Scope feed berasal dari merchant search ID; jangan menyamakan POP QRIS dengan
  `store_id` tanpa bukti. Reconnect tetap identitas/scope sama.
- Impor sesi terdahulu tetap terbaca. Uji fixture unit, HTTP/PostgreSQL/restart/
  race, dan browser tanpa credential nyata, lalu perbarui docs/OpenAPI/runbook.
- Wire source GoBiz belum membuktikan kompatibilitas GoPay Merchant satu outlet.

## Comments

Login GoID/OTP + discovery lengkap + pilihan eksplisit tersedia pada komponen
bersama Pengguna/Admin. OTP challenge terenkripsi, OTP tidak disimpan, hasil
exchange ambigu/crash tidak diulang. Source pinned MerchantID tetap acuan,
tanpa runtime dependency atau akses provider asli. Tes GoPay HTTP/PostgreSQL
race lulus termasuk login → settlement (37 detik); browser terfokus 4 tes lulus
sebelum/sesudah restart dan 3 retensi. Internal race dan full-race akhir dicatat
di `docs/multiprovider-verification.md`. Tidak mengklaim kompatibilitas live.

Hasil akhir: full-race seluruh paket lulus (HTTP/PostgreSQL 1.988 detik), internal
akhir 258 tes lulus. Browser penuh 86 lulus sebelum restart; sesudah restart satu
tes Google gagal (GoPay lulus). Pengulangan Google + provider lulus 6 sebelum/6
sesudah restart dan 3 retensi, tanpa perubahan kode Google; penyebab flake belum
dipastikan. Semua batas bukti dan izin live tetap berlaku.

2026-12-08: pemilik belum menerima OTP dari Atlas; satu attempt lokal
`awaiting_challenge`, failure kosong, attempts=0. Nomor GoPay Merchant yang sama
berhasil menerima SMS lewat portal GoFood Merchant menurut pemilik. Sembilan
GET publik/aset menemukan payload phone login sama, build portal lebih baru.
Tag header diperbarui ke `platform-v3.131.0-93e290ae`; Origin/Referer dan bahasa
auth mengikuti konteks YURIPAY. Tanpa cookie/fingerprint/UA atau CAPTCHA bypass,
tanpa request auth/OTP asli agen. Fixture header red→green; internal race 293
lulus, HTTP GoPay race lulus 35,346 detik. Belum membuktikan penyebab SMS/login
Atlas; lihat `research-docs/gofood-otp-public-assets.md`. ShopeePay ditunda atas
arahan pemilik; tidak ada perubahan alur ShopeePay pada diagnosis GoPay ini.
