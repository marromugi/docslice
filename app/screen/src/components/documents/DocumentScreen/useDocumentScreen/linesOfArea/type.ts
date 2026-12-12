import type { Lines } from "@/lib/documents/readPage";

/** What page.md holds of the selected area. */
export type AreaLines =
  | { state: "none" }
  | { state: "lines"; area: number; lines: Lines }
  /** The page was built before build kept each area's lines; said whether an area is selected or not. */
  | { state: "notKept" }
  /** Nothing in page.md was written from the area. */
  | { state: "notWritten"; area: number };
