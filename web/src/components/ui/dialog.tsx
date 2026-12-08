import type { ComponentProps } from "react"
import { Dialog as DialogPrimitive } from "@base-ui/react/dialog"
import { X } from "lucide-react"
import { Button } from "@/components/ui/button"
import { cn } from "@/lib/utils"

export const Dialog = DialogPrimitive.Root
export const DialogTrigger = DialogPrimitive.Trigger
export const DialogClose = DialogPrimitive.Close
export const DialogTitle = DialogPrimitive.Title
export const DialogDescription = DialogPrimitive.Description

export function DialogContent({ children, className, showCloseButton = true, keepMounted, ...props }: DialogPrimitive.Popup.Props & { showCloseButton?: boolean; keepMounted?: boolean }) {
  return <DialogPrimitive.Portal keepMounted={keepMounted}>
    <DialogPrimitive.Backdrop className="fixed inset-0 z-50 bg-foreground/20 backdrop-blur-sm data-closed:hidden" />
    <DialogPrimitive.Popup data-slot="dialog-content" className={cn("fixed top-1/2 left-1/2 z-50 flex max-h-[85dvh] w-[calc(100%-2rem)] max-w-xl -translate-x-1/2 -translate-y-1/2 flex-col gap-5 overflow-y-auto rounded-xl border bg-popover p-6 text-popover-foreground shadow-xl outline-none data-closed:hidden", className)} {...props}>
      {children}
      {showCloseButton && <DialogClose render={<Button variant="ghost" size="icon" className="absolute top-3 right-3" />} aria-label="Tutup dialog"><X /></DialogClose>}
    </DialogPrimitive.Popup>
  </DialogPrimitive.Portal>
}

export function DialogHeader({ className, ...props }: ComponentProps<"div">) {
  return <div className={cn("flex flex-col gap-2 pr-8", className)} {...props} />
}
