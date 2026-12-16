import { useCallback, useRef, useState } from "react";
import { flushSync } from "react-dom";
import { clampZoom } from "./clampZoom";
import type { Point, UsePageZoom } from "./type";

const step = 1.25;

/** How wide the page's picture is drawn in its pane, from the pane's width up, changed with the bar's buttons, the
 * keys + - 0, ctrl or ⌘ with the wheel (a trackpad's pinch), or a pinch of two fingers on the picture. Another page
 * starts at the pane's width. The pane scrolls so the point zoomed at stays where it is. */
export function usePageZoom(picture: string): UsePageZoom {
  const view = useRef<HTMLElement | null>(null);
  const stage = useRef<HTMLElement | null>(null);
  const [zoom, setZoom] = useState({ picture, scale: 1 });
  if (zoom.picture !== picture) setZoom({ picture, scale: 1 });
  const scale = zoom.picture === picture ? zoom.scale : 1;

  function zoomTo(next: number, anchor?: Point) {
    const pane = view.current;
    const shown = stage.current;
    if (pane === null || shown === null) return;
    const to = clampZoom(next);
    if (to === scale) return;
    const box = pane.getBoundingClientRect();
    const at = anchor ?? { x: box.left + pane.clientWidth / 2, y: box.top + pane.clientHeight / 2 };
    const placed = shown.getBoundingClientRect();
    const left = pane.scrollLeft + (at.x - placed.left) * (to / scale - 1);
    const top = pane.scrollTop + (at.y - placed.top) * (to / scale - 1);
    flushSync(() => {
      setZoom({ picture, scale: to });
    });
    pane.scrollLeft = left;
    pane.scrollTop = top;
  }

  const scroller = useCallback(() => view.current, []);

  return {
    scale,
    percent: Math.round(scale * 100),
    canZoomIn: clampZoom(scale * step) !== scale,
    canZoomOut: clampZoom(scale / step) !== scale,
    zoomIn: () => {
      zoomTo(scale * step);
    },
    zoomOut: () => {
      zoomTo(scale / step);
    },
    fit: () => {
      zoomTo(1);
    },
    zoomBy: (factor, at) => {
      zoomTo(scale * factor, at);
    },
    panBy: (by) => {
      const pane = view.current;
      if (pane === null) return;
      pane.scrollLeft -= by.x;
      pane.scrollTop -= by.y;
    },
    scroller,
    scrollerRef: (element) => {
      view.current = element;
      if (element === null) return;
      const onWheel = (event: WheelEvent) => {
        if (!event.ctrlKey && !event.metaKey) return;
        event.preventDefault();
        zoomTo(scale * Math.exp(-event.deltaY / 200), { x: event.clientX, y: event.clientY });
      };
      element.addEventListener("wheel", onWheel, { passive: false });
      return () => {
        element.removeEventListener("wheel", onWheel);
      };
    },
    stageRef: (element) => {
      stage.current = element;
    },
    onKeyDown: (event) => {
      if (event.ctrlKey || event.metaKey || event.altKey) return;
      if (event.target instanceof HTMLInputElement || event.target instanceof HTMLTextAreaElement || event.target instanceof HTMLSelectElement) return;
      if (event.key === "+" || event.key === "=") zoomTo(scale * step);
      else if (event.key === "-") zoomTo(scale / step);
      else if (event.key === "0") zoomTo(1);
      else return;
      event.preventDefault();
    },
  };
}
