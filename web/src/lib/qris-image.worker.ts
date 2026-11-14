import { prepareZXingModule, readBarcodes } from "zxing-wasm/reader"
import wasmURL from "zxing-wasm/reader/zxing_reader.wasm?url"

// Bundle locally: selecting a private image must never contact a CDN or provider.
prepareZXingModule({ overrides: { locateFile: () => wasmURL } })

class ImageInputError extends Error {}

self.onmessage = async (event: MessageEvent<File>) => {
  try {
    if (!event.data.size || event.data.size > 5 * 1024 * 1024) throw new ImageInputError("Pilih PNG/JPEG berukuran 1 byte hingga 5 MiB. Kompres gambar atau tempel payload teks.")
    const bytes = new Uint8Array(await event.data.arrayBuffer())
    const [width, height] = dimensions(bytes)
    if (!width || !height || width > 8192 || height > 8192 || width * height > 16000000) {
      throw new ImageInputError("Gambar melebihi batas 8.192 piksel per sisi atau 16 megapiksel. Perkecil/potong gambar atau tempel payload teks.")
    }
    const results = await readBarcodes(bytes, {
      formats: ["QRCode"], maxNumberOfSymbols: 255, textMode: "Plain",
    })
    self.postMessage({ candidates: [...new Set(results.filter(result => result.isValid).map(result => result.text))] })
  } catch (error) {
    self.postMessage({ error: error instanceof ImageInputError ? error.message : "Gambar tidak dapat dibaca. Pilih PNG/JPEG lain atau tempel payload teks." })
  }
}

// Inspect dimensions before allocating a decompressed raster in WASM. File size
// alone cannot bound compressed images. All scans are bounded by the 5 MiB file.
function dimensions(bytes: Uint8Array): [number, number] {
  const view = new DataView(bytes.buffer, bytes.byteOffset, bytes.byteLength)
  const damaged = () => new ImageInputError("Gambar rusak atau tidak dapat dibaca. Ekspor ulang sebagai PNG/JPEG atau tempel payload teks.")
  if (bytes.length >= 8 && [137, 80, 78, 71, 13, 10, 26, 10].every((byte, index) => bytes[index] === byte)) {
    if (bytes.length < 33 || view.getUint32(8) !== 13 || view.getUint32(12) !== 0x49484452) throw damaged()
    for (let offset = 8; offset + 12 <= bytes.length;) {
      const length = view.getUint32(offset)
      if (length > bytes.length - offset - 12) throw damaged()
      if (view.getUint32(offset + 4) === 0x6163544c) throw new ImageInputError("Pilih PNG/JPEG statis, bukan animasi. Ekspor satu gambar atau tempel payload teks.")
      offset += length + 12
    }
    return [view.getUint32(16), view.getUint32(20)]
  }
  if (bytes[0] === 0xff && bytes[1] === 0xd8) {
    for (let offset = 2; offset < bytes.length;) {
      if (bytes[offset++] !== 0xff) throw damaged()
      while (bytes[offset] === 0xff) offset++
      const marker = bytes[offset++]
      if (marker === 0xda || marker === 0xd9 || marker === undefined) break
      if (marker === 0x01 || marker >= 0xd0 && marker <= 0xd7) continue
      if (offset + 2 > bytes.length) throw damaged()
      const length = view.getUint16(offset)
      if (length < 2 || length > bytes.length - offset) throw damaged()
      if (marker >= 0xc0 && marker <= 0xcf && ![0xc4, 0xc8, 0xcc].includes(marker)) {
        if (length < 8) throw damaged()
        return [view.getUint16(offset + 5), view.getUint16(offset + 3)]
      }
      offset += length
    }
    throw damaged()
  }
  throw new ImageInputError("Pilih format PNG/JPEG. Ekspor ulang gambar HEIC, WebP, SVG, GIF, atau PDF sebelum mencoba lagi.")
}
