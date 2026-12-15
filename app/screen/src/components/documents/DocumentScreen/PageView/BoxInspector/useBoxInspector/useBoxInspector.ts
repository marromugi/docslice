import { type KeyboardEvent, useState } from "react";
import { boxKinds } from "@/lib/documents/areaKind";
import { namedBoxes } from "@/lib/documents/namedBoxes";
import type { PageBox } from "@/lib/documents/pageBoxes";
import type { Area } from "@/lib/documents/readPage";
import type { UseBoxInspector } from "./type";

const kindLabels: Record<string, string> = { omit: "omit: leave it out of the document", "?": "?: not chosen" };

/** A box as the list of what a box can be linked to names it. */
function targetLabel({ name, box, area }: PageBox & { name: string }): string {
  if (area === null) return `${name} ${box.kind}`;
  return box.kind === area.kind ? `${name}, the note on Area ${String(area.n)}` : name;
}

/** Enter, unless with Shift or while composing, keeps what is written instead of starting a line. */
function keepOnEnter(keep: () => void) {
  return (event: KeyboardEvent<HTMLTextAreaElement>) => {
    if (event.key !== "Enter" || event.shiftKey || event.nativeEvent.isComposing) return;
    event.preventDefault();
    keep();
  };
}

/** The selected box's kind, note, layout and link as the bar over the page edits them. The note and the layout are kept
 * here while they are written and go in the draft when their field is left (onSaid, onLayout); the bar is keyed by the
 * box, so another box starts from its own. boxes are the page's boxes and areas its areas, any of which, but the box itself, it can
 * be linked to. */
export function useBoxInspector(
  box: PageBox,
  boxes: readonly PageBox[],
  areas: readonly Area[],
  onSaid: (said: string) => void,
  onLayout: (words: string) => void,
  onLink: (to: string | number | null) => void,
  onAs: (as: "on" | "refer") => void,
): UseBoxInspector {
  const [said, setSaid] = useState(box.box.said);
  const [layout, setLayout] = useState(box.box.reshape ?? "");
  const { to } = box.box;
  const linked = typeof box.linkedTo === "number" ? `area ${String(box.linkedTo)}` : undefined;
  // Offered still, or the list would show the box as not linked and leave no way to take the link off. Not by its
  // number alone, which can be another area's now.
  const missing = typeof to === "number" && !areas.some((area) => area.n === box.linkedTo && area.box !== null);
  const link = to === undefined ? "" : typeof to === "string" ? `box ${to}` : (linked ?? "area gone");
  const keep = () => {
    if (said.trim() !== box.box.said) onSaid(said);
  };
  const keepLayout = () => {
    if (layout.trim() !== (box.box.reshape ?? "")) onLayout(layout);
  };
  return {
    kinds: boxKinds.map((value) => ({ value, label: kindLabels[value] ?? value })),
    said,
    write: setSaid,
    keep,
    onNoteKeyDown: keepOnEnter(keep),
    layout,
    writeLayout: setLayout,
    keepLayout,
    onLayoutKeyDown: keepOnEnter(keepLayout),
    link,
    targets: [
      ...namedBoxes(boxes)
        .filter((b) => b.index !== box.index)
        .map((b) => ({ value: `box ${b.letter}`, label: targetLabel(b) })),
      ...areas.filter((area) => area.box !== null).map((area) => ({ value: `area ${String(area.n)}`, label: `Area ${String(area.n)} ${area.kind}` })),
      ...(missing ? [{ value: link, label: `Area ${String(to)}, not on the page now` }] : []),
    ],
    chooseLink: (value) => {
      const [what, name] = value.split(" ");
      if (value === "") onLink(null);
      else if (what === "box" && name !== undefined) onLink(name);
      else if (what === "area" && name !== undefined) onLink(Number(name));
      else throw new Error(`no box or area is offered as ${value}`);
    },
    as: box.box.as ?? "on",
    chooseAs: (value) => {
      if (value !== "on" && value !== "refer") throw new Error(`a box is linked as on or refer, not ${value}`);
      onAs(value);
    },
  };
}
