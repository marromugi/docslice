import { Note } from "@/components/ui/Note";
import { AreaFrame } from "./AreaFrame";
import type { PagePictureProps } from "./type";
import { usePagePicture } from "./usePagePicture";

/** The page's picture, with a frame over each area once the picture has loaded. */
export function PagePicture({ src, size, areas, doubted, selected, onSelect }: PagePictureProps) {
  const picture = usePagePicture(size, areas, doubted, selected);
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
      </div>
    </>
  );
}
