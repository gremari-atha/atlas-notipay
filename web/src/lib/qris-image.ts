export function decodeQRISImage(file: File, signal: AbortSignal): Promise<string[]> {
  return new Promise((resolve, reject) => {
    const worker = new Worker(new URL("./qris-image.worker.ts", import.meta.url), { type: "module" })
    function finish(error?: Error, candidates?: string[]) {
      clearTimeout(timeout)
      signal.removeEventListener("abort", abort)
      worker.terminate()
      if (error) reject(error)
      else resolve(candidates ?? [])
    }
    const abort = () => finish(new DOMException("Dibatalkan", "AbortError"))
    const timeout = setTimeout(() => finish(new Error("Dekode terlalu lama. Potong gambar ke satu QR yang jelas atau tempel payload teks.")), 15000)
    signal.addEventListener("abort", abort, { once: true })
    worker.onerror = () => finish(new Error("Pembaca gambar belum tersedia. Coba lagi atau tempel payload teks."))
    worker.onmessage = (event: MessageEvent<{ error?: string; candidates?: string[] }>) => {
      finish(event.data.error ? new Error(event.data.error) : undefined, event.data.candidates)
    }
    if (signal.aborted) abort()
    else worker.postMessage(file)
  })
}
