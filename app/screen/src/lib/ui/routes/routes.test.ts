import { describe, expect, it } from "vitest";
import { parseRoute, pathOf } from "./routes";

const root = "/TOKEN/";

describe("parseRoute", () => {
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
});
