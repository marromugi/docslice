/** The lines of body, from 1, that hold words, however white space parts them there; null when none do. */
export function linesWith(body: string, words: string): { from: number; to: number } | null {
  const want = words.replace(/\s+/g, "");
  if (want === "") return null;
  let text = "";
  const at: number[] = [];
  body.split("\n").forEach((line, i) => {
    for (const letter of line.replace(/\s+/g, "").split("")) {
      text += letter;
      at.push(i + 1);
    }
  });
  const first = text.indexOf(want);
  const from = at[first];
  const to = at[first + want.length - 1];
  return from === undefined || to === undefined ? null : { from, to };
}
