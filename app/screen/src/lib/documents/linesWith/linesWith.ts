import type { View } from "@/lib/documents/readView";

const bare = (text: string) => text.replace(/\s+/g, "");

/** The lines of a page's document, from 1, that hold words, however white space parts them there; the line of the
 * footnote that does, when none of its other lines do; null when nothing does. The words are as the file has them, with
 * its footnote marks ([^1]), which the document as it is shown numbers anew. */
export function linesWith({ body, notes }: Pick<View, "body" | "notes">, words: string): { from: number; to: number } | null {
  const want = bare(words.replace(/\[\^[^\]\s]+\]:?/g, ""));
  if (want === "") return null;
  let text = "";
  const at: number[] = [];
  body.split("\n").forEach((line, i) => {
    for (const letter of bare(line.replace(/<sup>\[\d+\]<\/sup>/g, "")).split("")) {
      text += letter;
      at.push(i + 1);
    }
  });
  const first = text.indexOf(want);
  const from = at[first];
  const to = at[first + want.length - 1];
  if (from !== undefined && to !== undefined) return { from, to };
  const note = notes.find((n) => bare(n.text).includes(want));
  return note === undefined ? null : { from: note.line, to: note.line };
}
