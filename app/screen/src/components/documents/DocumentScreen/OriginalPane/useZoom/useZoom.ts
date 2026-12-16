import { useCallback, useRef, useState } from "react";
import { flushSync } from "react-dom";

const step = 1.25;

/** How large the page is drawn, 1 being as wide as the pane. Zooming keeps the middle of what is seen in the middle;
 * ctrl or ⌘ with the wheel, a trackpad's pinch, zooms too. */
export function useZoom() {
  const [scale, setScale] = useState(1);
  const now = useRef({ scale: 1, pane: null as HTMLElement | null });

  const to = useCallback((wanted: number) => {
    const { pane } = now.current;
    const next = Math.min(4, Math.max(1, wanted));
    if (pane === null || next === now.current.scale) return;
    const x = (pane.scrollLeft + pane.clientWidth / 2) / pane.scrollWidth;
    const y = (pane.scrollTop + pane.clientHeight / 2) / pane.scrollHeight;
    now.current.scale = next;
    flushSync(() => {
      setScale(next);
    });
    pane.scrollLeft = x * pane.scrollWidth - pane.clientWidth / 2;
    pane.scrollTop = y * pane.scrollHeight - pane.clientHeight / 2;
  }, []);

  const room = useCallback(
    (pane: HTMLElement | null) => {
      now.current.pane = pane;
      if (pane === null) return;
      const onWheel = (event: WheelEvent) => {
        if (!event.ctrlKey && !event.metaKey) return;
        event.preventDefault();
        to(now.current.scale * Math.exp(-event.deltaY / 200));
      };
      pane.addEventListener("wheel", onWheel, { passive: false });
      return () => {
        now.current.pane = null;
        pane.removeEventListener("wheel", onWheel);
      };
    },
    [to],
  );

  return {
    scale,
    room,
    zoomIn: () => {
      to(now.current.scale * step);
    },
    zoomOut: () => {
      to(now.current.scale / step);
    },
    fit: () => {
      to(1);
    },
  };
}
