/** Which screen a URL shows. */
export type View = { screen: "documents" } | { screen: "folder"; folder: string } | { screen: "document"; id: number; page: number } | { screen: "tidy"; id: number };

/** A URL as the screen reads it: the path every URL of this run starts with (`/<token>/`), and the view under it. */
export type Route = { root: string; view: View };
