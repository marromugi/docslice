import { areaKinds } from "@/lib/documents/areaKind";
import type { Area } from "@/lib/documents/readPage";
import type { KindChoice } from "./type";

const omit = "omit";

/** The kinds area can be given, as the list offers them: every kind of area, its own marked as built, and omit, to leave
 * all of it out of the document. A kind another area at its very place has is left out: a box of that kind there is a
 * note on that other area (areaOf). The kind given now is offered still, whatever it is, so the list shows it. */
export function kindChoices(area: Area, areas: readonly Area[], given: string): KindChoice[] {
  const others = new Set(areas.filter((a) => a.n !== area.n && a.box !== null && a.box.every((side, i) => side === area.box?.[i])).map((a) => a.kind));
  const kinds = [...areaKinds, omit].filter((kind) => kind === area.kind || kind === given || !others.has(kind));
  return [...kinds, ...(kinds.includes(given) ? [] : [given])].map((value) => ({
    value,
    label: value === area.kind ? `${value} (as built)` : value === omit ? "omit: leave it out of the document" : value,
  }));
}
