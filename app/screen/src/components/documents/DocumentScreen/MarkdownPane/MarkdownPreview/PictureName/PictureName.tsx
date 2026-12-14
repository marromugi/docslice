import type { PictureNameProps } from "./type";

/** Stands in for a picture page.md links to: its file name and what it shows, in a box. */
export function PictureName({ src, alt }: PictureNameProps) {
  return (
    <span className="inline-block rounded border border-dashed border-line bg-ground px-2 py-1 text-xs text-muted">
      Picture {typeof src === "string" ? src : ""}
      {alt === undefined || alt === "" ? null : `: ${alt}`} (not shown here)
    </span>
  );
}
