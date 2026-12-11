import type { Document, ListResult } from "./type";

/** Turns the body of GET api/documents into documents, or undefined when it isn't that shape. */
export function parseDocuments(body: unknown): Document[] | undefined {
  if (!isRecord(body) || !Array.isArray(body.documents)) return undefined;
  const documents: Document[] = [];
  for (const item of body.documents) {
    if (!isRecord(item)) return undefined;
    const { id, name, work, createdAt } = item;
    if (!Number.isSafeInteger(id) || typeof id !== "number" || typeof name !== "string" || typeof work !== "string" || typeof createdAt !== "string") {
      return undefined;
    }
    const created = new Date(createdAt);
    if (Number.isNaN(created.getTime())) return undefined;
    documents.push({ id, name, work, createdAt: created });
  }
  return documents;
}

/** Reads the document list from the app. A failure to reach it or to read it is returned, not thrown. */
export async function listDocuments(signal: AbortSignal): Promise<ListResult> {
  let response: Response;
  try {
    response = await fetch("api/documents", { signal });
  } catch (error) {
    if (signal.aborted) throw error;
    if (error instanceof TypeError) return { ok: false, failure: "unreachable" };
    throw error;
  }
  if (response.status === 403) return { ok: false, failure: "refused" };
  if (!response.ok) return { ok: false, failure: "server" };
  let body: unknown;
  try {
    body = await response.json();
  } catch (error) {
    if (error instanceof SyntaxError) return { ok: false, failure: "malformed" };
    throw error;
  }
  const documents = parseDocuments(body);
  return documents === undefined ? { ok: false, failure: "malformed" } : { ok: true, documents };
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}
