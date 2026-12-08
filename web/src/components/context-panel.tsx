import { useEffect, useState, type ReactNode } from "react"
import { ArrowUpRight, type LucideIcon } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle, DialogTrigger } from "@/components/ui/dialog"

// For one bounded detail/help/task. Long forms and investigation live on pages.
// keepMounted retains in-flight recovery intents even while the dialog is closed.
export function ContextPanel({ title, children, description = "", defaultOpen = false, keepMounted = true, open, onOpenChange, icon: Icon }: {
  title: string; children: ReactNode; description?: string; defaultOpen?: boolean; keepMounted?: boolean; open?: boolean; onOpenChange?: (open: boolean) => void; icon?: LucideIcon
}) {
  const [ready, setReady] = useState(false)
  useEffect(() => setReady(true), [])
  return <Dialog defaultOpen={open === undefined ? defaultOpen : undefined} open={open} onOpenChange={value => onOpenChange?.(value)}>
    <DialogTrigger disabled={!ready} render={<Button type="button" variant="outline" className="max-w-full self-start justify-between whitespace-normal text-left" />}>{Icon && <Icon data-icon="inline-start" aria-hidden="true" />}{title}<ArrowUpRight data-icon="inline-end" aria-hidden="true" /></DialogTrigger>
    <DialogContent keepMounted={keepMounted}>
      <DialogHeader><DialogTitle className="font-heading text-xl font-semibold">{title}</DialogTitle><DialogDescription className={description ? "text-sm text-muted-foreground" : "sr-only"}>{description || title}</DialogDescription></DialogHeader>
      <div className="context-sections flex min-w-0 flex-col gap-4">{children}</div>
    </DialogContent>
  </Dialog>
}
