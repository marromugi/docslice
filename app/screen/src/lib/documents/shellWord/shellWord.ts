/** Quotes a word the way a shell would read it back, leaving one that needs no quoting as it is. */
export function shellWord(word: string): string {
  if (/^[\w./-]+$/.test(word)) return word;
  return `'${word.replaceAll("'", `'\\''`)}'`;
}
