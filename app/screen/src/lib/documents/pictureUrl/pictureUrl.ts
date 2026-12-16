/** The URL of page n's picture, relative so it stays under the page's token. */
export function pictureUrl(id: number, n: number): string {
  return `api/documents/${String(id)}/pages/${String(n)}/picture`;
}

/** The URL of a file in page n's folder that its document links to by path, such as images/p1_1.png. */
export function pageFileUrl(id: number, n: number, path: string): string {
  return `api/documents/${String(id)}/pages/${String(n)}/files/${path.split("/").map(encodeURIComponent).join("/")}`;
}
