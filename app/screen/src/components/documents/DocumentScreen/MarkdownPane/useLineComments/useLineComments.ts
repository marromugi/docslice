import { useRef, useState } from "react";
import type { Piece } from "@/lib/documents/reply";
import { samePiece } from "@/lib/documents/samePiece";
import type { ChosenLines, LineCommentsOptions, UseLineComments } from "./type";

/** The most comments on lines a page's words hold: the app refuses more. */
const maxLines = 52;

/** The lines of markdown. The empty line after a final newline is not a line. */
function linesOf(markdown: string): string[] {
  const texts = markdown.split("\n");
  if (texts.at(-1) === "") texts.pop();
  return texts;
}

/** The lines of page.md a person chooses, and what they write on them. A comment is on the text the lines held when they
 * were chosen: they are marked only while page.md holds that text there. What is being written stays with its lines until
 * the draft has it, and goes on moving to another page. */
export function useLineComments({ n, markdown, ready, drafted, onSay }: LineCommentsOptions): UseLineComments {
  const [chosen, setChosen] = useState<{ first: number; piece: Piece; begun: boolean } | null>(null);
  const [written, setWritten] = useState<readonly { piece: Piece; text: string }[]>([]);
  const [choosing, setChoosing] = useState(false);
  // The line the pointer was pressed on, while it is held.
  const pressed = useRef<number | null>(null);
  // Adjusted while rendering, not in an Effect, so a page never renders with the lines chosen on another.
  const [page, setPage] = useState(n);
  if (page !== n) {
    setPage(n);
    setChosen(null);
    setWritten([]);
    setChoosing(false);
  }

  const texts = linesOf(markdown ?? "");
  const textOf = (from: number, to: number) => texts.slice(from - 1, to).join("\n");
  const holds = (piece: Piece) => piece.to <= texts.length && textOf(piece.from, piece.to) === piece.text;
  const commented: Piece[] = [...drafted, ...written.filter((w) => w.text.trim() !== "" && !drafted.some((d) => samePiece(d, w.piece))).map((w) => w.piece)];
  const marked = commented.filter(holds);
  const within = (line: number, piece: Piece) => line >= piece.from && line <= piece.to;

  const select = (first: number, last: number, begun: boolean) => {
    const from = Math.min(first, last);
    const to = Math.max(first, last);
    setChosen({ first, piece: { from, to, text: textOf(from, to) }, begun });
  };
  const open = (piece: Piece, begun: boolean) => {
    const { from, to, text } = piece;
    setChosen({ first: from, piece: { from, to, text }, begun });
  };

  const writingOn = (piece: Piece, begun: boolean): ChosenLines => {
    const kept = drafted.find((d) => samePiece(d, piece));
    const said = kept?.said ?? "";
    const text = written.find((w) => samePiece(w.piece, piece))?.text ?? said;
    const drop = () => {
      setWritten((now) => now.filter((w) => !samePiece(w.piece, piece)));
    };
    const empty = piece.text.trim() === "";
    const full = kept === undefined && drafted.length >= maxLines;
    const canAdd = text.trim() !== said && !empty && !full;
    const add = () => {
      void onSay(piece, text.trim()).then((taken) => {
        // What was written while the draft was taking this stays.
        if (taken) setWritten((now) => now.filter((w) => !samePiece(w.piece, piece) || w.text !== text));
      });
    };
    return {
      piece,
      current: holds(piece),
      words: {
        text,
        write: (text) => {
          setWritten((now) => [...now.filter((w) => !samePiece(w.piece, piece)), { piece, text }]);
        },
        canAdd,
        add,
        adds: kept === undefined ? "Add to the draft" : "Change it in the draft",
        replaces: null,
      },
      problem: empty ? "Nothing is written there: choose lines that hold something." : full ? `This page holds ${String(maxLines)} comments on lines, the most the draft takes for a page.` : null,
      begun,
      keep: () => {
        if (canAdd && ready) add();
      },
      takeOut: () => {
        if (kept !== undefined) void onSay(piece, "");
        drop();
        setChosen(null);
      },
      close: () => {
        setChosen(null);
      },
      drafted: kept !== undefined,
    };
  };

  return {
    lines: texts.map((text, i) => ({
      n: i + 1,
      text,
      commented: marked.some((piece) => within(i + 1, piece)),
      chosen: chosen !== null && holds(chosen.piece) && within(i + 1, chosen.piece),
    })),
    changed: markdown === null ? [] : commented.filter((piece) => !holds(piece)),
    chosen: chosen === null || choosing ? null : writingOn(chosen.piece, chosen.begun),
    choose: (line, pointer) => {
      const on = marked.find((piece) => within(line, piece));
      if (on === undefined) select(line, line, pointer);
      else open(on, pointer);
    },
    extend: (line, pointer) => {
      select(chosen?.first ?? line, line, pointer);
    },
    open: (piece) => {
      open(piece, true);
    },
    press: (line) => {
      pressed.current = line;
      const released = new AbortController();
      const release = () => {
        released.abort();
        pressed.current = null;
        setChoosing(false);
      };
      // On the window: the pointer can be let go anywhere.
      window.addEventListener("pointerup", release, { signal: released.signal });
      window.addEventListener("pointercancel", release, { signal: released.signal });
    },
    moveOnto: (line) => {
      const first = pressed.current;
      if (first === null || (line === first && !choosing)) return;
      setChoosing(true);
      select(first, line, true);
    },
  };
}
