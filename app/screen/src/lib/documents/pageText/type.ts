import type { View } from "@/lib/documents/readView";

/** A page's document as it is written, footnotes and all, and the mark that tells it from one written since. */
export type PageText = { mark: string; text: string };

/** The page once an edit is saved. stale: the whole document was not joined anew. */
export type Saved = { view: View; stale: boolean };
