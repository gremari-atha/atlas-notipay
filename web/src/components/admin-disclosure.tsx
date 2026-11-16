import type { ReactNode } from "react"
import { DetailSection } from "@/components/detail-section"

export function AdminDisclosure({ title, children, defaultOpen = false }: { title: string; children: ReactNode; defaultOpen?: boolean }) {
  return <DetailSection title={title} defaultOpen={defaultOpen} keepMounted={false}>{children}</DetailSection>
}
