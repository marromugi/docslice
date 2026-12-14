/** What page n is called: the sheet's name, or "Page n" for a page with none. */
export function pageTitle(n: number, name: string | null): string {
  return name === null || name.trim() === "" ? `Page ${String(n)}` : name;
}
