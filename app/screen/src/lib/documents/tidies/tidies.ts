import { getJson, type Read } from "@/lib/documents/getJson";
import { isRecord } from "@/lib/documents/isRecord";
import { isWholeNumber } from "@/lib/documents/isWholeNumber";
import { parseDocument } from "@/lib/documents/parseDocument";
import { parseList } from "@/lib/documents/parseList";
import { type Written, writeJson } from "@/lib/documents/writeJson";
import type { Own, Proposal, Tidy, TidyAnswer, TidyOption, TidyPlace, TidyState } from "./type";

const states: readonly unknown[] = ["looking", "proposed", "making", "finished", "dropped"] satisfies TidyState[];
const isState = (value: unknown): value is TidyState => states.includes(value);
const isAnswer = (value: unknown): value is TidyAnswer["answer"] => value === "make" || value === "skip" || value === "change";
const isResult = (value: unknown): value is Proposal["result"] => value === "" || value === "made" || value === "undone";
const text = (value: unknown) => (typeof value === "string" ? value : undefined);

function parsePlace(item: unknown): TidyPlace | undefined {
  if (!isRecord(item)) return undefined;
  const { document, page } = item;
  const words = parseList(item.words, text);
  return isWholeNumber(document, 1) && isWholeNumber(page, 1) && words !== undefined ? { document, page, words } : undefined;
}

function parseOption(item: unknown): TidyOption | undefined {
  if (!isRecord(item)) return undefined;
  const { name, note, example } = item;
  return typeof name === "string" && typeof note === "string" && typeof example === "string" ? { name, note, example } : undefined;
}

function parseAnswer(item: unknown): TidyAnswer | undefined {
  if (!isRecord(item)) return undefined;
  const { n, answer, option, said } = item;
  const except = item.except === null ? [] : parseList(item.except, (i) => (isWholeNumber(i, 1) ? i : undefined));
  return isWholeNumber(n, 1) && isAnswer(answer) && isWholeNumber(option, 0) && typeof said === "string" && except !== undefined ? { n, answer, option, except, said } : undefined;
}

function parseProposal(item: unknown): Proposal | undefined {
  if (!isRecord(item)) return undefined;
  const { n, what, why, note, example, own, result, said } = item;
  const options = parseList(item.options, parseOption);
  const places = parseList(item.places, parsePlace);
  const answer = item.answer === null ? null : parseAnswer(item.answer);
  if (!isWholeNumber(n, 1) || typeof what !== "string" || typeof why !== "string" || typeof note !== "string" || typeof example !== "string") return undefined;
  if (typeof own !== "boolean" || !isResult(result) || typeof said !== "string" || options === undefined || places === undefined || answer === undefined) return undefined;
  return { n, what, why, note, example, options, places, own, answer, result, said };
}

/** Turns a tidying as the app sends it into one, or undefined when it isn't that shape. */
export function parseTidy(item: unknown): Tidy | undefined {
  if (!isRecord(item)) return undefined;
  const { id, folder, wish, state, startedAt } = item;
  const documents = parseList(item.documents, parseDocument);
  const proposals = parseList(item.proposals, parseProposal);
  const noticed = parseList(item.noticed, (n) => {
    const place = parsePlace(n);
    return place !== undefined && isRecord(n) && typeof n.said === "string" ? { ...place, said: n.said } : undefined;
  });
  if (!isWholeNumber(id, 1) || typeof folder !== "string" || typeof wish !== "string" || !isState(state) || typeof startedAt !== "string") return undefined;
  const started = new Date(startedAt);
  if (Number.isNaN(started.getTime()) || documents === undefined || proposals === undefined || noticed === undefined) return undefined;
  return { id, folder, wish, state, startedAt: started, documents, proposals, noticed };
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
export function startTidy(of: { folder: string } | { document: number }, wish: string): Promise<Written<Tidy | { command: string }>> {
  return writeJson("api/tidies", "POST", { ...of, wish }, (body) => (isRecord(body) && body.tidy === null && typeof body.command === "string" ? { command: body.command } : one(body)));
}

/** Sends what the person decided on every proposal, and what they ask for besides. */
export function answerTidy(id: number, answers: TidyAnswer[], own: Own[]): Promise<Written<Tidy>> {
  return writeJson(`api/tidies/${String(id)}/answers`, "POST", { answers, own }, one);
}

/** Gives a tidying up. */
export function dropTidy(id: number): Promise<Written<Tidy>> {
  return writeJson(`api/tidies/${String(id)}/drop`, "POST", undefined, one);
}
