/** The URL of page n's picture, without areas drawn on it, relative so it stays under the page's token. */
export function pictureUrl(id: number, n: number): string {
  return `api/documents/${String(id)}/pages/${String(n)}/picture`;
}

/** The URL of a picture in page n's folder that page.md links to by its file name, such as area_2.png. */
export function pageFileUrl(id: number, n: number, name: string): string {
  return `api/documents/${String(id)}/pages/${String(n)}/files/${encodeURIComponent(name)}`;
}
