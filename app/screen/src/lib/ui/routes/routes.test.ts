import { describe, expect, it } from "vitest";
import { parseRoute, pathOf } from "./routes";

const root = "/TOKEN/";

describe("parseRoute", () => {
  it("reads one tidying, and writes the path back", () => {
    expect(parseRoute("/TOKEN/tidy/3", "")).toEqual({ root, view: { screen: "tidy", id: 3 } });
    expect(parseRoute("/TOKEN/tidy/x", "")).toEqual({ root, view: { screen: "documents" } });
    expect(pathOf(root, { screen: "tidy", id: 3 })).toBe("/TOKEN/tidy/3");
  });

  it("reads the token's root as the document list", () => {
    expect(parseRoute("/TOKEN/", "")).toEqual({ root, view: { screen: "documents" } });
    expect(parseRoute("/TOKEN", "")).toEqual({ root, view: { screen: "documents" } });
  });

  it("reads a document at the page its query names", () => {
    expect(parseRoute("/TOKEN/documents/12", "?page=3")).toEqual({ root, view: { screen: "document", id: 12, page: 3 } });
  });

  it.each(["", "?page=0", "?page=-1", "?page=1.5", "?page=x", "?page=01", "?page=99999999999999999999"])("reads page 1 from %j", (search) => {
    expect(parseRoute("/TOKEN/documents/12", search).view).toEqual({ screen: "document", id: 12, page: 1 });
  });

  it("reads a folder from its name query", () => {
    expect(parseRoute("/TOKEN/folder", "?name=%E8%A6%8B%E7%A9%8D+2026%2F12")).toEqual({ root, view: { screen: "folder", folder: "見積 2026/12" } });
  });

  it.each(["", "?name=", "?other=x"])("reads a folder with no name in %j as the document list", (search) => {
    expect(parseRoute("/TOKEN/folder", search)).toEqual({ root, view: { screen: "documents" } });
  });

  it.each(["/TOKEN/folder/x", "/TOKEN/folders"])("reads %s as the document list whatever its name query", (pathname) => {
    expect(parseRoute(pathname, "?name=x")).toEqual({ root, view: { screen: "documents" } });
  });

  it.each(["/TOKEN/documents", "/TOKEN/documents/0", "/TOKEN/documents/x", "/TOKEN/documents/1/2", "/TOKEN/other/1", "/TOKEN/x"])(
    "reads %s as the document list",
    (pathname) => {
      expect(parseRoute(pathname, "?page=2")).toEqual({ root, view: { screen: "documents" } });
    },
  );
});

describe("pathOf", () => {
  it("makes the paths parseRoute reads back", () => {
    expect(pathOf(root, { screen: "documents" })).toBe("/TOKEN/");
    expect(pathOf(root, { screen: "document", id: 12, page: 3 })).toBe("/TOKEN/documents/12?page=3");
    const [path, search] = pathOf(root, { screen: "document", id: 12, page: 3 }).split("?");
    expect(parseRoute(path ?? "", `?${search ?? ""}`)).toEqual({ root, view: { screen: "document", id: 12, page: 3 } });
  });

  it.each(["見積", "a/b", "..", "100% & ?x=1#y"])("makes a folder's path that parseRoute reads back, for %j", (folder) => {
    const url = new URL(pathOf(root, { screen: "folder", folder }), "http://127.0.0.1");
    expect(url.pathname).toBe("/TOKEN/folder");
    expect(parseRoute(url.pathname, url.search)).toEqual({ root, view: { screen: "folder", folder } });
  });
});
