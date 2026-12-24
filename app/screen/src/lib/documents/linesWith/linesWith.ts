import type { View } from "@/lib/documents/readView";

const bare = (text: string) => text.replace(/\s+/g, "");

type Lines = { from: number; to: number };

/** Everywhere in a page's document that holds words, however white space parts them there, by its lines from 1; the
 * footnotes that do, when none of its other lines do. The words are as the file has them, with its footnote marks
 * ([^1]), which the document as it is shown numbers anew. */
function everywhere({ body, notes }: Pick<View, "body" | "notes">, words: string): Lines[] {
  const want = bare(words.replace(/\[\^[^\]\s]+\]:?/g, ""));
  if (want === "") return [];
  let text = "";
  const at: number[] = [];
  body.split("\n").forEach((line, i) => {
    for (const letter of bare(line.replace(/<sup>\[\d+\]<\/sup>/g, "")).split("")) {
      text += letter;
      at.push(i + 1);
    }
  });
  const found: Lines[] = [];
  for (let i = text.indexOf(want); i >= 0; i = text.indexOf(want, i + 1)) {
    const from = at[i];
    const to = at[i + want.length - 1];
    if (from !== undefined && to !== undefined) found.push({ from, to });
  }
  return found.length > 0 ? found : notes.filter((n) => bare(n.text).includes(want)).map(({ line }) => ({ from: line, to: line }));
}

/** The lines that hold each of the words of one place, null for those nowhere on the page. Of words that are in several
 * places, the one nearest to the words that are in one only; the first, when there are none of those. */
export function linesWith(view: Pick<View, "body" | "notes">, words: string[]): (Lines | null)[] {
  const all = words.map((w) => everywhere(view, w));
  const sure = all.flatMap((found) => (found.length === 1 ? found : []));
  const away = (l: Lines) => Math.min(...sure.map((s) => Math.abs(s.from - l.from)));
  return all.map((found) => found.reduce<Lines | null>((best, l) => (best === null || away(l) < away(best) ? l : best), null));
}
