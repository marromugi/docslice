import { getJson, type Read } from "@/lib/documents/getJson";
import { isRecord } from "@/lib/documents/isRecord";
import { parseView } from "@/lib/documents/readView";
import { writeJson, type Written } from "@/lib/documents/writeJson";
import type { PageText, Saved } from "./type";

const urlOf = (id: number, n: number) => `api/documents/${String(id)}/pages/${String(n)}/text`;

/** Reads the text of page n of the document with id. */
export function readPageText(id: number, n: number, signal: AbortSignal): Promise<Read<PageText>> {
  return getJson(urlOf(id, n), signal, (body) => (isRecord(body) && typeof body.mark === "string" && typeof body.text === "string" ? { mark: body.mark, text: body.text } : undefined));
}

/** Puts text in place of the document of page n of the document with id, mark being that of the one it was edited from. */
export function savePageText(id: number, n: number, { mark, text }: PageText): Promise<Written<Saved>> {
  return writeJson(urlOf(id, n), "PUT", { mark, text }, (body) => {
    const view = parseView(body);
    return view !== undefined && isRecord(body) && typeof body.stale === "boolean" ? { view, stale: body.stale } : undefined;
  });
}
