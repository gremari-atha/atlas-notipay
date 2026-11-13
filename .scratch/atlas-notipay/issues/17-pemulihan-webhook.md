# 17: Pemulihan pengiriman webhook

**What to build:** Pengguna memperbaiki URL, merotasi secret, serta mengirim ulang event lama dari dashboard tanpa mengubah event asli atau menggandakan hasil pembayaran.

**Blocked by:** 16 — Webhook bertanda tangan dengan retry otomatis.

Status: ready-for-agent

**Acuan:** Spesifikasi Atlas Notipay; User Stories 33, 99–100; Implementation Decisions 4 dan 11.

- [ ] Pengaturan Merchant menyediakan perubahan URL dan rotasi secret; respons baru dapat digunakan integrator, sedangkan readback konfigurasi rutin menyamarkan rahasia.
- [ ] Percobaan yang baru dimulai memakai URL/secret terbaru dengan body/event ID asli. Request yang telah terkirim tidak dianggap dapat ditarik kembali atau ditandatangani ulang di penerima.
- [ ] Jika URL dihapus saat run aktif, tidak ada request ke tujuan lama; run dapat memakai URL baru dalam sisa deadline tanpa tambahan waktu otomatis.
- [ ] Kirim ulang manual dari event tersimpan membuat run baru maksimal satu jam, termasuk event yang awalnya tidak mempunyai URL. Tidak ada backfill otomatis karena perubahan konfigurasi.
- [ ] Operasi manual idempoten dan mencegah run aktif identik berlebihan akibat klik ganda/request bersamaan. History membedakan run otomatis dan manual dengan event yang sama.
- [ ] Replay event lama menggunakan timestamp pengiriman baru sehingga signature dapat diverifikasi tanpa mengubah waktu kejadian/status snapshot.
- [ ] Replay, rotasi, atau pergantian URL tidak mengubah status transaksi, saldo, deduplikasi provider, atau biaya.
- [ ] UI menjelaskan hasil, konfigurasi belum lengkap, dan run aktif. Backend mengotorisasi pemilik, bukan hanya menyembunyikan tombol.
- [ ] Tes HTTP/PostgreSQL serta endpoint penerima membuktikan rotasi saat retry, penghapusan URL, event lama, idempotensi replay, dan tidak ada efek finansial tambahan; browser membuktikan alur perbaikan lengkap.
