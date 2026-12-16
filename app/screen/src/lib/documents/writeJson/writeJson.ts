import type { Written } from "./type";

/** Asks the app to change something with method at url, sending body as JSON when there is one, and turns its JSON
 * answer into a value with parse (an answer with no body, such as 204, is parsed as null). A failure to reach the
 * app, or one it answers, is returned, not thrown. */
export async function writeJson<T>(url: string, method: "POST" | "PUT" | "DELETE", body: unknown, parse: (answer: unknown) => T | undefined): Promise<Written<T>> {
  let response: Response;
  try {
    response = await fetch(url, body === undefined ? { method } : { method, headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) });
  } catch (error) {
    if (error instanceof TypeError) return { ok: false, failure: "unreachable" };
    throw error;
  }
  let text: string;
  try {
    text = await response.text();
  } catch (error) {
    // The connection broke while the answer was arriving.
    if (error instanceof TypeError) return { ok: false, failure: "unreachable" };
    throw error;
  }
  if (response.status === 403) return { ok: false, failure: "refused" };
  if (!response.ok) return { ok: false, failure: "said", message: text.trim() };
  let answer: unknown = null;
  if (text !== "") {
    try {
      answer = JSON.parse(text);
    } catch (error) {
      if (error instanceof SyntaxError) return { ok: false, failure: "malformed" };
      throw error;
    }
  }
  const value = parse(answer);
  return value === undefined ? { ok: false, failure: "malformed" } : { ok: true, value };
}
