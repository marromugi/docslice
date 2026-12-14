import { clsx } from "clsx";
import { Note } from "@/components/ui/Note";
import { AreaFrame } from "./AreaFrame";
import { DrawingBox } from "./DrawingBox";
import { DrawnBoxFrame } from "./DrawnBoxFrame";
import type { PagePictureProps } from "./type";
import { useDrawBox } from "./useDrawBox";
import { usePagePicture } from "./usePagePicture";

/** The page's picture, with a frame over each area and each box drawn in the draft once the picture has loaded.
 * While drawing, a surface over it all takes the pointer, and a box dragged out on it goes to onDrawn. */
export function PagePicture({ src, size, areas, doubted, selected, onSelect, drawn, selectedBox, onSelectBox, drawing, pending, onDrawn }: PagePictureProps) {
  const picture = usePagePicture(size, areas, doubted, selected);
  const draw = useDrawBox(onDrawn);
  return (
    <>
      {picture.failed ? <Note tone="error" className="text-sm">The page&apos;s picture couldn&apos;t be loaded. Reload; if it persists, build the page again.</Note> : null}
      <div className="relative">
        <img src={src} alt="The page" onLoad={picture.onLoad} onError={picture.onError} className="block h-auto w-full bg-white shadow-sm" />
        <div aria-label="Areas" role="group" className="absolute inset-0">
          {picture.frames.map((frame) => (
            <AreaFrame key={frame.n} frame={frame} onSelect={onSelect} />
          ))}
        </div>
        {picture.loaded ? (
          <div aria-label="Boxes drawn" role="group" className="pointer-events-none absolute inset-0">
            {drawn.map((box) => (
              <DrawnBoxFrame key={box.index} box={box} selected={box.index === selectedBox} onSelect={onSelectBox} />
            ))}
            {pending === null ? null : <DrawingBox at={pending} />}
          </div>
        ) : null}
        {drawing && picture.loaded ? (
          <div
            aria-label="Drag over the page to draw a box; Escape stops"
            role="application"
            tabIndex={-1}
            {...draw.surface}
            className={clsx(
              // place: over the frames and boxes, so the pointer draws instead of selecting
              "absolute inset-0",
              // pointer: no scrolling, selecting text or dragging the picture while drawing
              "cursor-crosshair touch-none select-none",
              // focus: it takes the keyboard while a box is drawn, for Escape
              "outline-none",
            )}
          >
            {draw.drawing === null ? null : <DrawingBox at={draw.drawing} />}
          </div>
        ) : null}
      </div>
    </>
  );
}
