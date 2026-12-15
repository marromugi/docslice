import { areaKinds } from "@/lib/documents/areaKind";
import type { Area } from "@/lib/documents/readPage";
import type { KindChoice } from "./type";

const omit = "omit";

/** The kinds area can be given, as the list offers them: every kind of area, its own marked as built, and omit, to leave
 * all of it out of the document. The kind given now is offered still, whatever it is, so the list shows it. */
export function kindChoices(area: Area, given: string): KindChoice[] {
  const kinds = [...areaKinds, omit];
  return [...kinds, ...(kinds.includes(given) ? [] : [given])].map((value) => ({
    value,
    label: value === area.kind ? `${value} (as built)` : value === omit ? "omit: leave it out of the document" : value,
  }));
}
