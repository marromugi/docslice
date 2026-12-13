import type { KeyboardEvent, PointerEvent } from "react";
import type { At } from "@/lib/documents/reply";

export type UseDrawBox = {
  /** The box being drawn, as fractions of the picture; null when none is. */
  drawing: At | null;
  /** The handlers of the surface laid over the picture to draw on. */
  surface: {
    onPointerDown: (event: PointerEvent<HTMLElement>) => void;
    onPointerMove: (event: PointerEvent<HTMLElement>) => void;
    onPointerUp: (event: PointerEvent<HTMLElement>) => void;
    onPointerCancel: (event: PointerEvent<HTMLElement>) => void;
    onKeyDown: (event: KeyboardEvent<HTMLElement>) => void;
  };
};
