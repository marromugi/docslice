import { useState } from "react";
import { usePageFile } from "../pageFiles";
import type { PreviewPictureProps } from "./type";

/** A picture a document links to: one in the page's folder is shown; one elsewhere, or one that fails to load, by its
 * name. */
export function PreviewPicture({ src, alt }: PreviewPictureProps) {
  const url = usePageFile(typeof src === "string" ? src : undefined);
  const [failed, setFailed] = useState<string | null>(null);
  if (url === null || failed === url) return <span className="text-muted">[Picture: {alt === undefined || alt === "" ? src : alt}]</span>;
  return (
    <img
      src={url}
      alt={alt ?? ""}
      loading="lazy"
      onError={() => {
        setFailed(url);
      }}
      className="block h-auto max-w-full"
    />
  );
}
