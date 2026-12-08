# 10 — Validasi akun dan pembayaran nyata

Status: needs-info
Progress: offline-regression-passed; awaiting-explicit-approval-and-owner-standby

Dependensi: 09 lulus. Spec: §6 live. **Jangan dijalankan sebelum pemilik siap dan
memberi persetujuan eksplisit baru.** Izin membuat tiket bukan izin akses live.

Setelah persetujuan, minta konfigurasi akses secara aman untuk ShopeePay dan
GoPay Merchant satu outlet. Buat pembayaran kecil pada masing-masing provider,
kirim URL pembayaran ke pemilik agar dibayar sendiri. Cocokkan dana/ID/bruto/
waktu, refresh/reauth, restart/dedup/Kredit dan webhook; catat bukti tersanitasi.
Jangan menyimpan credential/OTP/cookie di tiket/chat/log atau melakukan transfer.
