import { useEffect, useRef, useState } from "react"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"

type DeviceReport = { device_report: string; device_report_at: number; device_user_agent: string }
type Pairing = { nonce: string; expires: number }

// Only public pairing metadata enters the DOM. Raw report stays in memory, is
// consumed once, and is never placed in URLs, storage, logs, or a form input.
export function useShopeeDeviceContext(enabled: boolean) {
  const element = useRef<HTMLDivElement>(null)
  const material = useRef<DeviceReport | null>(null)
  const materialExpiry = useRef(0)
  const cleanup = useRef<(() => void) | null>(null)
  const [pairing, setPairing] = useState<Pairing | null>(null)
  const [ready, setReady] = useState(false)
  const [message, setMessage] = useState("")

  function clear() {
    cleanup.current?.(); cleanup.current = null
    material.current = null
    materialExpiry.current = 0
    setPairing(null); setReady(false); setMessage("")
  }
  useEffect(() => {
    if (!enabled) {
      cleanup.current?.(); cleanup.current = null; material.current = null
      setPairing(null); setReady(false); setMessage("")
    }
    return () => { cleanup.current?.(); cleanup.current = null; material.current = null }
  }, [enabled])

  function prepare() {
    clear()
    const node = element.current
    if (!enabled || !node || !window.isSecureContext) {
      setMessage("Gunakan HTTPS atau localhost untuk menyiapkan perangkat.")
      return
    }
    const next = { nonce: crypto.randomUUID(), expires: Date.now() + 300000 }
    setPairing(next)
    let accepted = false
    let timer: ReturnType<typeof setTimeout>
    const expire = () => {
      node.removeEventListener("atlas:shopee-device-report", receive)
      material.current = null; setPairing(null); setReady(false)
      setMessage("Konteks perangkat kedaluwarsa. Siapkan ulang sebelum menghubungkan akun.")
    }
    const receive = (event: Event) => {
      if (accepted || !enabled || Date.now() >= next.expires || !(event instanceof CustomEvent)) return
      const data = event.detail
      if (!data || data.nonce !== next.nonce || typeof data.device_report !== "string" ||
          data.device_report.length > 256 * 1024 || !/^[\x20-\x7e]+$/.test(data.device_report) ||
          ["", "{}", "[]", "null"].includes(data.device_report.trim()) ||
          !Number.isSafeInteger(data.device_report_at) || data.device_report_at > Date.now() || Date.now() - data.device_report_at >= 120000 ||
          typeof data.device_user_agent !== "string" || data.device_user_agent !== navigator.userAgent) return
      accepted = true
      material.current = { device_report: data.device_report, device_report_at: data.device_report_at, device_user_agent: data.device_user_agent }
      materialExpiry.current = Math.min(next.expires, data.device_report_at + 120000)
      event.preventDefault() // Acknowledges receipt to the explicitly paired helper.
      node.removeEventListener("atlas:shopee-device-report", receive)
      setPairing(null); setReady(true); setMessage("Laporan perangkat diterima. Belum membuktikan provider menerimanya. Hubungkan akun dalam dua menit.")
      clearTimeout(timer)
      timer = setTimeout(expire, Math.min(next.expires, data.device_report_at + 120000) - Date.now())
    }
    node.addEventListener("atlas:shopee-device-report", receive)
    timer = setTimeout(expire, next.expires - Date.now())
    cleanup.current = () => { node.removeEventListener("atlas:shopee-device-report", receive); clearTimeout(timer) }
    setMessage("Buka ekstensi Atlas — perangkat ShopeePay pada tab ini, lalu pasangkan dan buka portal resmi. Tidak perlu meminta OTP di portal.")
  }

  function take() {
    const report = material.current
    const expires = materialExpiry.current
    clear()
    if (!enabled || !report || Date.now() >= expires) return null
    return report
  }
  return { element, pairing: pairing ? JSON.stringify(pairing) : undefined, ready, message, prepare, clear, take }
}

export function ShopeeDeviceContext({ device, disabled }: { device: ReturnType<typeof useShopeeDeviceContext>; disabled: boolean }) {
  return <div ref={device.element} data-shopee-device-pairing={device.pairing} className="flex flex-col gap-3">
    <Alert><AlertTitle>Perangkat ShopeePay — uji terbatas</AlertTitle><AlertDescription>Gunakan ekstensi lokal dari browser/shopee-device-bridge pada Chrome/Chromium desktop milikmu. Laporan perangkat hanya digunakan untuk percobaan ini; password, OTP dan cookie portal tidak dibaca oleh penghubung. Metode ini belum terverifikasi live.</AlertDescription></Alert>
    <Button type="button" variant="outline" disabled={disabled} onClick={device.prepare}>Siapkan perangkat ShopeePay</Button>
    {device.message && <p role="status">{device.message}</p>}
    {(device.ready || device.pairing) && <Button type="button" variant="outline" disabled={disabled} onClick={device.clear}>Batalkan perangkat</Button>}
  </div>
}
