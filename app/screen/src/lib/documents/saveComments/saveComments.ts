import { type Comment, parseView, type Place, type View } from "@/lib/documents/readView";
import { writeJson, type Written } from "@/lib/documents/writeJson";

/** A comment to keep: one kept before by its id, or a new one, whose id is 0. */
export type Draft = Place & Pick<Comment, "id" | "said" | "reply" | "ask">;

/** Keeps drafts as all the comments not sent of page n of the document with id, whose mark is that of the document they
 * were written beside, and returns the page as it is then. */
export async function saveComments(id: number, n: number, mark: string, drafts: Draft[]): Promise<Written<View>> {
  return writeJson(`api/documents/${String(id)}/pages/${String(n)}/comments`, "PUT", { mark, comments: drafts }, (body) => parseView(body) ?? undefined);
}
