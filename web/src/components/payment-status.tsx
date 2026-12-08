import { CircleCheck, Clock3, CircleHelp, Timer } from "lucide-react"
import { Badge } from "@/components/ui/badge"
import { statusLabel } from "@/components/payment"
import type { Payment } from "@/lib/payment"

const statusIcons = { pending: Clock3, verifying: Timer, success: CircleCheck, expired: CircleHelp }

export function PaymentStatus({ status }: { status: Payment["status"] }) {
  const Icon = statusIcons[status]
  return <Badge variant={status === "success" ? "success" : status === "verifying" ? "warning" : "secondary"}><Icon aria-hidden="true" />{statusLabel[status]}</Badge>
}
