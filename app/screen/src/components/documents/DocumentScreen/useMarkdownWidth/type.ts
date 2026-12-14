import type { KeyboardEvent, PointerEvent } from "react";

export type UseMarkdownWidth = {
  /** The Markdown's width in pixels, as drawn when it was last changed; null for the screen's own width. */
  width: number | null;
  /** Handlers for the handle on the Markdown's edge: a drag or the Left and Right keys change the width. */
  handle: {
    onPointerDown: (event: PointerEvent<HTMLElement>) => void;
    onPointerMove: (event: PointerEvent<HTMLElement>) => void;
    onPointerUp: (event: PointerEvent<HTMLElement>) => void;
    /** Ends the drag: after the pointer is up, and when the browser takes the pointer away. */
    onLostPointerCapture: () => void;
    onKeyDown: (event: KeyboardEvent<HTMLElement>) => void;
  };
};
