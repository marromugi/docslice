/** The URL of page n's picture, without areas drawn on it, relative so it stays under the page's token. */
export function pictureUrl(id: number, n: number): string {
  return `api/documents/${String(id)}/pages/${String(n)}/picture`;
}
