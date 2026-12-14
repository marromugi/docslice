/** The diagram's own size, in the units of its viewBox, which mermaid sets on every diagram it draws. */
export function viewBoxSize(svg: SVGSVGElement): { width: number; height: number } {
  const box = svg.getAttribute("viewBox");
  const [, , width, height] = (box ?? "").trim().split(/[\s,]+/).map(Number);
  if (width === undefined || height === undefined || !(width > 0) || !(height > 0)) {
    throw new Error(`the diagram's viewBox gives no size: ${String(box)}`);
  }
  return { width, height };
}
