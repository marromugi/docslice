import type { PageSummary } from "@/lib/documents/readDocument";

/** What a page is called: the sheet's name, else the title written of it, else "Page n". */
export function pageTitle({ n, name, title }: Pick<PageSummary, "n" | "name" | "title">): string {
  return [name, title].find((text) => text.trim() !== "") ?? `Page ${String(n)}`;
}
