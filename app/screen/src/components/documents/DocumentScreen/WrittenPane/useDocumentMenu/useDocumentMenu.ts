import { type MouseEvent, type RefObject, useCallback, useState } from "react";
import type { MenuEntry } from "@/components/ui/Menu";
import { blockSelector, chosenIn, linesOf, wordsOf } from "@/lib/documents/chosenWords";
import type { Place } from "@/lib/documents/readView";
import type { Review } from "../../useReview";

type Opened = { x: number; y: number; block: Omit<Place, "quote" | "nth">; text: string; words: Place | null };

/** How much of the words chosen an entry names. */
const named = 14;

function short(words: string): string {
  const plain = words.replace(/\s+/g, " ");
  return plain.length > named ? `${plain.slice(0, named)}…` : plain;
}

function openedOn(block: HTMLElement, x: number, y: number, words: Place | null): Opened {
  return { x, y, block: { ...linesOf(block), what: block.dataset.what ?? "paragraph" }, text: wordsOf(block), words };
}

/** The menu a right click opens on the document drawn in root: to comment on the words chosen, on the block, or on the
 * page, to show it in the file, and to copy it. */
export function useDocumentMenu(root: RefObject<HTMLElement | null>, review: Review) {
  const [opened, setOpened] = useState<Opened | null>(null);
  const close = useCallback(() => {
    setOpened(null);
  }, []);


  const onContextMenu = (event: MouseEvent<HTMLElement>) => {
    const { target, clientX: x, clientY: y } = event;
    const body = review.view?.body;
    if (!(target instanceof Element) || root.current === null || body === undefined) return;
    if (target.closest("textarea, a[href], [data-added]") !== null) return; // the browser's own: paste, open a link
    const block = target.closest<HTMLElement>(blockSelector);
    if (block === null) return;
    event.preventDefault();
    // A right click outside what is chosen is not about it. In a chart it is about the box under it.
    const chosen = chosenIn(root.current, body);
    const on = chosen !== null && [...chosen.range.getClientRects()].some((r) => x >= r.left - 2 && x <= r.right + 2 && y >= r.top - 2 && y <= r.bottom + 2);
    let words = on ? chosen.place : null;
    if (!on) {
      const box = target.closest(".node, .cluster-label, .edgeLabel");
      if (box === null) getSelection()?.removeAllRanges();
      else {
        getSelection()?.selectAllChildren(box);
        words = chosenIn(root.current, body)?.place ?? null;
      }
    }
    setOpened(openedOn(block, x, y, words));
  };

  // Keeps its identity: a new one would draw every block of the document again.
  const openAt = useCallback((block: HTMLElement, x: number, y: number, quote: string) => {
    setOpened(openedOn(block, x, y, quote === "" ? null : { ...linesOf(block), what: "screen", quote, nth: 0 }));
  }, []);

  let menu: { x: number; y: number; groups: MenuEntry[][]; onClose: () => void } | null = null;
  if (opened !== null) {
    const { x, y, block, text, words } = opened;
    const copied = words?.quote ?? text;
    const say = (place: Place) => () => {
      getSelection()?.removeAllRanges();
      review.write(place);
    };
    menu = {
      x,
      y,
      onClose: close,
      groups: [
        [
          ...(words === null ? [] : [{ icon: "comment" as const, label: `Comment on “${short(words.quote)}”`, act: say(words) }]),
          { icon: "block", label: `Comment on this ${block.what}`, act: say({ ...block, quote: "", nth: 0 }) },
          { icon: "page", label: "Comment on the page", act: say({ from: 0, to: 0, what: "", quote: "", nth: 0 }) },
        ],
        [
          {
            icon: "find",
            label: "Show in the file",
            act: () => {
              review.pointLines(block.from, block.to, true);
            },
          },
          ...(copied === ""
            ? []
            : [
                {
                  icon: "copy" as const,
                  label: "Copy text",
                  act: () => {
                    void navigator.clipboard.writeText(copied);
                  },
                },
              ]),
        ],
      ],
    };
  }
  return { menu, onContextMenu, openAt };
}
