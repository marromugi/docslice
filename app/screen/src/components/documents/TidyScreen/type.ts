export type TidyScreenProps = { id: number };

/** What is looked at: changed page n, or the thing noticed at index n; and of a page, which of its places to look at. */
export type Looked = { of: "page" | "noticed"; n: number; look: number | null };
