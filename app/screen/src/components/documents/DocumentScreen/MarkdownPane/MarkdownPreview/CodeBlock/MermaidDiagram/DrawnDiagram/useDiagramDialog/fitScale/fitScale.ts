/** The scale that shows all of a diagram in `room`, never larger than its own size. */
export function fitScale(size: { width: number; height: number }, room: { width: number; height: number }): number {
  return Math.min(1, room.width / size.width, room.height / size.height);
}
