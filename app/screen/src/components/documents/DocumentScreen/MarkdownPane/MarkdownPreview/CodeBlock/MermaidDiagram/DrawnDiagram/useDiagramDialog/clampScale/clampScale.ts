const least = 0.1;
const most = 8;

/** `scale` held between the smallest and largest a diagram is drawn, as a share of its own size. */
export function clampScale(scale: number): number {
  return Math.min(Math.max(scale, least), most);
}
