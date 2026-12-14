import { useContext, useState } from "react";
import { PictureName } from "../PictureName";
import { PageFilesContext } from "./pageFiles";
import type { PreviewPictureProps } from "./type";

/** A file name with no folder, scheme, query or fragment: a picture build wrote beside page.md. */
function besidePageMd(src: string): boolean {
  return src !== "" && !src.startsWith(".") && !/[/\\:?#]/.test(src);
}

/** A picture page.md links to: one beside page.md is shown; one elsewhere, or one that fails to load, by its name. */
export function PreviewPicture({ src, alt }: PreviewPictureProps) {
  const files = useContext(PageFilesContext);
  const [failed, setFailed] = useState<string | null>(null);
  if (files === null || typeof src !== "string" || !besidePageMd(src) || failed === src) return <PictureName src={src} alt={alt} />;
  return (
    <img
      src={files(src)}
      alt={alt ?? src}
      loading="lazy"
      onError={() => {
        setFailed(src);
      }}
      className="my-2 block h-auto max-w-full rounded border border-line"
    />
  );
}
