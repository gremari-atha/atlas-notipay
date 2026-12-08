import { useEffect, useState, type ReactNode } from "react"
import { ChevronDown } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from "@/components/ui/collapsible"

export function DetailSection({ title, children, defaultOpen = false, keepMounted = true, open, onOpenChange }: { title: string; children: ReactNode; defaultOpen?: boolean; keepMounted?: boolean; open?: boolean; onOpenChange?: (open: boolean) => void }) {
  const [ready, setReady] = useState(false)
  useEffect(() => setReady(true), [])
  return <Collapsible defaultOpen={open === undefined ? defaultOpen : undefined} open={open} onOpenChange={onOpenChange} className="min-w-0">
    <CollapsibleTrigger disabled={!ready} render={<Button type="button" variant="outline" className="w-full justify-between whitespace-normal text-left" />}>{title}<ChevronDown data-icon="inline-end" aria-hidden="true" /></CollapsibleTrigger>
    {/* Keep forms and unresolved replay intents alive when details are closed. */}
    <CollapsibleContent keepMounted={keepMounted}><div className="flex min-w-0 flex-col gap-4 px-2 pt-4 pb-2">{children}</div></CollapsibleContent>
  </Collapsible>
}
