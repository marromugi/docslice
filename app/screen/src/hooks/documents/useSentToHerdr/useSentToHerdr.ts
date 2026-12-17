import { useSyncExternalStore } from "react";
import type { Document } from "@/lib/documents/parseDocument";
import { subscribeSentToHerdr, wasSentToHerdr } from "@/lib/documents/sentToHerdr";

/** Whether the app queued the document's slicing for herdr when it was uploaded in this tab. */
export function useSentToHerdr(document: Pick<Document, "id" | "createdAt">): boolean {
  return useSyncExternalStore(subscribeSentToHerdr, () => wasSentToHerdr(document));
}
