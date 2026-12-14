import type { Read } from "./type";

/** GETs url from the app and turns its JSON body into a value with parse, which returns undefined for a body not of
 * that shape. A failure to reach the app or to read its answer is returned, not thrown; once signal is aborted, it
 * throws. */
export async function getJson<T>(url: string, signal: AbortSignal, parse: (body: unknown) => T | undefined): Promise<Read<T>> {
  let response: Response;
  try {
    response = await fetch(url, { signal });
  } catch (error) {
    if (signal.aborted) throw error;
    if (error instanceof TypeError) return { ok: false, failure: "unreachable" };
    throw error;
  }
  if (response.status === 403) return { ok: false, failure: "refused" };
  if (response.status === 404) return { ok: false, failure: "missing" };
  if (!response.ok) return { ok: false, failure: "server" };
  let body: unknown;
  try {
    body = await response.json();
  } catch (error) {
    if (signal.aborted) throw error;
    if (error instanceof SyntaxError) return { ok: false, failure: "malformed" };
    // The connection broke while the body was arriving.
    if (error instanceof TypeError) return { ok: false, failure: "unreachable" };
    throw error;
  }
  const value = parse(body);
  return value === undefined ? { ok: false, failure: "malformed" } : { ok: true, value };
}
