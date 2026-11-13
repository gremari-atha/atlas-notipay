# 22: Penyesuaian Kredit dan penyelesaian top-up expired

**What to build:** Admin menyelesaikan pembelian Kredit yang dibayar tetapi sudah expired melalui koreksi tertaut, serta mencatat koreksi saldo yang diperlukan tanpa mengubah transaksi atau ledger historis.

**Blocked by:** 19 — Pembelian Kredit melalui Merchant Atlas.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 90–92, 125; Implementation Decisions 6, 8–9, 13–14.

- [ ] Admin menemukan pembelian expired, melihat snapshot/bukti yang tersedia, dan membuat Penyesuaian kredit dengan alasan serta referensi pembayaran yang diperiksa.
- [ ] Transaksi asal tetap expired; tidak ada tombol paksa sukses, refund saldo, atau pengeditan posting lama. Koreksi menjadi record ledger dan audit terpisah yang tertaut.
- [ ] Satu bukti pembayaran tidak dapat dipakai untuk dua penyelesaian atau sekaligus dikreditkan lewat settlement otomatis. Namespace/deduplikasi yang sama melindungi konsumsi bukti.
- [ ] Operasi koreksi idempoten dan diserialisasi terhadap koreksi lain; saldo, ledger, tautan penyelesaian, dan audit commit bersama.
- [ ] Koreksi pencatatan umum dapat menambah atau mengurangi saldo dengan alasan/ref sumber yang jelas, bukan menghapus posting salah. Saldo negatif tetap mengikuti aturan platform.
- [ ] Admin melihat hasil koreksi serta hubungan dengan sumbernya; Pengguna melihat posting Penyesuaian kredit dan riwayat pembelian tetap expired dengan keterangan penyelesaian.
- [ ] Kontak bantuan Atlas tetap terlihat pada pembelian yang tidak terkonfirmasi. Referensi pembayaran tidak dianggap bukti valid hanya karena diisi; tindakan mencatat pemeriksaan Admin.
- [ ] Tes HTTP/PostgreSQL mencakup koreksi ganda/bersamaan, bukti sudah dikonsumsi, rollback, posting bertanda, finalitas status, dan isolasi hak Admin. Browser membuktikan koreksi tertaut serta tampilan penerima.
