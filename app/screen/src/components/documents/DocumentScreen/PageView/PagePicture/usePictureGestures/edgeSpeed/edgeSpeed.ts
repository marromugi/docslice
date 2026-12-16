/** How near an edge of the pane, in pixels, a drag starts scrolling it. */
const margin = 40;
/** The most a drag at an edge scrolls the pane in one frame, in pixels: when the pointer is on the edge or past it. */
const fastest = 20;

/** How far to scroll the pane this frame, along one axis, for a pointer at `at` on a pane from `start` to `end`:
 * toward start (below zero) or end (above zero), faster the nearer the edge, and 0 away from both. */
export function edgeSpeed(at: number, start: number, end: number): number {
  const before = start + margin - at;
  const after = at - (end - margin);
  if (before > 0 && before >= after) return -Math.round(fastest * Math.min(1, before / margin));
  if (after > 0) return Math.round(fastest * Math.min(1, after / margin));
  return 0;
}
