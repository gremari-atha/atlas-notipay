import { useEffect, useId, useRef, useState } from "react"
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { Textarea } from "@/components/ui/textarea"
import { Button } from "@/components/ui/button"
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select"
import { decodeQRISImage } from "@/lib/qris-image"
import { ContextPanel } from "@/components/context-panel"

export function QRISInput({ initialValue = "", disabled = false, fieldError, onBlockedChange }: {
  initialValue?: string; disabled?: boolean; fieldError?: string; onBlockedChange: (blocked: boolean) => void
}) {
  const id = useId()
  const [payload, setPayload] = useState(initialValue)
  const [loading, setLoading] = useState(false)
  const [imageError, setImageError] = useState("")
  const [candidates, setCandidates] = useState<string[]>([])
  const [choice, setChoice] = useState("")
  const fileInput = useRef<HTMLInputElement>(null)
  const current = useRef<AbortController | null>(null)
  useEffect(() => () => current.current?.abort(), [])

  async function selectImage(file?: File) {
    current.current?.abort()
    // Allow retrying the same file, including after a failed decode or selection.
    if (fileInput.current) fileInput.current.value = ""
    setCandidates([]); setChoice("")
    if (!file) { setLoading(false); setImageError(""); onBlockedChange(false); return }
    const controller = new AbortController()
    current.current = controller
    setImageError(""); setLoading(true); onBlockedChange(true)
    try {
      const candidates = await decodeQRISImage(file, controller.signal)
      if (controller.signal.aborted) return
      if (!candidates.length) throw new Error("Tidak ada QR yang terbaca. Pilih gambar lebih tajam dengan tepi putih atau tempel payload teks.")
      if (candidates.length === 1) { setPayload(candidates[0]); onBlockedChange(false) }
      else setCandidates(candidates)
    } catch (error) {
      if (!controller.signal.aborted) setImageError(error instanceof Error ? error.message : "Gambar belum terbaca. Coba gambar lain atau tempel payload teks.")
    } finally {
      if (!controller.signal.aborted) setLoading(false)
    }
  }

  function useText() {
    current.current?.abort()
    setLoading(false); setImageError(""); setCandidates([]); setChoice(""); onBlockedChange(false)
    if (fileInput.current) fileInput.current.value = ""
  }

  return <FieldGroup>
    <Field data-disabled={disabled} data-invalid={!!imageError}>
      <FieldLabel htmlFor={`${id}-image`}>Gambar QRIS</FieldLabel>
      <Input ref={fileInput} id={`${id}-image`} type="file" accept="image/png,image/jpeg" disabled={disabled} aria-invalid={!!imageError} aria-describedby={`${id}-image-help${imageError ? ` ${id}-image-error` : ""}`} onChange={event => void selectImage(event.target.files?.[0])} />
      <FieldDescription id={`${id}-image-help`}>PNG/JPEG, maksimal 5 MiB. Gambar diproses lokal, tidak diunggah.</FieldDescription>
      {loading && <p role="status">Membaca gambar QRIS…</p>}
      {imageError && <FieldError id={`${id}-image-error`}>{imageError}</FieldError>}
    </Field>
    {candidates.length > 1 && <>
      <p role="status">Beberapa QR terbaca. Pilih dan konfirmasi satu kandidat; tidak ada payload yang dipilih otomatis.</p>
      <Field data-disabled={disabled}>
        <FieldLabel htmlFor={`${id}-candidate`}>Kandidat QR</FieldLabel>
        <NativeSelect id={`${id}-candidate`} value={choice} disabled={disabled} onChange={event => setChoice(event.target.value)} className="max-w-full">
          <NativeSelectOption value="">Pilih kandidat…</NativeSelectOption>
          {candidates.map((candidate, index) => <NativeSelectOption key={candidate} value={candidate}>QR {index + 1}: {candidate.slice(0, 60)}</NativeSelectOption>)}
        </NativeSelect>
      </Field>
      <Field data-disabled={disabled}>
        <FieldLabel htmlFor={`${id}-preview`}>Pratinjau kandidat QR</FieldLabel>
        <Textarea id={`${id}-preview`} value={choice} readOnly disabled={disabled} rows={4} spellCheck={false} />
        <FieldDescription>Ini baru hasil dekode, bukan validasi QRIS. Periksa seluruh payload sebelum menggunakannya.</FieldDescription>
      </Field>
      <Button type="button" variant="outline" disabled={disabled || !choice} onClick={() => {
        setPayload(choice); setCandidates([]); setChoice(""); onBlockedChange(false)
      }}>Gunakan kandidat</Button>
    </>}
    <Button type="button" variant="outline" disabled={disabled} onClick={useText}>Gunakan teks</Button>
    <Field data-disabled={disabled} data-invalid={!!fieldError}>
      <FieldLabel htmlFor={`${id}-payload`}>QRIS statis (teks)</FieldLabel>
      <Textarea id={`${id}-payload`} name="qris_payload" required rows={4} maxLength={4096} spellCheck={false} disabled={disabled} value={payload} aria-invalid={!!fieldError} aria-describedby={`${id}-payload-help${fieldError ? ` ${id}-payload-error` : ""}`} onChange={event => {
        useText(); setPayload(event.target.value)
      }} />
      <FieldDescription id={`${id}-payload-help`}>Tempel teks asli lengkap termasuk CRC. QRIS divalidasi server saat menyimpan.</FieldDescription>
      {fieldError && <FieldError id={`${id}-payload-error`}>{fieldError}</FieldError>}
    </Field>
    <ContextPanel title="Bantuan QRIS"><p>Gunakan QRIS statis Indonesia dalam IDR. Gambar PNG/JPEG maksimal 5 MiB, 8.192 piksel per sisi dan 16 megapiksel. Gambar didekode lokal, tidak dikirim atau disimpan.</p><p>Pilih gambar baru atau gunakan teks untuk membatalkan pembacaan. Mengedit teks juga membatalkan dekode gambar. Bila beberapa QR ditemukan, pilih dan konfirmasi satu kandidat.</p><p>Periksa seluruh payload termasuk CRC. Validasi TLV/CRC dilakukan server saat menyimpan; hasil dekode bukan verifikasi kepemilikan QRIS.</p></ContextPanel>
  </FieldGroup>
}
