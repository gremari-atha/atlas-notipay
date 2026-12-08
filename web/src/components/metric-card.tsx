import type { ReactNode } from "react"
import type { LucideIcon } from "lucide-react"
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card"

export function MetricCard({ title, description, value, icon: Icon, children, testID }: {
  title: string; description: string; value: ReactNode; icon: LucideIcon; children?: ReactNode; testID?: string
}) {
  return <Card>
    <CardHeader><CardTitle>{title}</CardTitle><CardDescription>{description}</CardDescription></CardHeader>
    <CardContent className="flex items-center justify-between gap-4"><strong className="stat-value" data-testid={testID}>{value}</strong><div className="stat-icon"><Icon className="size-5" aria-hidden="true" /></div></CardContent>
    {children && <CardFooter className="mt-auto">{children}</CardFooter>}
  </Card>
}
