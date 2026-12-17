import { isRecord } from "@/lib/documents/isRecord";
import type { Document } from "./type";

/** Turns one document as the app sends it into a Document, or undefined when it isn't that shape. */
export function parseDocument(item: unknown): Document | undefined {
  if (!isRecord(item)) return undefined;
  const { id, name, file, work, folder, kept, reviewed, handed, createdAt } = item;
  if (!Number.isSafeInteger(id) || typeof id !== "number" || typeof name !== "string" || typeof file !== "string" || typeof work !== "string" || typeof folder !== "string" || typeof kept !== "boolean" || typeof reviewed !== "boolean" || typeof handed !== "boolean" || typeof createdAt !== "string") {
    return undefined;
  }
  const created = new Date(createdAt);
  if (Number.isNaN(created.getTime())) return undefined;
  return { id, name, file, work, folder, kept, reviewed, handed, createdAt: created };
}
