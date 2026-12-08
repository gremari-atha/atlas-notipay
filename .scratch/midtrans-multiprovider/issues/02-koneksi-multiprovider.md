# 02 — Koneksi dan kredensial multiprovider

Status: ready-for-agent
Progress: verified-offline; full-race-and-browser-passed

Spec: §4.1–4.2. Dependensi: tidak ada.

Migrasi additive untuk GoPay dan sesi terenkripsi berversi. Dispatcher dua adapter;
ownership/provider konsisten pada Merchant, onboarding dan Merchant Atlas. Format
token ShopeePay lama tetap terbaca; ID koneksi/konsumsi historis tidak direset.

Seam: module koneksi melalui HTTP/PostgreSQL dan adapter request. Selesai:
unknown provider gagal tertutup, secret tidak terbaca publik, pemilihan koneksi
sesuai provider, migrasi/restart/rotasi diuji tanpa HTTP asli.
