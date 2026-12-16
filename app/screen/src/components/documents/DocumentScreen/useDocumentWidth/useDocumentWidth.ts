import { useRef, useState, type KeyboardEvent, type MouseEvent, type PointerEvent } from "react";
import { flushSync } from "react-dom";
import type { UseDocumentWidth } from "./type";

const narrowest = 280;
const step = 16;

/** The width the document is drawn at now: the screen holds it to what leaves room beside it. */
function drawn(handle: HTMLElement): number {
  if (handle.parentElement === null) throw new Error("the width handle is not inside the document's column");
  return Math.round(handle.parentElement.getBoundingClientRect().width);
}

/** The width of the document beside the page, which its left edge drags. */
export function useDocumentWidth(): UseDocumentWidth {
  const [width, setWidth] = useState<number | null>(null);
  const drag = useRef<{ x: number; width: number; moved: boolean } | null>(null);

  /** Asks for a width, and keeps the one the screen gave. */
  function ask(handle: HTMLElement, wanted: number) {
    flushSync(() => {
      setWidth(Math.max(narrowest, Math.round(wanted)));
    });
    setWidth(drawn(handle));
  }

  function follow(event: PointerEvent<HTMLElement>) {
    const from = drag.current;
    // until the pointer moves sideways, the document keeps the screen's own width
    if (from === null || (!from.moved && event.clientX === from.x)) return;
    from.moved = true;
    ask(event.currentTarget, from.width + from.x - event.clientX);
  }

  return {
    width,
    handle: {
      onPointerDown(event: PointerEvent<HTMLElement>) {
        if (event.button !== 0) return;
        event.currentTarget.setPointerCapture(event.pointerId);
        drag.current = { x: event.clientX, width: drawn(event.currentTarget), moved: false };
      },
      onMouseDown(event: MouseEvent<HTMLElement>) {
        // else the browser drags a picture the widened document brings under the pointer, and ends this drag
        event.preventDefault();
        event.currentTarget.focus();
      },
      onPointerMove: follow,
      onPointerUp: follow,
      onLostPointerCapture() {
        drag.current = null;
      },
      onKeyDown(event: KeyboardEvent<HTMLElement>) {
        const by = event.key === "ArrowLeft" ? step : event.key === "ArrowRight" ? -step : 0;
        if (by === 0) return;
        event.preventDefault();
        ask(event.currentTarget, drawn(event.currentTarget) + by);
      },
    },
  };
}
