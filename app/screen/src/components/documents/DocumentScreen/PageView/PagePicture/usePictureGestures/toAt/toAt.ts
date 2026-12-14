import type { At } from "@/lib/documents/reply";
import type { Point, Rect } from "./type";

const fraction = (v: number) => Math.round(Math.min(1, Math.max(0, v)) * 10000) / 10000;

/** The box between two points on the screen, as fractions of the picture at rect: what `at` holds, rounded to four
 * places as areas.html rounds it. A point off the picture counts as on its edge. */
export function toAt(from: Point, to: Point, rect: Rect): At {
  const x = (p: Point) => (rect.width <= 0 ? 0 : (p.x - rect.left) / rect.width);
  const y = (p: Point) => (rect.height <= 0 ? 0 : (p.y - rect.top) / rect.height);
  const [x0, x1] = [fraction(x(from)), fraction(x(to))];
  const [y0, y1] = [fraction(y(from)), fraction(y(to))];
  return [Math.min(x0, x1), Math.min(y0, y1), fraction(Math.abs(x1 - x0)), fraction(Math.abs(y1 - y0))];
}

/** Whether a box at at is big enough on the picture at rect to be one a person meant to draw: 8 pixels or more each
 * way, as areas.html takes it. */
export function bigEnough(at: At, rect: Rect): boolean {
  return at[2] * rect.width >= 8 && at[3] * rect.height >= 8;
}
