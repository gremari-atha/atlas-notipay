# 06 — HTTP sesi provider dan onboarding

Status: ready-for-agent
Progress: verified-offline; full-race-and-browser-passed

Dependensi: 02–04. Spec: §4.3.

Endpoint sesi pengguna untuk start/challenge/scope/status/reconnect, juga jalur
Admin Merchant Atlas. Session auth/Origin ketat; bukan Bearer integrasi. Simpan
Merchant tanpa HTTP, auth eksplisit terpisah. Persist challenge/connection,
throttle, bounded expiry; reauth mempertahankan koneksi akun sama saja.

Seam: HTTP/PostgreSQL/transport fixture. Selesai: owner isolation, pre-onboarding,
admin isolation, unsafe origin, replay dan rate-limit teruji.

## Comments

2026-12-05: tes race sesi provider lulus, termasuk penolakan persist akhir setelah
logout Pengguna/Admin, OTP consumed + discovery 503, dan verifikasi in-flight
yang crash. Marker durable mencegah resend setelah lease habis. Regresi penuh
terbaru sudah lulus; lihat `docs/multiprovider-verification.md`.
