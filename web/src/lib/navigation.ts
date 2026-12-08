type NavigationGroup = { label: string; items: [string, string][] }

export const userNavigation: NavigationGroup[] = [
  { label: "Aktivitas", items: [["/dashboard", "Ringkasan"], ["/transaksi", "Transaksi"], ["/merchant", "Merchant"], ["/kredit", "Kredit"]] },
  { label: "Integrasi", items: [["/koneksi", "Koneksi provider"], ["/api-key", "API key"], ["/webhook-gagal", "Kegagalan webhook"]] },
  { label: "Akun", items: [["/notifikasi", "Notifikasi"], ["/akun", "Akun"]] },
]

export const adminNavigation: NavigationGroup[] = [
  { label: "Platform", items: [["/admin", "Ringkasan"], ["/admin/transaksi", "Transaksi"], ["/admin/operasional", "Operasional"], ["/admin/audit", "Audit terpadu"], ["/admin/pengguna", "Pengguna dan pembatasan akun"]] },
  { label: "Kredit", items: [["/admin/merchant-atlas", "Konfigurasi Merchant Atlas"], ["/admin/kredit", "Pemberian Kredit"], ["/admin/kredit-massal", "Pemberian Kredit massal"], ["/admin/penyesuaian-kredit", "Penyesuaian Kredit"]] },
  { label: "Pengaturan", items: [["/admin/pengaturan", "Pengaturan global"]] },
]

export function isUserPath(path: string) { return userNavigation.some(group => group.items.some(([href]) => path === href || path.startsWith(`${href}/`))) }
export function isMarketingPath(path: string) { return ["/", "/syarat", "/privasi"].includes(path) }
export function isAdminPath(path: string) { return path === "/admin" || path.startsWith("/admin/") }
