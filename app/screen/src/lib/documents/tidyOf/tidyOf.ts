import type { Tidy } from "@/lib/documents/tidies";

/** The last tidying started for folder; tidies has the one started last first. */
export function tidyOfFolder(tidies: Tidy[], folder: string): Tidy | undefined {
  return tidies.find((t) => t.folder === folder);
}

/** The names of the documents among ids whose proposals are being made or wait for an answer: another tidying of them
 * drops those. */
export function waitingIn(tidies: Tidy[], ids: number[]): string[] {
  const names = tidies.filter((t) => t.state === "looking" || t.state === "proposed").flatMap((t) => t.documents.filter((d) => ids.includes(d.id)).map((d) => d.name));
  return [...new Set(names)];
}

/** The last tidying the document with id is in, whether of its folder or of it alone. */
export function tidyOfDocument(tidies: Tidy[], id: number): Tidy | undefined {
  return tidies.find((t) => t.documents.some((d) => d.id === id));
}
