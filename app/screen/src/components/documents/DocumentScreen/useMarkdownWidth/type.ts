import type { KeyboardEvent, PointerEvent } from "react";

export type UseMarkdownWidth = {
  /** The Markdown's width in pixels, as dragged; null for the screen's own width. */
  width: number | null;
  /** Handlers for the handle on the Markdown's edge: drag or arrow keys change the width, a double click undoes it. */
  handle: {
    onPointerDown: (event: PointerEvent<HTMLElement>) => void;
    onPointerMove: (event: PointerEvent<HTMLElement>) => void;
    onPointerUp: (event: PointerEvent<HTMLElement>) => void;
    onKeyDown: (event: KeyboardEvent<HTMLElement>) => void;
    onDoubleClick: () => void;
  };
};
