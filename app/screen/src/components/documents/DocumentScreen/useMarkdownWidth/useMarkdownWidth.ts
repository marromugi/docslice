import { useRef, useState, type KeyboardEvent, type PointerEvent } from "react";
import type { UseMarkdownWidth } from "./type";

const narrowest = 280;
const step = 16;

/** The width the Markdown is drawn at now: the screen holds it to what leaves room beside it. */
function shown(handle: HTMLElement): number {
  return handle.parentElement?.getBoundingClientRect().width ?? narrowest;
}

/** The width of the Markdown beside the page, which its left edge drags. */
export function useMarkdownWidth(): UseMarkdownWidth {
  const [width, setWidth] = useState<number | null>(null);
  const drag = useRef<{ x: number; width: number } | null>(null);

  function dragged(clientX: number): number {
    const from = drag.current ?? { x: clientX, width: narrowest };
    return Math.round(Math.max(narrowest, from.width + from.x - clientX));
  }

  return {
    width,
    handle: {
      onPointerDown(event: PointerEvent<HTMLElement>) {
        if (event.button !== 0) return;
        event.currentTarget.setPointerCapture(event.pointerId);
        drag.current = { x: event.clientX, width: shown(event.currentTarget) };
      },
      onPointerMove(event: PointerEvent<HTMLElement>) {
        if (drag.current === null) return;
        setWidth(dragged(event.clientX));
      },
      onPointerUp(event: PointerEvent<HTMLElement>) {
        // a click that didn't move leaves the screen's own width
        if (drag.current === null || event.clientX === drag.current.x) return;
        setWidth(dragged(event.clientX));
      },
      onLostPointerCapture() {
        drag.current = null;
      },
      onKeyDown(event: KeyboardEvent<HTMLElement>) {
        const by = event.key === "ArrowLeft" ? step : event.key === "ArrowRight" ? -step : 0;
        if (by === 0) return;
        event.preventDefault();
        setWidth(Math.round(Math.max(narrowest, shown(event.currentTarget) + by)));
      },
    },
  };
}
