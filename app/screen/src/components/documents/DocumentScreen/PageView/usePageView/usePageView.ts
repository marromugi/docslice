import { useRef, useState } from "react";
import { useWrittenWords } from "@/hooks/documents/useWrittenWords";
import { maxBoxes } from "@/lib/documents/boxLetter";
import type { PageBox } from "@/lib/documents/pageBoxes";
import type { At } from "@/lib/documents/reply";
import { samePlace } from "@/lib/documents/samePlace";
import type { PageViewBoxes, UsePageView } from "./type";

const hints = {
  draw: "Write about the whole page, or drag over it to draw a box and comment on that. Click an area to see its lines in page.md.",
  write: "Write what to improve: on the box selected, or on the whole page when none is.",
  selected: "Drag the box to move it, a handle to resize it. On the page, arrow keys move it, Delete takes it out, Escape lets go.",
  turnedAway: "That change wasn't made: another was still being saved. Do it again.",
  full: `This page holds ${String(maxBoxes)} boxes, the most the draft takes for a page.`,
  noPicture: "Write what to improve. This page has no picture to draw a box on.",
};

/** The words and the boxes of the page, as the person writes, draws, selects and changes them. The selected box is kept
 * by its place among the page's boxes and where it is on the picture: it is selected only while that place still holds a
 * box there, so a box taken out never moves the selection onto another. Boxes are drawn and changed only on a built page
 * with a picture, once the draft is read, and not while a change is on its way: one made then is dropped, and the hint
 * says so until a box is next drawn, changed or selected. A comment being written stays with its box, by where the box is,
 * until the draft has it. */
export function usePageView({ page, drafts, onDraw, onReshape, onComment, onTakeOut, onWords }: PageViewBoxes): UsePageView {
  const { boxes } = drafts;
  const [chosen, setChosen] = useState<{ index: number; at: At; drawn: boolean } | null>(null);
  const [comments, setComments] = useState<readonly { at: At; text: string }[]>([]);
  const [turnedAway, setTurnedAway] = useState(false);
  // How many times the person has gone to the field for the whole page: selecting a box takes that field away.
  const entered = useRef(0);
  const words = useWrittenWords(drafts.words, onWords, drafts.sends);
  const at = chosen === null ? undefined : boxes[chosen.index];
  const selected = chosen === null || at === undefined || !samePlace(at.at, chosen.at) ? null : at;
  const built = page.status === "loaded" && page.value.state === "built" ? page.value : undefined;
  const pictured = built?.picture === true;
  const full = boxes.length >= maxBoxes;
  const hint = () => {
    if (built === undefined || !drafts.loaded) return null;
    if (!pictured) return hints.noPicture;
    if (turnedAway) return hints.turnedAway;
    if (full && selected === null) return hints.full;
    if (boxes.length > 0 && drafts.words === undefined && boxes.every((box) => box.said === "")) return hints.write;
    return selected === null ? hints.draw : hints.selected;
  };
  const commentOn = (box: PageBox, drawn: boolean) => {
    const text = comments.find((c) => samePlace(c.at, box.at))?.text ?? box.said;
    const canAdd = text.trim() !== box.said;
    const add = () => {
      void onComment(box.index, text.trim()).then((taken) => {
        // What was written while the draft was taking this stays.
        if (taken) setComments((now) => now.filter((c) => !samePlace(c.at, box.at) || c.text !== text));
      });
    };
    return {
      text,
      write: (text: string) => {
        setComments((now) => [...now.filter((c) => !samePlace(c.at, box.at)), { at: box.at, text }]);
      },
      canAdd,
      add,
      adds: box.said === "" ? "Add to the draft" : "Change it in the draft",
      replaces: null,
      begun: drawn,
      keep: () => {
        if (canAdd && drafts.ready) add();
      },
    };
  };
  return {
    built,
    canDraw: pictured && drafts.ready && !full,
    canEdit: pictured && drafts.ready,
    hint: hint(),
    selected,
    select: (index) => {
      const box = index === null ? undefined : boxes[index];
      setChosen(box === undefined ? null : { index: box.index, at: box.at, drawn: false });
      setTurnedAway(false);
    },
    draw: (at) => {
      if (!pictured || full) return;
      if (!drafts.ready) {
        setTurnedAway(true);
        return;
      }
      const index = boxes.length;
      const before = entered.current;
      void onDraw(at).then((taken) => {
        if (!taken) return;
        setTurnedAway(false);
        // A new box has no comment, whatever was written on one that was there before.
        setComments((now) => now.filter((c) => !samePlace(c.at, at)));
        if (entered.current === before) setChosen({ index, at, drawn: true });
      });
    },
    reshape: (index, at) => {
      const before = boxes[index]?.at;
      if (before === undefined) return Promise.resolve(false);
      if (!drafts.ready) {
        setTurnedAway(true);
        return Promise.resolve(false);
      }
      return onReshape(index, at).then((taken) => {
        if (!taken) return false;
        setTurnedAway(false);
        setChosen((now) => (now?.index === index && samePlace(now.at, before) ? { ...now, at } : now));
        setComments((now) => now.map((c) => (samePlace(c.at, before) ? { ...c, at } : c)));
        return true;
      });
    },
    takeOut: () => {
      if (selected === null) return;
      onTakeOut(selected.index);
      setChosen(null);
      setTurnedAway(false);
    },
    words,
    enterWords: () => {
      entered.current += 1;
    },
    keepWords: () => {
      if (words.addsOnLeaving && drafts.ready) words.add();
    },
    comment: selected === null ? null : commentOn(selected, chosen?.drawn === true),
  };
}
