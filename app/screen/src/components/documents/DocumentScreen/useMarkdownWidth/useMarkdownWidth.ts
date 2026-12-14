import { useRef, useState, type KeyboardEvent, type PointerEvent } from "react";
import type { UseMarkdownWidth } from "./type";

const key = "docslice.markdownWidth";
const narrowest = 280;
/** What stays for the page list and the page's picture beside the Markdown. */
const besideIt = 176 + 320;
const step = 16;

function fit(width: number): number {
  return Math.round(Math.max(narrowest, Math.min(width, window.innerWidth - besideIt)));
}

function stored(): number | null {
  const value = Number(window.localStorage.getItem(key));
  return value > 0 ? fit(value) : null;
}

/** The width of the Markdown beside the page, which its left edge drags; kept for the next visit. */
export function useMarkdownWidth(): UseMarkdownWidth {
  const [width, setWidth] = useState(stored);
  const drag = useRef<{ x: number; width: number } | null>(null);

  function keep(next: number | null) {
    setWidth(next);
    if (next === null) window.localStorage.removeItem(key);
    else window.localStorage.setItem(key, String(next));
  }

  /** The width the Markdown has now, dragged or not. */
  function current(handle: HTMLElement): number {
    return width ?? handle.parentElement?.getBoundingClientRect().width ?? narrowest;
  }

  return {
    width,
    handle: {
      onPointerDown(event: PointerEvent<HTMLElement>) {
        event.currentTarget.setPointerCapture(event.pointerId);
        drag.current = { x: event.clientX, width: current(event.currentTarget) };
      },
      onPointerMove(event: PointerEvent<HTMLElement>) {
        if (drag.current === null) return;
        setWidth(fit(drag.current.width + drag.current.x - event.clientX));
      },
      onPointerUp(event: PointerEvent<HTMLElement>) {
        if (drag.current === null) return;
        keep(fit(drag.current.width + drag.current.x - event.clientX));
        drag.current = null;
      },
      onKeyDown(event: KeyboardEvent<HTMLElement>) {
        const by = event.key === "ArrowLeft" ? step : event.key === "ArrowRight" ? -step : 0;
        if (by === 0) return;
        event.preventDefault();
        keep(fit(current(event.currentTarget) + by));
      },
      onDoubleClick() {
        keep(null);
      },
    },
  };
}
