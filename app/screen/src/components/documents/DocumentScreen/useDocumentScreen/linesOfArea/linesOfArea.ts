import type { Page } from "@/lib/documents/readPage";
import type { AreaLines } from "../type";

/** What page.md holds of the area numbered area on page. A page built before build kept each area's lines says so
 * whether an area is selected or not. */
export function linesOfArea(page: Page | undefined, area: number | null): AreaLines {
  if (page?.state !== "built") return { state: "none" };
  if (!page.linesKept) return { state: "notKept" };
  const found = area === null ? undefined : page.areas.find((a) => a.n === area);
  if (found === undefined) return { state: "none" };
  return found.pageMdLines === null ? { state: "notWritten", area: found.n } : { state: "lines", area: found.n, lines: found.pageMdLines };
}
