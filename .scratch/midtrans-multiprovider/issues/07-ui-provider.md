# 07 — UI koneksi kedua provider

Status: ready-for-agent
Progress: implemented-offline; full-browser-restart-and-retention-passed

Dependensi: 02, 05, 06. Spec: §4–5.

ShopeePay lalu GoPay; alur Hubungkan akun/OTP/pilih scope/hubungkan ulang pada
onboarding/Merchant/koneksi/Merchant Atlas. Jangan menimpa pekerjaan UX pengguna.
GoPay nomor/OTP + pilihan merchant/outlet + refresh (tambahan tiket 11); pesan state/error tanpa secret/password
storage. Koneksi lama diberi bantuan mengaktifkan sesi otomatis.

Seam: browser/HTTP. Selesai: conditional fields, onboarding, save/reuse, reconnect,
isolation, mobile dan typecheck/build; tidak ada browser automation provider.
