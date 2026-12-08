import type { ComponentProps } from "react"
import { mergeProps } from "@base-ui/react/merge-props"
import { useRender } from "@base-ui/react/use-render"
import { cn } from "@/lib/utils"

// Shared desktop/mobile navigation composition. WorkspaceShell owns visibility;
// the mobile Sheet retains its focus management and navigation lifecycle.
function Sidebar({ className, ...props }: ComponentProps<"aside">) {
  return <aside data-slot="sidebar" className={cn("flex flex-col border-r bg-sidebar text-foreground", className)} {...props} />
}

function SidebarHeader({ className, ...props }: ComponentProps<"div">) {
  return <div data-slot="sidebar-header" className={cn("flex min-h-16 flex-col justify-center gap-2 border-b px-5 py-4", className)} {...props} />
}

function SidebarFooter({ className, ...props }: ComponentProps<"div">) {
  return <div data-slot="sidebar-footer" className={cn("flex flex-col gap-3 border-t p-4", className)} {...props} />
}

function SidebarContent({ className, ...props }: ComponentProps<"div">) {
  return <div data-slot="sidebar-content" className={cn("flex min-h-0 flex-1 flex-col overflow-auto px-2 py-3", className)} {...props} />
}

function SidebarGroup({ className, ...props }: ComponentProps<"div">) {
  return <div data-slot="sidebar-group" className={cn("relative flex w-full min-w-0 flex-col gap-1 py-2", className)} {...props} />
}

function SidebarGroupLabel({ className, ...props }: ComponentProps<"div">) {
  return <div data-slot="sidebar-group-label" className={cn("mb-1 px-3 text-[10px] font-bold tracking-wider text-muted-foreground uppercase", className)} {...props} />
}

function SidebarGroupContent({ className, ...props }: ComponentProps<"div">) {
  return <div data-slot="sidebar-group-content" className={cn("w-full text-sm", className)} {...props} />
}

function SidebarMenu({ className, ...props }: ComponentProps<"ul">) {
  return <ul data-slot="sidebar-menu" className={cn("flex w-full min-w-0 flex-col gap-0.5", className)} {...props} />
}

function SidebarMenuItem({ className, ...props }: ComponentProps<"li">) {
  return <li data-slot="sidebar-menu-item" className={cn("relative", className)} {...props} />
}

function SidebarMenuButton({ render, isActive = false, className, ...props }: useRender.ComponentProps<"a"> & { isActive?: boolean }) {
  return useRender({
    defaultTagName: "a",
    render,
    props: mergeProps<"a">({ className: cn("flex min-h-9 w-full items-center gap-2.5 rounded-md px-3 py-2 text-xs font-medium transition-colors hover:bg-sidebar-accent data-active:bg-sidebar-accent data-active:text-primary [&>svg]:size-4 [&>svg]:shrink-0", className) }, props),
    state: { slot: "sidebar-menu-button", active: isActive },
  })
}

export { Sidebar, SidebarContent, SidebarFooter, SidebarGroup, SidebarGroupContent, SidebarGroupLabel, SidebarHeader, SidebarMenu, SidebarMenuButton, SidebarMenuItem }
