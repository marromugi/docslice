/** The smallest and largest a diagram is drawn, as a share of its own size. */
export const scaleLimits = { least: 0.1, most: 8 };

/** `scale` held within `scaleLimits`. */
export function clampScale(scale: number): number {
  return Math.min(Math.max(scale, scaleLimits.least), scaleLimits.most);
}

/** The scale that shows all of a diagram in `room`, never larger than its own size. */
export function fitScale(size: { width: number; height: number }, room: { width: number; height: number }): number {
  return clampScale(Math.min(1, room.width / size.width, room.height / size.height));
}
