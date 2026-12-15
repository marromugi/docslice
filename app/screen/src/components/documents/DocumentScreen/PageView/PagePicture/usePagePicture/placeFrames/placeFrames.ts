import type { Area } from "@/lib/documents/readPage";
import type { Frame } from "./type";

/** Places each area that has a box on a picture of width by height pixels. A box is in page units, and the picture
 * has picture.width / size[0] pixels to a unit, the same across and down. The largest frames come first, so a smaller
 * one drawn later sits over them and can be clicked. A picture with no pixels places none. */
export function placeFrames(areas: Area[], size: [number, number], picture: { width: number; height: number }): Frame[] {
  if (picture.width <= 0 || picture.height <= 0) return [];
  const scale = picture.width / size[0];
  const frames: Omit<Frame, "stack">[] = [];
  for (const area of areas) {
    if (area.box === null) continue;
    const [x, y, width, height] = area.box;
    frames.push({
      n: area.n,
      kind: area.kind,
      label: area.label,
      omitted: area.omitted,
      x: ((x * scale) / picture.width) * 100,
      y: ((y * scale) / picture.height) * 100,
      width: ((width * scale) / picture.width) * 100,
      height: ((height * scale) / picture.height) * 100,
    });
  }
  frames.sort((a, b) => b.width * b.height - a.width * a.height || a.n - b.n);
  return frames.map((frame, i) => ({ ...frame, stack: frames.slice(0, i).filter((before) => before.x === frame.x && before.y === frame.y).length }));
}
