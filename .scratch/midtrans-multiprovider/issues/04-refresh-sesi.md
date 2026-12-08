# 04 — Refresh persisten dan pemulihan sesi

Status: ready-for-agent
Progress: verified-offline; live-session-behavior-unverified

Spec: §4.2–4.3. Dependensi: 02, 03.

ShopeePay login_status + mint ulang token saat credential ditolak; GoPay refresh
token. Single-flight persisten/lease, CAS/fencing, I/O di luar transaksi database,
bounded retry. Reauth pada sesi induk dicabut; jangan mengubah network failure
menjadi logout. Tidak ada polling transaksi idle atau refresh tanpa batas.

Seam: worker/koneksi dengan database dan provider fixture. Selesai: restart,
dua worker, token rotation, stale result, user reconnect race dan recovery gagal
setelah remote rotation teruji. Insiden pulih hanya setelah feed berhasil.
