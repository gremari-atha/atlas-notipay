# 03 — Login ShopeePay melalui HTTP langsung

Status: needs-info
Progress: implemented-offline-with-owner-browser-bridge; blocked-on-authorized-live-device-validation

Spec: §4.3. Dependensi: 02.

Implementasikan HTTP-only bootstrap/cookie, auth/OTP, discovery dan pemilihan
merchant/outlet, pertukaran SSO dan mint token. Challenge sementara terenkripsi,
owner-bound, TTL/attempt limit, replay/OTP spam dibatasi; tanpa password tersimpan,
browser automation atau fingerprint telemetry bersama dari upstream.

Seam: adapter auth dengan HTTP fixture, HTTP akun (termasuk sebelum onboarding)
dan Admin. Selesai: error jelas, OTP/CAPTCHA ditangani jujur, secret tak bocor,
retry/two users/wrong scope diuji. Keterbatasan risk-token tanpa telemetry akun
sendiri dicatat dan diuji live hanya setelah izin pemilik.

## Comments

2026-12-05: flow HTTP/OTP/SSO/scope diuji fixture, tanpa browser/provider asli.
Token degraded terdokumentasi berhenti sebagai `device_context_required`. UI
tidak menghasilkan telemetry perangkat sah; ini blocker fitur wajib, bukan
alasan menyatakan copy token sebagai penyelesaian. Recovery OTP kini terminal
ketika hasil ambigu/pasca-consumption gagal, termasuk crash sebelum persist.
Butuh penetapan mekanisme perangkat akun berwenang sebelum klaim login selesai;
akses live tetap menunggu izin baru dan pemilik standby setelah tes offline.

Diagnosis percobaan lokal pemilik: dua attempt `awaiting_challenge` kanal 3
menyimpan token degraded dengan panjang segmen `24,76,16,2,1` dipisah `|`.
Guard hanya mengenali pemisah `.` sehingga UI keliru menunggu OTP. Fixture
memperlihatkan request `send_otp` sebelum fix; sesudah fix kedua pemisah dihentikan
sebagai `device_context_required` sebelum request OTP. Internal race terbaru
260 tes lulus; vet/diff check lulus. Tidak ada request baru provider, resend,
atau perubahan database live oleh agen. Perbaikan klasifikasi tidak menyelesaikan
mekanisme device context akun sah; tiket tetap blocked.

2026-12-05, tindak lanjut berizin: delapan GET publik ke rantai redirect portal
resmi dan aset CDN yang dirujuknya. Inspeksi statis menemukan wrapper/SDK keamanan
bergantung browser/native; tidak menetapkan generator report perangkat backend
HTTP-only. Tidak menjalankan JavaScript atau mengirim telemetry/login/OTP.
URL, hash dan batas kesimpulan ada pada
[catatan sumber primer](../../../research-docs/shopee-device-context-public-assets.md).
Tetap blocked: tidak menyebut fixture sebagai bukti login produksi. Integrasi
resmi perlu konfirmasi provider; tahap perangkat di browser pemilik merupakan
perubahan desain yang perlu disepakati dan dibuktikan, bukan fallback diam-diam.

Pemilik menyetujui tahap perangkat browser tanpa automation. ADR 0003 mencatat
perubahan terbatas tersebut. Ekstensi `browser/shopee-device-bridge` membaca body
report hanya dari satu tab/endpoint/initiator resmi, lalu handoff ke dokumen Atlas
yang dipatok, bukan impor token/cookie. Pairing 5 menit, report 2 menit, consume
sebelum transfer; tidak ada password/OTP atau report mentah dipersistenkan server.
UI bersama Pengguna/Admin memerlukan handoff sebelum start Shopee; backend
mempertahankan UA/waktu capture dan batas request auth start diperbaiki (384 KiB,
report 256 KiB; langkah lain tetap 16 KiB). Pengujian dan batas bukti pada
[runbook](../../../docs/shopee-device-bridge.md). Fitur tetap **belum terverifikasi
live/produksi**: keberhasilan fixture bukan bukti report lintas browser/backend
diterima provider. Rahasia diisi pemilik sendiri; standby sebelum uji akun.

2026-12-07: pemilik melaporkan OTP asli diterima, tetapi input OTP menghasilkan
`recovery_required`. SQL lokal menunjukkan dua attempt failed, masing-masing
satu step. Penyebab spesifik dibuang kode lama, bukan bukti OTP salah/berhasil
diverifikasi. Ditambahkan diagnosis tahap/sebab/HTTP/kode provider allowlisted,
disimpan terenkripsi bersama sesi pra-verifikasi dan ditampilkan di UI tanpa
secret. Tes red→green mengunci tujuh jalur kegagalan; guard OTP tetap terminal.
Internal race 281 lulus, tes HTTP discovery/consumed-OTP lulus. Menunggu satu
percobaan baru yang dilakukan pemilik setelah rebuild untuk diagnosis live;
agen tidak menghubungi provider atau mengulang OTP.

2026-12-07, percobaan pemilik berikutnya: `account_sso/unsafe_redirect/302`.
Verifikasi dan identitas sesi akun lolos validasi lokal sebelum tahap ini;
discovery/token merchant belum tercapai. Tujuan redirect tidak disimpan dan belum
diketahui. GET callback publik tanpa sesi menghasilkan 500, bukan reproduksi
rantai live. Ditambahkan diagnosis redirect label tetap reason/host/route/hop
(tanpa raw URL/query/fragment atau host/path tak dikenal), bukan pelonggaran
allowlist. Fixture red→green mereproduksi klasifikasi, bukan Location live.
Internal race 292 lulus, HTTP/PostgreSQL terenkripsi/GET/crash/no-replay lulus.
Belum mengklaim perbaikan akar masalah; menunggu bukti tujuan tersanitasi dari
percobaan yang dipilih pemilik. Tidak ada replay/request autentikasi asli agen.
