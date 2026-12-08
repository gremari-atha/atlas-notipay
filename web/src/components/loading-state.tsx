import { Skeleton } from "@/components/ui/skeleton"

export function LoadingState({ label, dashboard = false }: { label: string; dashboard?: boolean }) {
  return <div role="status" className="flex min-w-0 flex-col gap-4">
    <p className="text-sm text-muted-foreground">{label}</p>
    <div aria-hidden="true" className={dashboard ? "grid gap-4 sm:grid-cols-3" : "flex flex-col gap-3"}>
      {Array.from({ length: 3 }, (_, index) => <Skeleton key={index} className={dashboard ? "h-36 rounded-xl" : "h-12"} />)}
    </div>
  </div>
}
