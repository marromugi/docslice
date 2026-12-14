import type { Area } from "@/lib/documents/readPage";
import type { At } from "@/lib/documents/reply";

/** v to one decimal as the CLI rounds it: the nearest, a tie to the even digit. v is 0 or more. */
function round1(v: number): number {
  // Only .25 and .75 are ties a number can hold, and toFixed takes a tie up, which is the even digit for .75 alone.
  return Number((v % 1 === 0.25 ? v - 0.05 : v).toFixed(1));
}

/** The numbers of the areas a box at at overlaps, on a page of size: what the CLI will keep as the box's `over` when
 * the areas are still these. Counted as the CLI counts it, in page units to one decimal, and edges that only touch
 * don't overlap. size comes to one decimal: for a sheet so large that it is drawn coarser than others, the CLI counts
 * with more, and the answers can differ for edges 0.1 apart. */
export function overlapped(at: At, areas: readonly Area[], size: [width: number, height: number]): number[] {
  const left = round1(at[0] * size[0]);
  const top = round1(at[1] * size[1]);
  const right = left + round1(at[2] * size[0]);
  const bottom = top + round1(at[3] * size[1]);
  return areas.flatMap(({ n, box }) => {
    if (box === null) return [];
    const [x, y, width, height] = box;
    return x < right && left < x + width && y < bottom && top < y + height ? [n] : [];
  });
}
