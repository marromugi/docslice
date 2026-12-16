const least = 1;
const most = 8;

/** `scale` held between the page fitting the pane's width and eight times that. */
export function clampZoom(scale: number): number {
  return Math.min(Math.max(scale, least), most);
}
