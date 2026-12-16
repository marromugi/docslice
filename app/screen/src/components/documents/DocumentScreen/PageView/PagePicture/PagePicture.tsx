import { clsx } from "clsx";
import { Note } from "@/components/ui/Note";
import { AreaFrame } from "./AreaFrame";
import { DrawingBox } from "./DrawingBox";
import { DrawnBoxFrame } from "./DrawnBoxFrame";
import { LinkLayer } from "./LinkLayer";
import type { PagePictureProps } from "./type";
import { usePagePicture } from "./usePagePicture";
import { usePictureGestures } from "./usePictureGestures";

/** The page's picture, scale times the pane's width, with a frame over each area, the links between boxes and areas,
 * and each box drawn in the draft once the picture has loaded. Every drag and key on it goes through one place: a drag
 * over the picture draws a box, drags on a drawn box move, resize or link it, and two fingers move and zoom it. */
export function PagePicture({ stageRef, ...props }: PagePictureProps) {
  const { src, size, areas, doubted, selected, onSelect, boxes, selectedBox, onSelectBox, canDraw, canEdit, scale } = props;
  const picture = usePagePicture(size, areas, doubted, selected);
  const gestures = usePictureGestures({
    boxes,
    areas: picture.targets,
    selected: selectedBox,
    loaded: picture.loaded,
    canDraw,
    canEdit,
    onDraw: props.onDraw,
    onReshape: props.onReshape,
    onLink: props.onLink,
    onSelect: onSelectBox,
    onTakeOut: props.onTakeOut,
    scroller: props.scroller,
    onZoom: props.onZoom,
    onPan: props.onPan,
  });
  return (
    <>
      {picture.failed ? <Note tone="error" className="text-sm">The page&apos;s picture couldn&apos;t be loaded. Reload; if it persists, build the page again.</Note> : null}
      <div
        aria-label="The page, to draw boxes on"
        role="group"
        tabIndex={-1}
        ref={stageRef}
        {...gestures.stage}
        style={{ width: `${String(scale * 100)}%` }}
        className={clsx(
          // place
          "relative",
          // pointer: a drag draws or moves instead of scrolling, selecting text or dragging the picture
          "cursor-crosshair touch-none select-none",
          // focus: it takes the keys for the selected box
          "outline-none",
        )}
      >
        <img src={src} alt="The page" draggable={false} onLoad={picture.onLoad} onError={picture.onError} className="block h-auto w-full bg-white shadow-sm" />
        <div aria-label="Areas" role="group" className="absolute inset-0">
          {picture.frames.map((frame) => (
            <AreaFrame key={frame.n} frame={frame} onSelect={onSelect} />
          ))}
        </div>
        {picture.loaded ? (
          <>
            <LinkLayer links={gestures.links} selected={selectedBox} linking={gestures.linking} onSelect={onSelectBox} onUnlink={props.onUnlink} />
            <div aria-label="Boxes drawn" role="group" className="pointer-events-none absolute inset-0">
              {gestures.placed.map((box) => (
                <DrawnBoxFrame
                  key={box.index}
                  box={box}
                  selected={box.index === selectedBox}
                  canEdit={canEdit}
                  onSelect={onSelectBox}
                />
              ))}
              {gestures.drawing === null ? null : <DrawingBox at={gestures.drawing} />}
            </div>
          </>
        ) : null}
      </div>
    </>
  );
}
