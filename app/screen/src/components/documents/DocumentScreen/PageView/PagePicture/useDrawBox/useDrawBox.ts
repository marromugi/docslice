import { useState } from "react";
import type { At } from "@/lib/documents/reply";
import { bigEnough, type Point, type Rect, toAt } from "./toAt";
import type { UseDrawBox } from "./type";

/** The box being drawn over the picture by dragging the pointer from one corner to the other. On letting go, a box
 * big enough goes to onDrawn; Escape, or the pointer being taken away, drops it. */
export function useDrawBox(onDrawn: (at: At) => void): UseDrawBox {
  const [drag, setDrag] = useState<{ pointer: number; from: Point; to: Point; rect: Rect } | null>(null);
  return {
    drawing: drag === null ? null : toAt(drag.from, drag.to, drag.rect),
    surface: {
      onPointerDown: (event) => {
        if (event.button !== 0) return;
        const surface = event.currentTarget;
        surface.setPointerCapture(event.pointerId);
        surface.focus();
        const { left, top, width, height } = surface.getBoundingClientRect();
        const at = { x: event.clientX, y: event.clientY };
        setDrag({ pointer: event.pointerId, from: at, to: at, rect: { left, top, width, height } });
      },
      onPointerMove: (event) => {
        if (drag?.pointer !== event.pointerId) return;
        setDrag({ ...drag, to: { x: event.clientX, y: event.clientY } });
      },
      onPointerUp: (event) => {
        if (drag?.pointer !== event.pointerId) return;
        setDrag(null);
        const at = toAt(drag.from, { x: event.clientX, y: event.clientY }, drag.rect);
        if (bigEnough(at, drag.rect)) onDrawn(at);
      },
      onPointerCancel: () => {
        setDrag(null);
      },
      onKeyDown: (event) => {
        if (event.key !== "Escape" || drag === null) return;
        event.stopPropagation();
        if (event.currentTarget.hasPointerCapture(drag.pointer)) event.currentTarget.releasePointerCapture(drag.pointer);
        setDrag(null);
      },
    },
  };
}
