import { useState } from "react";
import { boxKinds } from "@/lib/documents/areaKind";
import type { PageBox } from "@/lib/documents/pageBoxes";
import type { Area } from "@/lib/documents/readPage";
import type { DrawnBox } from "@/lib/documents/reply";
import type { UseBoxInspector } from "./type";

const kindLabels: Record<string, string> = { omit: "omit: leave it out of the document", "?": "?: not chosen" };

/** A box as the list of what a box can be linked to names it. */
function boxName(letter: string, box: DrawnBox, area: Area | null): string {
  if (area === null) return `Box ${letter} ${box.kind}`;
  return box.kind === area.kind ? `Box ${letter}, the note on Area ${String(area.n)}` : `Box ${letter} ${box.kind}, on Area ${String(area.n)}`;
}

/** The selected box's kind, note and link as the bar over the page edits them. The note is kept here while it is
 * written and goes in the draft when it is left (onSaid); the bar is keyed by the box, so another box starts from
 * its own note. boxes are the page's boxes in the draft and areas its areas, any of which, but the box itself, it can
 * be linked to. */
export function useBoxInspector(
  box: PageBox,
  boxes: readonly PageBox[],
  areas: readonly Area[],
  onSaid: (said: string) => void,
  onLink: (to: string | number | null) => void,
  onAs: (as: "on" | "refer") => void,
): UseBoxInspector {
  const [said, setSaid] = useState(box.box.said);
  const { to } = box.box;
  const keep = () => {
    if (said.trim() !== box.box.said) onSaid(said);
  };
  return {
    kinds: boxKinds.map((value) => ({ value, label: kindLabels[value] ?? value })),
    said,
    write: setSaid,
    keep,
    onNoteKeyDown: (event) => {
      if (event.key !== "Enter" || event.shiftKey || event.nativeEvent.isComposing) return;
      event.preventDefault();
      keep();
    },
    link: to === undefined ? "" : typeof to === "string" ? `box ${to}` : `area ${String(to)}`,
    targets: [
      ...boxes
        .filter((b) => b.index !== box.index)
        .map(({ letter, box: other, area }) => ({
          value: `box ${letter}`,
          label: boxName(letter, other, area),
        })),
      ...areas.filter((area) => area.box !== null).map((area) => ({ value: `area ${String(area.n)}`, label: `Area ${String(area.n)} ${area.kind}` })),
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
