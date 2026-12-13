import { useState } from "react";
import { boxKinds } from "@/lib/documents/areaKind";
import type { PageBox } from "@/lib/documents/pageBoxes";
import type { Area } from "@/lib/documents/readPage";
import type { At, DrawnBox } from "@/lib/documents/reply";
import { sameArea } from "@/lib/documents/sameArea";
import type { Relation, UseDrawnBoxForm } from "./type";

const kindLabels: Record<string, string> = { omit: "omit: leave it out of the document", "?": "?: not sure" };

/** The kind, note and relation of a box drawn at at, before it goes in the draft. boxes are the page's boxes in the
 * draft and areas its areas, either of which the box can be a note on or referred to from. A box chosen as the other
 * end is kept as the box itself and lettered when the box is added, so a box taken out meanwhile moves no relation
 * onto another; if the one chosen is gone, the box goes in with no relation, as areas.html drops it. */
export function useDrawnBoxForm(at: At, boxes: readonly PageBox[], areas: readonly Area[], onAdd: (box: DrawnBox) => void): UseDrawnBoxForm {
  const [kind, setKind] = useState("?");
  const [said, setSaid] = useState("");
  const [as, setAs] = useState<Relation>("");
  const [other, setOther] = useState<{ box: DrawnBox } | { area: number } | null>(null);
  const otherBox = other !== null && "box" in other ? (boxes.find((b) => sameArea(b.box, other.box) && b.box.said === other.box.said) ?? null) : null;
  const otherArea = other !== null && "area" in other ? other.area : null;
  const to = otherBox === null ? otherArea : otherBox.letter;
  return {
    kind,
    kinds: boxKinds.map((value) => ({ value, label: kindLabels[value] ?? value })),
    chooseKind: setKind,
    said,
    write: setSaid,
    as,
    chooseAs: (value) => {
      const relation = value === "on" || value === "refer" ? value : "";
      setAs(relation);
      if (relation === "") setOther(null);
    },
    other: otherBox === null ? (otherArea === null ? "" : `area ${String(otherArea)}`) : `box ${String(otherBox.index)}`,
    others: [
      ...boxes.map(({ index, letter, box, area }) => ({
        value: `box ${String(index)}`,
        label: area === null ? `Box ${letter} ${box.kind}` : `Box ${letter}, the note on Area ${String(area.n)}`,
      })),
      ...areas.filter((area) => area.box !== null).map((area) => ({ value: `area ${String(area.n)}`, label: `Area ${String(area.n)} ${area.kind}` })),
    ],
    chooseOther: (value) => {
      const [what, n] = value.split(" ");
      const box = what === "box" ? boxes.find((b) => String(b.index) === n)?.box : undefined;
      setOther(box !== undefined ? { box } : what === "area" ? { area: Number(n) } : null);
    },
    canAdd: as === "" || to !== null,
    add: () => {
      const relation = as === "" || to === null ? {} : { as, to };
      onAdd({ kind, at, said: said.trim(), ...relation });
    },
  };
}
