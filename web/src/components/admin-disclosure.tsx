import type { ReactNode } from "react"
import { ContextPanel } from "@/components/context-panel"

export function AdminDisclosure({ title, children, defaultOpen = false }: { title: string; children: ReactNode; defaultOpen?: boolean }) {
  return <ContextPanel title={title} defaultOpen={defaultOpen} keepMounted={false}>{children}</ContextPanel>
}
