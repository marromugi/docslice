import { useState } from "react";
import type { UsePagePicture } from "./type";

/** Whether the page's picture has loaded, for the boxes to be drawn over it. */
export function usePagePicture(): UsePagePicture {
  const [state, setState] = useState<"loading" | "loaded" | "failed">("loading");
  return {
    loaded: state === "loaded",
    failed: state === "failed",
    onLoad: () => {
      setState("loaded");
    },
    onError: () => {
      setState("failed");
    },
  };
}
