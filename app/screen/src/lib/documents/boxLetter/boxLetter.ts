/** The letter `docslice answer` names the box at index (from 0) of a page's areas reply by: A to Z, then AA to AZ. A
 * reply holds at most 52 boxes. */
export function boxLetter(index: number): string {
  const letter = (i: number) => String.fromCharCode(65 + i);
  return index < 26 ? letter(index) : `A${letter(index - 26)}`;
}
