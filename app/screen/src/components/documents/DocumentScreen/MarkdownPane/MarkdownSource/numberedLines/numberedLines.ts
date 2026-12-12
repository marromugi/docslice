import type { Lines } from "@/lib/documents/readPage";

/** One line of page.md: its number from 1, its text, whether it is marked, and whether it is the first marked. */
export type NumberedLine = { n: number; text: string; marked: boolean; first: boolean };

/** Splits markdown into its lines, numbered from 1, marking those from lines[0] to lines[1]. The empty line after a
 * final newline is not a line. */
export function numberedLines(markdown: string, lines: Lines | null): NumberedLine[] {
  const texts = markdown.split("\n");
  if (texts.at(-1) === "") texts.pop();
  return texts.map((text, i) => {
    const n = i + 1;
    const marked = lines !== null && n >= lines[0] && n <= lines[1];
    return { n, text, marked, first: marked && n === lines[0] };
  });
}
