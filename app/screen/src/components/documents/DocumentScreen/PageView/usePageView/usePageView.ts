import { useState } from "react";
import { boxLetter, maxBoxes } from "@/lib/documents/boxLetter";
import type { PageBox } from "@/lib/documents/pageBoxes";
import type { At, DrawnBox } from "@/lib/documents/reply";
import { sameArea } from "@/lib/documents/sameArea";
import type { UsePageView } from "./type";

/** Drawing a box on the page and choosing one drawn: whether the pointer draws, the box drawn and waiting for its kind
 * and note, and the drawn box selected. boxes are the page's boxes in the draft, notes on areas among them; the
 * selected one is kept as the box itself, so taking out another box, which moves its place, keeps it selected. A box
 * waiting stays until the app has taken it, so a refused save loses nothing written. */
export function usePageView(boxes: readonly PageBox[], onDraw: (box: DrawnBox) => Promise<boolean>, onTakeOut: (index: number) => void): UsePageView {
  const [drawing, setDrawing] = useState(false);
  const [pending, setPending] = useState<At | null>(null);
  const [chosen, setChosen] = useState<DrawnBox | null>(null);
  const drawn = boxes.filter((b) => b.area === null);
  const selected = chosen === null ? null : (drawn.find((b) => sameArea(b.box, chosen) && b.box.said === chosen.said) ?? null);
  const stop = () => {
    setDrawing(false);
    setPending(null);
  };
  return {
    drawn,
    letter: boxLetter(boxes.length),
    full: boxes.length >= maxBoxes,
    drawing,
    pending,
    selected,
    toggleDrawing: () => {
      setPending(null);
      setChosen(null);
      setDrawing(!drawing);
    },
    onDrawn: (at) => {
      setDrawing(false);
      setPending(at);
    },
    cancel: stop,
    add: (box) => {
      const waiting = pending;
      void onDraw(box).then((taken) => {
        if (taken) setPending((now) => (now === waiting ? null : now));
      });
    },
    select: (index) => {
      const box = drawn.find((b) => b.index === index)?.box ?? null;
      setChosen(selected?.index === index ? null : box);
    },
    takeOut: () => {
      if (selected === null) return;
      onTakeOut(selected.index);
      setChosen(null);
    },
    onKeyDown: (event) => {
      if (event.key !== "Escape" || (!drawing && pending === null)) return;
      event.preventDefault();
      stop();
    },
  };
}
