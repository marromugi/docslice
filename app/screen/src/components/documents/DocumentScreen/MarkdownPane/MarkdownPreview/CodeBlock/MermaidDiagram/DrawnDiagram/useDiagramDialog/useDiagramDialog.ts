import { useCallback, useMemo, useRef, useState } from "react";
import { flushSync } from "react-dom";
import { clampScale, fitScale } from "./fitScale";
import type { UseDiagramDialog } from "./type";
import { viewBoxSize } from "./viewBoxSize";

const edge = 24;
const step = 1.25;

type Point = { x: number; y: number };

/** A modal dialog showing a copy of the diagram over the whole window, zoomed with its buttons, the keys + - 0, or
 * ctrl or ⌘ with the wheel (a trackpad's pinch), and moved by dragging or scrolling. Escape closes it, as it closes
 * every modal <dialog>. The copy is put in a shadow root of its own with the drawing's styles, as the pane's is. */
export function useDiagramDialog(svg: SVGSVGElement, sheet: CSSStyleSheet): UseDiagramDialog {
  const dialog = useRef<HTMLDialogElement | null>(null);
  const viewport = useRef<HTMLDivElement | null>(null);
  const host = useRef<HTMLDivElement | null>(null);
  const drag = useRef<{ from: Point; left: number; top: number } | null>(null);
  const size = useMemo(() => viewBoxSize(svg), [svg]);
  const [scale, setScale] = useState(1);

  /** Draws the diagram at `next`, keeping the point of it under `anchor`, in the viewport's pixels, where it was. */
  function zoomTo(next: number, anchor?: Point) {
    const view = viewport.current;
    const shown = host.current;
    if (view === null || shown === null) return;
    const to = clampScale(next);
    const at = anchor ?? { x: view.clientWidth / 2, y: view.clientHeight / 2 };
    const x = (view.scrollLeft + at.x - shown.offsetLeft) / scale;
    const y = (view.scrollTop + at.y - shown.offsetTop) / scale;
    flushSync(() => {
      setScale(to);
    });
    view.scrollLeft = x * to + shown.offsetLeft - at.x;
    view.scrollTop = y * to + shown.offsetTop - at.y;
  }

  function fit() {
    const view = viewport.current;
    if (view === null) return;
    zoomTo(fitScale(size, { width: view.clientWidth - 2 * edge, height: view.clientHeight - 2 * edge }));
  }

  const diagram = useCallback(
    (element: HTMLDivElement | null) => {
      host.current = element;
      if (element === null) return;
      const root = element.shadowRoot ?? element.attachShadow({ mode: "open" });
      root.adoptedStyleSheets = [sheet];
      const copy = svg.cloneNode(true);
      if (!(copy instanceof SVGSVGElement)) throw new Error("a copy of the diagram's <svg> is not an <svg>");
      copy.style.maxWidth = "";
      copy.style.minWidth = "";
      root.replaceChildren(copy);
    },
    [svg, sheet],
  );

  return {
    dialog: (element) => {
      dialog.current = element;
    },
    viewport: (element) => {
      viewport.current = element;
      if (element === null) return;
      const onWheel = (event: WheelEvent) => {
        if (!event.ctrlKey && !event.metaKey) return;
        event.preventDefault();
        const box = element.getBoundingClientRect();
        zoomTo(scale * Math.exp(-event.deltaY / 200), { x: event.clientX - box.left, y: event.clientY - box.top });
      };
      element.addEventListener("wheel", onWheel, { passive: false });
      return () => {
        element.removeEventListener("wheel", onWheel);
        viewport.current = null;
      };
    },
    diagram,
    width: size.width * scale,
    percent: Math.round(scale * 100),
    edge,
    open: () => {
      dialog.current?.showModal();
      fit();
      const view = viewport.current;
      if (view === null) return;
      view.scrollLeft = 0;
      view.scrollTop = 0;
    },
    close: () => {
      dialog.current?.close();
    },
    zoomIn: () => {
      zoomTo(scale * step);
    },
    zoomOut: () => {
      zoomTo(scale / step);
    },
    fit,
    ownSize: () => {
      zoomTo(1);
    },
    onKeyDown: (event) => {
      if (event.ctrlKey || event.metaKey || event.altKey) return;
      if (event.key === "+" || event.key === "=") zoomTo(scale * step);
      else if (event.key === "-") zoomTo(scale / step);
      else if (event.key === "0") fit();
      else return;
      event.preventDefault();
    },
    onPointerDown: (event) => {
      if (event.button !== 0) return;
      const view = event.currentTarget;
      drag.current = { from: { x: event.clientX, y: event.clientY }, left: view.scrollLeft, top: view.scrollTop };
      view.setPointerCapture(event.pointerId);
    },
    onPointerMove: (event) => {
      const from = drag.current;
      if (from === null) return;
      event.currentTarget.scrollLeft = from.left - (event.clientX - from.from.x);
      event.currentTarget.scrollTop = from.top - (event.clientY - from.from.y);
    },
    onPointerUp: () => {
      drag.current = null;
    },
  };
}
