import type { At } from "@/lib/documents/reply";
import type { Target } from "@/lib/documents/targetAt";
import type { Link, Placed } from "./type";

const centre = ([left, top, width, height]: At): [number, number] => [left + width / 2, top + height / 2];

/** The line from each placed box that is linked to something, to the centre of what it is linked to: a box among
 * boxes, each with its name (where it is placed now, for one being moved), or an area among areas, as drawn.png draws it. A link to
 * something not on the picture has no line. */
export function linkLines(placed: readonly Placed[], boxes: readonly (Target & { name: string })[], areas: readonly Target[]): Link[] {
  const lines: Link[] = [];
  for (const box of placed) {
    if (box.as === undefined || box.to === undefined) continue;
    const { to } = box;
    const boxThere = boxes.find((b) => b.to === to);
    const there = typeof to === "string" ? (placed.find((p) => p.letter === to) ?? boxThere) : areas.find((a) => a.to === to);
    if (there === undefined) continue;
    lines.push({
      index: box.index,
      letter: box.letter,
      kind: box.kind,
      as: box.as,
      to: typeof to === "string" ? (boxThere?.name ?? `Box ${to}`) : `Area ${String(to)}`,
      from: centre(box.at),
      end: centre(there.at),
    });
  }
  return lines;
}
