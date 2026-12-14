/** The most boxes a page's areas reply holds: the CLI letters them A to AZ, and the app refuses more. */
export const maxBoxes = 52;

/** The letter `docslice answer` names the box at index (from 0, below maxBoxes) of a page's areas reply by: A to Z,
 * then AA to AZ. */
export function boxLetter(index: number): string {
  const letter = (i: number) => String.fromCharCode(65 + i);
  return index < 26 ? letter(index) : `A${letter(index - 26)}`;
}
