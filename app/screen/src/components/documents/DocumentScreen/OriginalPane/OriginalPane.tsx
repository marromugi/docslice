import { clsx } from "clsx";
import { useEffect, useRef, useState } from "react";
import { Button } from "@/components/ui/Button";
import { bringInPane } from "@/lib/ui/bringInPane";
import type { OriginalPaneProps } from "./type";
import { useZoom } from "./useZoom";

/** The page as it looks in the file, with where what is pointed at in the document comes from. */
export function OriginalPane({ page, title, picture, ratio, light }: OriginalPaneProps) {
  const { scale, room, zoomIn, zoomOut, fit } = useZoom();
  const [missing, setMissing] = useState(false);
  const first = useRef<HTMLDivElement>(null);
  const spots = new Map(light.spots.filter((spot) => spot.page === page).map((spot) => [`${String(spot.x)} ${String(spot.y)} ${String(spot.w)} ${String(spot.h)}`, spot]));
  useEffect(() => {
    const near: ScrollIntoViewOptions = { block: "nearest", inline: "nearest", behavior: "smooth" };
    if (light.bring === "pane") bringInPane(first.current, near);
    else if (light.bring) first.current?.scrollIntoView(near);
  }, [light]);
  return (
    <section aria-label="Page" className="flex h-full min-h-0 flex-col bg-ground">
      <div className="flex h-10 shrink-0 items-center justify-between gap-3 border-b border-line bg-white px-4 text-[13px] whitespace-nowrap">
        <h2 className="truncate font-semibold">
          p. {page}
          <span className="ml-3">{title}</span>
        </h2>
        <div role="group" aria-label="Zoom" className="flex shrink-0 items-center gap-1">
          <Button type="button" tone="outline" aria-label="Zoom out" disabled={scale <= 1} onClick={zoomOut}>
            −
          </Button>
          <output className="min-w-11 text-center text-xs text-muted tabular-nums">{Math.round(scale * 100)}%</output>
          <Button type="button" tone="outline" aria-label="Zoom in" disabled={scale >= 4} onClick={zoomIn}>
            +
          </Button>
          <Button type="button" tone="outline" disabled={scale === 1} onClick={fit}>
            Fit
          </Button>
        </div>
      </div>
      <div ref={room} className="min-h-0 flex-1 overflow-auto p-3 md:p-6">
        <div className="relative bg-white shadow-sm" style={{ width: `${String(scale * 100)}%`, aspectRatio: ratio }}>
          {missing ? (
            <p className="p-4 text-[13px] text-muted">There is no picture of this page.</p>
          ) : (
            <img
              src={picture}
              alt={`Page ${String(page)} of the file`}
              onError={() => {
                setMissing(true);
              }}
              className="block size-full"
            />
          )}
          {[...spots].map(([key, { x, y, w, h }], i) => (
            <div
              key={key}
              ref={i === 0 ? first : undefined}
              data-spot
              className={clsx(
                // layout
                "pointer-events-none absolute",
                // shape and color
                "rounded-[3px] border-2 border-accent bg-accent/7",
              )}
              style={{ left: `${String(x * 100)}%`, top: `${String(y * 100)}%`, width: `${String(w * 100)}%`, height: `${String(h * 100)}%` }}
            />
          ))}
        </div>
      </div>
    </section>
  );
}
