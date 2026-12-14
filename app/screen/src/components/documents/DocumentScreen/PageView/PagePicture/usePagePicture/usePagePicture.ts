import { useState } from "react";
import type { Area } from "@/lib/documents/readPage";
import { placeFrames } from "./placeFrames";
import type { UsePagePicture } from "./type";

/** Where the page's areas sit on its picture, to frame them and to link boxes to them, once the picture has loaded
 * and its size in pixels is known. */
export function usePagePicture(size: [number, number], areas: Area[], doubted: ReadonlySet<number>, selected: number | null): UsePagePicture {
  const [loaded, setLoaded] = useState<{ width: number; height: number } | "failed" | null>(null);
  const picture = loaded === null || loaded === "failed" ? null : loaded;
  const frames = picture === null ? [] : placeFrames(areas, size, picture);
  return {
    frames: frames.map((frame) => ({ ...frame, doubted: doubted.has(frame.n), selected: frame.n === selected })),
    targets: frames.map(({ n, x, y, width, height }) => ({ to: n, at: [x / 100, y / 100, width / 100, height / 100] })),
    loaded: picture !== null,
    failed: loaded === "failed",
    onLoad: (event) => {
      const { naturalWidth, naturalHeight } = event.currentTarget;
      setLoaded({ width: naturalWidth, height: naturalHeight });
    },
    onError: () => {
      setLoaded("failed");
    },
  };
}
