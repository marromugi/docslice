import { useRef, useState } from "react";
import { useWrittenWords } from "@/hooks/documents/useWrittenWords";
import { maxBoxes } from "@/lib/documents/boxLetter";
import type { DrawnBox } from "@/lib/documents/reply";
import { type LinkTo, relinked } from "@/lib/documents/relinked";
import { noteBox } from "@/lib/documents/noteBox";
import { sameBox } from "@/lib/documents/sameBox";
import { sharesPlace } from "@/lib/documents/sharesPlace";
import type { PageViewBoxes, UsePageView } from "./type";

const hints = {
  draw: "Drag over the page to draw a box; click an area to select it, change its kind or write a note on it.",
  area: "Write a note on the selected area, or change its kind. × or Escape goes back to words about the whole page.",
  selected: "Drag the box to move it, a handle to resize it, its dot to link it. On the page, arrow keys move it, Delete takes it out, Escape lets go.",
  turnedAway: "That change wasn't made: another was still being saved. Do it again.",
  full: `This page holds ${String(maxBoxes)} boxes, the most the draft takes for a page.`,
};

/** The boxes drawn on the page, as the person draws, selects and changes them. boxes are the page's
 * boxes, in the draft or last sent, notes on areas among them. The selected box is kept by its place in the reply and the box it was: it is
 * selected only while that place still holds that box, so a box taken out, added or changed from elsewhere never
 * moves the selection onto another. Boxes are drawn and changed only on a built page with a picture, once the draft
 * is read, and not while a change is on its way: one made then is dropped, and the bar says so until a change asked
 * for after it is taken, a box is drawn or taken out, or a box is selected. What is being written of the whole page is
 * kept here, not in the bar, which shows it only while no box is selected. */
export function usePageView({ page, boxes, words: kept, selectedArea, areaKinds, drafts, onDraw, onChange, onTakeOut, onWords, onAreaKind, onTakeBackBoxes }: PageViewBoxes): UsePageView {
  const [chosen, setChosen] = useState<{ index: number; box: DrawnBox } | null>(null);
  // The number of the change last turned away, counted with asked; null when the bar has nothing to say of one.
  const [turnedAway, setTurnedAway] = useState<number | null>(null);
  const asked = useRef(0);
  // How many times the person has gone to the field for the whole page: selecting a box takes that field away.
  const entered = useRef(0);
  const words = useWrittenWords(kept, onWords);
  const at = chosen === null ? undefined : boxes[chosen.index];
  const selected = chosen === null || at === undefined || at.area !== null || !sameBox(at.box, chosen.box) ? null : at;
  const built = page.status === "loaded" && page.value.state === "built" ? page.value : undefined;
  const pictured = built?.picture === true;
  const change = (index: number, edit: (box: DrawnBox) => DrawnBox) => {
    asked.current += 1;
    const number = asked.current;
    if (!drafts.ready) {
      setTurnedAway(number);
      return Promise.resolve(false);
    }
    const box = boxes[index]?.box;
    if (box === undefined) throw new Error(`the page has no box ${String(index)} to change`);
    const changed = edit(box);
    return onChange(index, changed).then((taken) => {
      if (!taken) return taken;
      setTurnedAway((now) => (now !== null && now < number ? null : now));
      setChosen((now) => (now?.index === index && sameBox(now.box, box) ? { index, box: changed } : now));
      return taken;
    });
  };
  const changeSelected = (edit: (box: DrawnBox) => DrawnBox) => {
    if (selected !== null) void change(selected.index, edit);
  };
  /** to with the area it is the number of, as the page shows it. */
  const linkTo = (to: string | number): LinkTo => {
    const area = typeof to === "number" ? built?.areas.find((a) => a.n === to) : undefined;
    return area === undefined || area.box === null ? { to } : { to, toArea: { kind: area.kind, box: area.box } };
  };
  const full = boxes.length >= maxBoxes;
  const canDraw = pictured && drafts.ready && !full;
  const area = built?.areas.find((a) => a.n === selectedArea && noteBox(a, built.size, "") !== null);
  // As PageView puts a note on it: a flow that was read, or an area with a place on the page.
  const noted = built?.areas.some((a) => a.n === selectedArea && (a.flow || noteBox(a, built.size, "") !== null)) === true;
  return {
    built,
    canDraw,
    canEdit: pictured && drafts.ready,
    hint: !pictured || !drafts.loaded ? null : turnedAway !== null ? hints.turnedAway : selected !== null ? hints.selected : full ? hints.full : noted ? hints.area : hints.draw,
    selected,
    area:
      area === undefined
        ? null
        : {
            area,
            kind: areaKinds.get(area.n) ?? (area.omitted ? "omit" : area.kind),
            shared: sharesPlace(area, built?.areas ?? [], built?.size ?? [1, 1]),
            disabled: !drafts.ready || (full && !areaKinds.has(area.n)),
          },
    setAreaKind: (kind) => {
      if (area !== undefined) void onAreaKind(area.n, kind);
    },
    select: (index) => {
      const box = index === null ? undefined : boxes[index]?.box;
      setChosen(index === null || box === undefined ? null : { index, box });
      setTurnedAway(null);
    },
    draw: (place) => {
      if (!canDraw) return;
      const index = boxes.length;
      const box = { kind: "?", at: place, said: "" };
      const before = entered.current;
      void onDraw(box).then((taken) => {
        if (!taken) return;
        setTurnedAway(null);
        if (entered.current === before) setChosen({ index, box });
      });
    },
    reshape: (index, at) => change(index, (box) => ({ ...box, at })),
    link: (index, to) => {
      void change(index, (box) => relinked(box, { as: box.as ?? "on", ...linkTo(to) }));
    },
    unlink: (index) => {
      void change(index, (box) => relinked(box, null));
    },
    setKind: (kind) => {
      changeSelected((box) => ({ ...box, kind }));
    },
    setSaid: (said) => {
      changeSelected((box) => ({ ...box, said: said.trim() }));
    },
    setLayout: (words) => {
      const reshape = words.trim();
      changeSelected((box) => {
        const laid: DrawnBox = { ...box, reshape };
        if (reshape === "") delete laid.reshape;
        return laid;
      });
    },
    linkSelected: (to) => {
      changeSelected((box) => relinked(box, to === null ? null : { as: box.as ?? "on", ...linkTo(to) }));
    },
    setAs: (as) => {
      changeSelected((box) => (box.to === undefined ? box : { ...box, as }));
    },
    takeOut: () => {
      if (selected === null) return;
      onTakeOut(selected.index);
      setChosen(null);
      setTurnedAway(null);
    },
    words,
    enterWords: () => {
      entered.current += 1;
    },
    takeBackBoxes: () => {
      void onTakeBackBoxes().then((taken) => {
        if (!taken) return;
        setChosen(null);
        setTurnedAway(null);
      });
    },
  };
}
