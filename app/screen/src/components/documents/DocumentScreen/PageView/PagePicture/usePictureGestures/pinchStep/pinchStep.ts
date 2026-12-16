import type { Point } from "../toAt";

/** What two fingers did between two moves: how far the point between them went, how much farther apart they are, as
 * a factor, and where the point between them is now. Fingers that were on one spot zoom nothing. */
export function pinchStep(before: readonly [Point, Point], after: readonly [Point, Point]): { move: Point; factor: number; at: Point } {
  const middle = ([a, b]: readonly [Point, Point]) => ({ x: (a.x + b.x) / 2, y: (a.y + b.y) / 2 });
  const apart = ([a, b]: readonly [Point, Point]) => Math.hypot(b.x - a.x, b.y - a.y);
  const was = middle(before);
  const at = middle(after);
  const from = apart(before);
  return { move: { x: at.x - was.x, y: at.y - was.y }, factor: from === 0 ? 1 : apart(after) / from, at };
}
