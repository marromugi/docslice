import type { PlacedArea } from "@/lib/documents/areaOf";
import { boxOnArea } from "@/lib/documents/boxOnArea";
import type { Shown } from "@/lib/documents/draftItems";
import type { AreasReply } from "@/lib/documents/reply";
import { withBox } from "@/lib/documents/withBox";
import { withDrawnBox } from "@/lib/documents/withDrawnBox";
import { withoutNote } from "@/lib/documents/withoutNote";

/** The shown page's areas reply with on, one of its areas, given kind. The box on that area takes the kind, keeping its
 * note and link; with none, a box with no note is put over the area after the others. A box given back the area's own
 * kind that holds no note, no layout and no link asks for nothing, and comes out. An area build left out of the document
 * has omit for its own kind, so giving it the kind it was built as asks for it back. undefined when that leaves nothing. */
export function withAreaKind(current: AreasReply | undefined, shown: Shown, on: PlacedArea, kind: string): AreasReply | undefined {
  const own = on.area.omitted ? "omit" : on.area.kind;
  const at = current === undefined ? -1 : boxOnArea(current.boxes, shown.areas, on.box);
  const box = current?.boxes[at];
  if (current === undefined || box === undefined) {
    return kind === own ? current : withDrawnBox(current, shown.page, { kind, at: on.box.at, said: "" });
  }
  const changed = { ...box, kind };
  if (kind === own && changed.said === "" && changed.reshape === undefined && changed.to === undefined) return withoutNote(current, at) ?? undefined;
  return withBox(current, at, changed);
}
