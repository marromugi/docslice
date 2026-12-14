import { useState } from "react";
import type { Area } from "@/lib/documents/readPage";
import { placeFrames } from "./placeFrames";
import type { UsePagePicture } from "./type";

/** Where the page's areas sit on its picture, once the picture has loaded and its size in pixels is known. */
export function usePagePicture(size: [number, number], areas: Area[], doubted: ReadonlySet<number>, selected: number | null): UsePagePicture {
  const [loaded, setLoaded] = useState<{ width: number; height: number } | "failed" | null>(null);
  const picture = loaded === null || loaded === "failed" ? null : loaded;
  return {
    frames: picture === null ? [] : placeFrames(areas, size, picture).map((frame) => ({ ...frame, doubted: doubted.has(frame.n), selected: frame.n === selected })),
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
