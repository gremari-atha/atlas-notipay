import { Menu } from "@base-ui/react/menu"
import { cn } from "@/lib/utils"

export const DropdownMenu = Menu.Root
export const DropdownMenuTrigger = Menu.Trigger
export const DropdownMenuGroup = Menu.Group
export function DropdownMenuContent({ className, ...props }: Menu.Popup.Props) {
  return <Menu.Portal><Menu.Positioner align="end" sideOffset={6} className="z-50"><Menu.Popup className={cn("max-h-(--available-height) min-w-48 overflow-y-auto rounded-lg border bg-popover p-1 text-sm text-popover-foreground shadow-lg outline-none", className)} {...props} /></Menu.Positioner></Menu.Portal>
}
export function DropdownMenuItem({ className, ...props }: Menu.Item.Props) {
  return <Menu.Item className={cn("cursor-pointer rounded-md px-3 py-2 outline-none data-highlighted:bg-muted data-disabled:pointer-events-none data-disabled:opacity-50", className)} {...props} />
}
