import type { Document } from "@/lib/documents/parseDocument";

/** The documents whose slicing the app queued for herdr, kept for this tab, through a reload, in sessionStorage. A
 * document is named by its id and when it was made: the app may give a deleted document's id to a new one. */
const key = "docslice.sentToHerdr";
const listeners = new Set<() => void>();

function nameOf(document: Pick<Document, "id" | "createdAt">): string {
  return `${String(document.id)}@${document.createdAt.toISOString()}`;
}

function held(): string[] {
  const text = sessionStorage.getItem(key);
  if (text === null) return [];
  const value: unknown = JSON.parse(text);
  return Array.isArray(value) ? value.filter((v): v is string => typeof v === "string") : [];
}

/** Notes that the app queued the document's slicing for herdr. */
export function rememberSentToHerdr(document: Pick<Document, "id" | "createdAt">): void {
  const names = held();
  if (names.includes(nameOf(document))) return;
  sessionStorage.setItem(key, JSON.stringify([...names, nameOf(document)]));
  for (const listener of listeners) listener();
}

/** Whether the app queued the document's slicing for herdr, as noted in this tab. */
export function wasSentToHerdr(document: Pick<Document, "id" | "createdAt">): boolean {
  return held().includes(nameOf(document));
}

/** Calls listener whenever a document is noted; returns what stops it. */
export function subscribeSentToHerdr(listener: () => void): () => void {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}
