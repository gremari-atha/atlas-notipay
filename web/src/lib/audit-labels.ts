export const auditLabels: Record<string, string> = {
  admin_totp_initialized: "Autentikator Admin disiapkan", admin_totp_reset: "Autentikator Admin direset",
  admin_login: "Admin masuk", admin_logout: "Admin keluar", admin_login_failed: "Login Admin gagal",
  account_block: "Transaksi diblokir", account_unblock: "Blokir transaksi dibuka",
  account_freeze: "Akses akun dibekukan", account_unfreeze: "Pembekuan akses dibuka",
  admin_credit_granted: "Kredit diberikan", admin_credit_adjusted: "Kredit disesuaikan",
  admin_credit_batch_created: "Pemberian massal dimulai", admin_credit_batch_resumed: "Pemberian massal dilanjutkan",
  admin_credit_batch_recipient_granted: "Penerima massal diberi Kredit",
  atlas_merchant_configured: "Merchant Atlas diubah", global_settings_updated: "Pengaturan global diubah",
}
export const auditLabel = (code: string) => auditLabels[code] ?? `Tindakan lain (${code})`
export const auditResult = (code: string) => ({ success: "Berhasil", failed: "Gagal", unchanged: "Tanpa perubahan", changed: "Berubah", no_change: "Tanpa perubahan", applied: "Diterapkan", denied: "Ditolak" })[code] ?? `Hasil: ${code}`
