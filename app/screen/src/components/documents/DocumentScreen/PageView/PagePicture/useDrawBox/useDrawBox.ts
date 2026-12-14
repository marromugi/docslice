import type { PointerEvent } from "react";
import { useState } from "react";
import type { At } from "@/lib/documents/reply";
import { bigEnough, type Point, toAt } from "./toAt";
import type { UseDrawBox } from "./type";

/** Where the pointer is on the picture now, in pixels from its top left, with the picture's size: read at every event,
 * so a picture scrolled or resized during the drag still places the box under the pointer. */
function onPicture(event: PointerEvent<HTMLElement>) {
  const { left, top, width, height } = event.currentTarget.getBoundingClientRect();
  return { point: { x: event.clientX - left, y: event.clientY - top }, size: { left: 0, top: 0, width, height } };
}

/** The box being drawn over the picture by dragging the pointer from one corner to the other, with the main button.
 * On letting go, a box big enough goes to onDrawn; Escape, or the pointer being taken away, drops it. Corners are
 * kept in pixels on the picture, not on the screen. */
export function useDrawBox(onDrawn: (at: At) => void): UseDrawBox {
  const [drag, setDrag] = useState<{ pointer: number; from: Point; to: Point; size: ReturnType<typeof onPicture>["size"] } | null>(null);
  return {
    drawing: drag === null ? null : toAt(drag.from, drag.to, drag.size),
    surface: {
      onPointerDown: (event) => {
        if (event.button !== 0 || drag !== null) return;
        const surface = event.currentTarget;
        surface.setPointerCapture(event.pointerId);
        // Focused for Escape; not scrolled, which would move the picture from under the pointer.
        surface.focus({ preventScroll: true });
        const { point, size } = onPicture(event);
        setDrag({ pointer: event.pointerId, from: point, to: point, size });
      },
      onPointerMove: (event) => {
        if (drag?.pointer !== event.pointerId) return;
        const { point, size } = onPicture(event);
        setDrag({ ...drag, to: point, size });
      },
      onPointerUp: (event) => {
        if (drag?.pointer !== event.pointerId) return;
        setDrag(null);
        const { point, size } = onPicture(event);
        const at = toAt(drag.from, point, size);
        if (bigEnough(at, size)) onDrawn(at);
      },
      onPointerCancel: (event) => {
        if (drag?.pointer === event.pointerId) setDrag(null);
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
