const status = document.getElementById("status")
async function send(action) {
  for (const button of document.querySelectorAll("button")) button.disabled = true
  try {
    const result = await chrome.runtime.sendMessage({ action })
    const labels = {
      idle: "Belum dipasangkan. Klik Siapkan perangkat ShopeePay di Atlas dahulu.",
      armed: "Menunggu laporan dari portal. Tunggu halaman termuat lalu periksa lagi. Jangan meminta OTP di portal.",
      pending: "Laporan terlihat; menunggu request perangkat selesai.",
      ready: "Laporan tersedia. Ini bukan bukti Shopee menerima perangkat atau akan mengirim OTP.",
      delivered: "Laporan diteruskan. Kembali ke Atlas dan klik Hubungkan akun untuk meminta OTP.",
    }
    status.textContent = result.error ?? `${labels[result.phase] ?? "Status belum tersedia."}${result.origin ? ` Tujuan: ${result.origin}` : ""}`
    document.getElementById("pair").disabled = result.phase !== "idle"
    if (result.phase === "idle") {
      const [tab] = await chrome.tabs.query({ active: true, currentWindow: true })
      const destination = new URL(tab?.url ?? "about:blank")
      if (destination.protocol === "https:" || (destination.protocol === "http:" && ["localhost", "127.0.0.1", "[::1]"].includes(destination.hostname))) {
        status.textContent += ` Tujuan yang akan dipasangkan: ${destination.origin}. Pastikan ini Atlas milikmu sebelum melanjutkan.`
      } else document.getElementById("pair").disabled = true
    }
    document.getElementById("deliver").disabled = result.phase !== "ready"
  } catch {
    status.textContent = "Penghubung belum tersedia. Muat ulang ekstensi lalu pasangkan lagi."
  } finally {
    document.getElementById("refresh").disabled = false
    document.getElementById("cancel").disabled = false
  }
}
for (const action of ["pair", "deliver", "cancel"]) document.getElementById(action).addEventListener("click", () => send(action))
document.getElementById("refresh").addEventListener("click", () => send("status"))
void send("status")
