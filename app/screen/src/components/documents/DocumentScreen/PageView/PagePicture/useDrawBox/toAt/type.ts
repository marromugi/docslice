/** A point on the screen, in CSS pixels from the viewport's top left, as pointer events give it. */
export type Point = { x: number; y: number };

/** Where the picture is on the screen, as getBoundingClientRect gives it. */
export type Rect = { left: number; top: number; width: number; height: number };
