import { getJson, type Read } from "@/lib/documents/getJson";
import { isRecord } from "@/lib/documents/isRecord";
import { isWholeNumber } from "@/lib/documents/isWholeNumber";
import { parseDocument } from "@/lib/documents/parseDocument";
import { parseList } from "@/lib/documents/parseList";
import { parseView, type View } from "@/lib/documents/readView";
import { type Written, writeJson } from "@/lib/documents/writeJson";
import type { Tidy, TidyAnswer, TidyModel, TidyPage, TidyPlace, TidyState } from "./type";

const states: readonly unknown[] = ["writing", "review", "redoing", "finished", "dropped"] satisfies TidyState[];
const isState = (value: unknown): value is TidyState => states.includes(value);
const isAnswer = (value: unknown): value is TidyAnswer["answer"] => value === "keep" || value === "back" || value === "change";
const isResult = (value: unknown): value is TidyPage["result"] => value === "" || value === "made" || value === "undone";
const isModel = (value: unknown): value is TidyModel => value === "haiku" || value === "sonnet";
const text = (value: unknown) => (typeof value === "string" ? value : undefined);

function parsePlace(item: unknown): TidyPlace | undefined {
  if (!isRecord(item)) return undefined;
  const { document, page } = item;
  const words = parseList(item.words, text);
  return isWholeNumber(document, 1) && isWholeNumber(page, 1) && words !== undefined ? { document, page, words } : undefined;
}

function parseLook(item: unknown): TidyPage["look"][number] | undefined {
  if (!isRecord(item)) return undefined;
  const words = parseList(item.words, text);
  return words !== undefined && typeof item.said === "string" ? { words, said: item.said } : undefined;
}

function parseAnswer(item: unknown): TidyAnswer | undefined {
  if (!isRecord(item)) return undefined;
  const { n, answer, said } = item;
  return isWholeNumber(n, 1) && isAnswer(answer) && typeof said === "string" ? { n, answer, said } : undefined;
}

function parsePage(item: unknown): TidyPage | undefined {
  if (!isRecord(item)) return undefined;
  const { n, document, page, what, result, said } = item;
  const look = parseList(item.look, parseLook);
  const compared = parseList(item.compared, text);
  const answer = item.answer === null ? null : parseAnswer(item.answer);
  if (!isWholeNumber(n, 1) || !isWholeNumber(document, 1) || !isWholeNumber(page, 1) || typeof what !== "string" || typeof said !== "string") return undefined;
  if (!isResult(result) || look === undefined || compared === undefined || answer === undefined) return undefined;
  return { n, document, page, what, look, compared, answer, result, said };
}

/** Turns a tidying as the app sends it into one, or undefined when it isn't that shape. */
export function parseTidy(item: unknown): Tidy | undefined {
  if (!isRecord(item)) return undefined;
  const { id, folder, wish, model, state, startedAt } = item;
  const documents = parseList(item.documents, parseDocument);
  const pages = parseList(item.pages, parsePage);
  const noticed = parseList(item.noticed, (n) => {
    const place = parsePlace(n);
    return place !== undefined && isRecord(n) && typeof n.said === "string" ? { ...place, said: n.said } : undefined;
  });
  if (!isWholeNumber(id, 1) || typeof folder !== "string" || typeof wish !== "string" || !isModel(model) || !isState(state) || typeof startedAt !== "string") return undefined;
  const started = new Date(startedAt);
  if (Number.isNaN(started.getTime()) || documents === undefined || pages === undefined || noticed === undefined) return undefined;
  return { id, folder, wish, model, state, startedAt: started, documents, pages, noticed };
}

const one = (body: unknown) => (isRecord(body) ? parseTidy(body.tidy) : undefined);

/** Every tidying but those given up, the one started last first. */
export function listTidies(signal: AbortSignal): Promise<Read<Tidy[]>> {
  return getJson("api/tidies", signal, (body) => (isRecord(body) ? parseList(body.tidies, parseTidy) : undefined));
}

export function readTidy(id: number, signal: AbortSignal): Promise<Read<Tidy>> {
  return getJson(`api/tidies/${String(id)}`, signal, one);
}

/** Starts tidying the documents of a folder, or one document, in a pane of herdr. When herdr takes no work nothing
 * is started, and the value is the line to paste into Claude Code. */
export function startTidy(of: { folder: string } | { document: number }, wish: string, model: TidyModel): Promise<Written<Tidy | { command: string }>> {
  return writeJson("api/tidies", "POST", { ...of, wish, model }, (body) => (isRecord(body) && body.tidy === null && typeof body.command === "string" ? { command: body.command } : one(body)));
}

/** Sends what the person decided on every page. */
export function answerTidy(id: number, answers: TidyAnswer[]): Promise<Written<Tidy>> {
  return writeJson(`api/tidies/${String(id)}/answers`, "POST", { answers }, one);
}

/** Gives a tidying up. */
export function dropTidy(id: number): Promise<Written<Tidy>> {
  return writeJson(`api/tidies/${String(id)}/drop`, "POST", undefined, one);
}

/** Reads page n of the document as it was before the tidying. */
export function readBefore(tidy: number, document: number, n: number, signal: AbortSignal): Promise<Read<View>> {
  return getJson(`api/documents/${String(document)}/pages/${String(n)}/before/${String(tidy)}`, signal, parseView);
}
