import { useContext, useState } from "react";
import { PictureName } from "../PictureName";
import { PageFilesContext } from "./pageFiles";
import type { PreviewPictureProps } from "./type";

/** The file name src links to beside page.md, as the folder spells it; null for a link with a folder, scheme, query or
 * fragment, or one that is not written as a URL. The Markdown hands src over percent-encoded. */
function besidePageMd(src: string): string | null {
  let name: string;
  try {
    name = decodeURIComponent(src);
  } catch (error) {
    if (error instanceof URIError) return null;
    throw error;
  }
  return name !== "" && !name.startsWith(".") && !/[/\\:?#]/.test(name) ? name : null;
}

/** A picture page.md links to: one beside page.md is shown; one elsewhere, or one that fails to load, by its name. */
export function PreviewPicture({ src, alt }: PreviewPictureProps) {
  const files = useContext(PageFilesContext);
  const [failed, setFailed] = useState<string | null>(null);
  const name = typeof src === "string" ? besidePageMd(src) : null;
  if (files === null || name === null || failed === src) return <PictureName src={src} alt={alt} />;
  return (
    <img
      src={files(name)}
      alt={alt ?? src}
      loading="lazy"
      onError={() => {
        setFailed(src ?? null);
      }}
      className="my-2 block h-auto max-w-full rounded border border-line"
    />
  );
}
