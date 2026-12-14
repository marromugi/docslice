import { clsx } from "clsx";
import type { DrawingBoxProps } from "./type";

/** The box being drawn, or drawn and waiting for its kind and note: a dashed frame in the accent color. */
export function DrawingBox({ at }: DrawingBoxProps) {
  const [left, top, width, height] = at;
  return (
    <div
      aria-hidden="true"
      className={clsx(
        // place
        "pointer-events-none absolute",
        // shape and color
        "border-2 border-dashed border-accent bg-accent/10",
      )}
      style={{ left: `${String(left * 100)}%`, top: `${String(top * 100)}%`, width: `${String(width * 100)}%`, height: `${String(height * 100)}%` }}
    />
  );
}
