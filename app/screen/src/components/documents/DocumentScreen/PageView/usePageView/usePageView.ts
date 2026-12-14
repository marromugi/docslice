import { useState } from "react";
import { maxBoxes } from "@/lib/documents/boxLetter";
import type { DrawnBox } from "@/lib/documents/reply";
import { relinked } from "./relinked";
import type { PageViewBoxes, UsePageView } from "./type";

const hints = {
  draw: "Drag over the page to draw a box; click an area to select it.",
  selected: "Drag the box to move it, a handle to resize it, the dot on its right to link it. Arrow keys move it, Delete takes it out, Escape lets go.",
  full: `This page holds ${String(maxBoxes)} boxes, the most the draft takes for a page.`,
};

/** The boxes drawn on the page, as the person draws, selects and changes them. boxes are the page's boxes in the
 * draft, notes on areas among them. The selected box is kept by its place in the reply and how many boxes there were
 * when it was selected: a box taken out or added meanwhile moves places, so the selection is dropped then rather than
 * moved onto another box. Boxes are drawn and changed only on a page with a picture, once the draft is read, and
 * not while a change is on its way. */
export function usePageView({ boxes, drafts, pictured, onDraw, onChange, onTakeOut }: PageViewBoxes): UsePageView {
  const [chosen, setChosen] = useState<{ index: number; count: number } | null>(null);
  const selected = chosen === null || chosen.count !== boxes.length ? null : (boxes.find((b) => b.index === chosen.index && b.area === null) ?? null);
  const change = (index: number, edit: (box: DrawnBox) => DrawnBox) => {
    const box = boxes[index]?.box;
    return box === undefined ? Promise.resolve(false) : onChange(index, edit(box));
  };
  const changeSelected = (edit: (box: DrawnBox) => DrawnBox) => {
    if (selected !== null) void change(selected.index, edit);
  };
  const full = boxes.length >= maxBoxes;
  const canDraw = pictured && drafts.ready && !full;
  return {
    canDraw,
    canEdit: pictured && drafts.ready,
    hint: !pictured || !drafts.loaded ? null : selected !== null ? hints.selected : full ? hints.full : hints.draw,
    selected,
    select: (index) => {
      setChosen(index === null ? null : { index, count: boxes.length });
    },
    draw: (at) => {
      const index = boxes.length;
      void onDraw({ kind: "?", at, said: "" }).then((taken) => {
        if (taken) setChosen({ index, count: index + 1 });
      });
    },
    reshape: (index, at) => change(index, (box) => ({ ...box, at })),
    link: (index, to) => {
      void change(index, (box) => relinked(box, { as: box.as ?? "on", to }));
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
    linkSelected: (to) => {
      changeSelected((box) => relinked(box, to === null ? null : { as: box.as ?? "on", to }));
    },
    setAs: (as) => {
      changeSelected((box) => (box.to === undefined ? box : relinked(box, { as, to: box.to })));
    },
    takeOut: () => {
      if (selected === null) return;
      onTakeOut(selected.index);
      setChosen(null);
    },
  };
}
