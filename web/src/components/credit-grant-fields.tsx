import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel, FieldSet, FieldLegend } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { Textarea } from "@/components/ui/textarea"
import type { AuthError } from "@/lib/session"

type Values = { amount: string; reason: string; title: string; body: string }

export function CreditGrantFields({ prefix, values, onChange, locked, error }: {
  prefix: string; values: Values; onChange: (name: keyof Values, value: string) => void; locked: boolean; error: AuthError | null
}) {
  function field(name: keyof Values, label: string, help: string, max: number) {
    const id = `${prefix}-${name}`
    const props = { id, value: values[name], disabled: locked, maxLength: max, "aria-invalid": !!error?.fields[name], "aria-describedby": `${id}-help`, onChange: (event: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>) => onChange(name, event.target.value) }
    return <Field data-disabled={locked} data-invalid={!!error?.fields[name]}>
      <FieldLabel htmlFor={id}>{label}</FieldLabel>
      {name === "body" ? <Textarea {...props} /> : <Input {...props} inputMode={name === "amount" ? "numeric" : undefined} />}
      <FieldDescription id={`${id}-help`}>{help}</FieldDescription>
      {error?.fields[name] && <FieldError>{error.fields[name]}</FieldError>}
    </Field>
  }
  return <FieldGroup>
    <FieldSet><FieldLegend>Jumlah dan catatan Admin</FieldLegend><FieldDescription>Kredit adalah saldo layanan, bukan dana yang dapat dicairkan.</FieldDescription><FieldGroup>
    {field("amount", "Jumlah Kredit", "Bilangan bulat positif tanpa pemisah.", 16)}
    {field("reason", "Alasan internal", "Wajib untuk audit; tidak dikirim kepada penerima. Jangan isi rahasia.", 1000)}
    </FieldGroup></FieldSet>
    <FieldSet><FieldLegend>Pesan untuk penerima (opsional)</FieldLegend>
      <p className="text-sm text-muted-foreground">Isi judul dan pesan untuk mengirim notifikasi. Kosongkan keduanya untuk pemberian tanpa pesan; alasan internal tetap hanya untuk Admin.</p>
      <FieldGroup>
        {field("title", "Judul pesan (opsional)", "Maksimal 200 byte teks biasa; wajib bersama isi pesan.", 200)}
        {field("body", "Isi pesan (opsional)", "Maksimal 4.000 byte teks biasa.", 4000)}
      </FieldGroup>
    </FieldSet>
  </FieldGroup>
}
