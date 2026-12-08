import { ContextPanel } from "@/components/context-panel"

export function ProviderTokenHelp() {
  return <ContextPanel title="Bantuan token provider"><p>Utamakan Hubungkan akun untuk menyimpan sesi ShopeePay yang dapat diperbarui otomatis selama sesi induk masih valid. Token lama hanya opsi transisi dan tidak dapat diubah menjadi sesi induk lengkap dari token saja.</p><p>Gunakan kembali koneksi untuk akun yang sama; akun berbeda memerlukan koneksi baru. Token disimpan terenkripsi dan tidak dibaca ulang. Jangan kirim rahasia lewat chat atau log. Simpan konfigurasi bukan tes akses atau bukti kepemilikan QRIS.</p><p>Login baru dan kompatibilitas GoPay Merchant belum diverifikasi live; CAPTCHA atau kebutuhan konteks perangkat ditampilkan sebagai hambatan, bukan dilewati.</p></ContextPanel>
}
