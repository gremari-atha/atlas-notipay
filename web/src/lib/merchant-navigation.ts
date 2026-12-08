// Merchant editors may only return to their own list, never an arbitrary URL.
export function merchantReturnTo(value: unknown) {
  if (typeof value !== "string") return "/merchant"
  try {
    const url = new URL(value, "https://internal.invalid")
    if (!value.startsWith("/") || url.origin !== "https://internal.invalid" || url.pathname !== "/merchant") return "/merchant"
    const query = new URLSearchParams()
    if (url.searchParams.get("q")) query.set("q", url.searchParams.get("q")!.slice(0, 100))
    if (["all", "active", "archived"].includes(url.searchParams.get("scope") ?? "")) query.set("scope", url.searchParams.get("scope")!)
    return `/merchant${query.size ? `?${query}` : ""}`
  } catch { return "/merchant" }
}
