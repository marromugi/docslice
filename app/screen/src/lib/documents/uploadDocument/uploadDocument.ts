import { parseDocument } from "@/lib/documents/parseDocument";
import { isRecord } from "@/lib/documents/isRecord";
import type { UploadFailure, UploadResult } from "./type";

const failureOf: Partial<Record<number, UploadFailure>> = {
  403: "refused",
  413: "too-large",
  415: "unsupported",
};

/** Sends file to the app to add as a document in folder, empty for none. A failure to reach the app or one it answers is returned, not thrown. */
export async function uploadDocument(file: File, folder: string): Promise<UploadResult> {
  const body = new FormData();
  // The app reads these up to the file. The name goes in a text part: browsers percent-encode '"', CR and LF in a part's filename.
  body.append("folder", folder);
  body.append("name", file.name);
  body.append("file", file);
  let response: Response;
  try {
    response = await fetch("api/documents", { method: "POST", body });
  } catch (error) {
    if (error instanceof TypeError) return { ok: false, failure: "unreachable" };
    throw error;
  }
  if (response.status === 400) {
    throw new Error(`the app refused the upload's form as malformed: ${await response.text()}`);
  }
  if (response.status !== 200 && response.status !== 201) {
    return { ok: false, failure: failureOf[response.status] ?? "server" };
  }
  let answer: unknown;
  try {
    answer = await response.json();
  } catch (error) {
    if (error instanceof SyntaxError) return { ok: false, failure: "malformed" };
    throw error;
  }
  const document = isRecord(answer) ? parseDocument(answer.document) : undefined;
  if (document === undefined || !isRecord(answer) || typeof answer.queued !== "boolean") return { ok: false, failure: "malformed" };
  return { ok: true, document, created: response.status === 201, queued: answer.queued };
}
