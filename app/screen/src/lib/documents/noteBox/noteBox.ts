import type { Area } from "@/lib/documents/readPage";
import type { DrawnBox } from "@/lib/documents/reply";

/** A box over area with what a person said of it, placed as the area is: its box over the page's size, as fractions
 * of the picture. `docslice answer` turns it back into page units and lists the area as one the box is over. null
 * for an area with no place on the page or no width or height, which the CLI refuses as a box. The kind is the area's own,
 * omit for one build left out of the document: the note is no request to change it, and the CLI keeps a box on an area
 * as it is, in its own kind, as asking for no kind. */
export function noteBox(area: Area, size: [width: number, height: number], said: string): DrawnBox | null {
  if (area.box === null) return null;
  const [x, y, width, height] = area.box;
  if (width <= 0 || height <= 0) return null;
  const [pageWidth, pageHeight] = size;
  const part = (v: number, of: number) => Math.min(1, Math.max(0, v / of));
  return { kind: area.omitted ? "omit" : area.kind, at: [part(x, pageWidth), part(y, pageHeight), part(width, pageWidth), part(height, pageHeight)], said };
}
