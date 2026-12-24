import type { Route, View } from "./type";

/** Reads text as a whole number from 1, or undefined when it is anything else. */
function counting(text: string | null | undefined): number | undefined {
  if (text === null || text === undefined || !/^[1-9][0-9]*$/.test(text)) return undefined;
  const n = Number(text);
  return Number.isSafeInteger(n) ? n : undefined;
}

/** Reads the view a URL's path and query name. The path's first segment is the run's token; `documents/<id>` under
 * it is a document, at the page its `page` query names, or page 1 when that is not a whole number from 1; `folder` is
 * the folder its `name` query names, when that is not empty; `tidy/<id>` is what one tidying proposes. Any other path is the document list. */
export function parseRoute(pathname: string, search: string): Route {
  const segments = pathname.split("/").filter((segment) => segment !== "");
  const [token, ...rest] = segments;
  const root = token === undefined ? "/" : `/${token}/`;
  if (rest.length === 2 && rest[0] === "documents") {
    const id = counting(rest[1]);
    if (id !== undefined) return { root, view: { screen: "document", id, page: counting(new URLSearchParams(search).get("page")) ?? 1 } };
  }
  if (rest.length === 2 && rest[0] === "tidy") {
    const id = counting(rest[1]);
    if (id !== undefined) return { root, view: { screen: "tidy", id } };
  }
  if (rest.length === 1 && rest[0] === "folder") {
    const folder = new URLSearchParams(search).get("name");
    if (folder !== null && folder !== "") return { root, view: { screen: "folder", folder } };
  }
  return { root, view: { screen: "documents" } };
}

/** The path, query included, that shows view under root. */
export function pathOf(root: string, view: View): string {
  switch (view.screen) {
    case "documents":
      return root;
    case "folder":
      return `${root}folder?${new URLSearchParams({ name: view.folder }).toString()}`;
    case "document":
      return `${root}documents/${String(view.id)}?page=${String(view.page)}`;
    case "tidy":
      return `${root}tidy/${String(view.id)}`;
    default: {
      const unknown: never = view;
      throw new Error(`no path for view ${JSON.stringify(unknown)}`);
    }
  }
}
