import type { At } from "@/lib/documents/reply";
import type { Grip, Handle } from "./type";

/** Every handle, in the order they go round a box from its top. */
export const handles: readonly Handle[] = ["n", "ne", "e", "se", "s", "sw", "w", "nw"];

const round = (v: number) => Math.round(v * 10000) / 10000;
const clamp = (v: number, low: number, high: number) => Math.min(high, Math.max(low, v));

/** The box at at after its grip is dragged by dx across and dy down, all as fractions of the picture. Moved, it keeps
 * its size and stays on the picture; resized, the sides the handle holds move and stop on the picture's edge and at
 * smallest from the other side, so it never turns inside out. Each side is rounded to four places, as toAt rounds,
 * so a side the handle doesn't hold stays where it was. */
export function reshape(at: At, grip: Grip, dx: number, dy: number, smallest: { width: number; height: number }): At {
  const [left, top, width, height] = at;
  if (grip === "move") return [round(clamp(left + dx, 0, 1 - width)), round(clamp(top + dy, 0, 1 - height)), width, height];
  const right = left + width;
  const bottom = top + height;
  const minWidth = Math.min(smallest.width, width);
  const minHeight = Math.min(smallest.height, height);
  const l = grip.includes("w") ? clamp(left + dx, 0, right - minWidth) : left;
  const r = grip.includes("e") ? clamp(right + dx, left + minWidth, 1) : right;
  const t = grip.includes("n") ? clamp(top + dy, 0, bottom - minHeight) : top;
  const b = grip.includes("s") ? clamp(bottom + dy, top + minHeight, 1) : bottom;
  const [left2, top2, right2, bottom2] = [round(l), round(t), round(r), round(b)];
  return [left2, top2, round(right2 - left2), round(bottom2 - top2)];
}
