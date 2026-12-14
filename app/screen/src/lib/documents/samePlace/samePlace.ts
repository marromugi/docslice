import type { At } from "@/lib/documents/reply";

/** Whether two places on the picture are the very same one, side by side. */
export function samePlace(a: At, b: At): boolean {
  return a.every((side, i) => side === b[i]);
}
