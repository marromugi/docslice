// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { afterAll, afterEach, beforeAll, expect, it, vi } from "vitest";
import { App } from "@/App";

/** The table's rows of documents, leaving out its header. */
const documentRows = () => screen.getAllByRole("row").filter((r) => r.querySelector("td") !== null);

// jsdom has no modal dialogs: these open and close one as a browser does, by its open attribute.
beforeAll(() => {
  HTMLDialogElement.prototype.showModal = function (this: HTMLDialogElement) {
    this.open = true;
  };
  HTMLDialogElement.prototype.close = function (this: HTMLDialogElement) {
    this.open = false;
  };
});

afterAll(() => {
  Reflect.deleteProperty(HTMLDialogElement.prototype, "showModal");
  Reflect.deleteProperty(HTMLDialogElement.prototype, "close");
});

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  window.history.replaceState(null, "", "/");
});

function open(url: string) {
  window.history.replaceState(null, "", url);
  render(<App />);
}

const here = () => window.location.pathname + decodeURIComponent(window.location.search).replaceAll("+", " ");

const notStarted = JSON.stringify({ state: "none", running: 0, done: 0, failed: 0, skippedLines: 0, runs: [] });

type Doc = { id: number; name: string; folder: string };

const listed = (docs: Doc[]) =>
  JSON.stringify({ documents: docs.map((d) => ({ ...d, file: `/d/${d.name}`, work: `/w/${String(d.id)}`, kept: true, reviewed: false, handed: false, createdAt: "2026-12-15T08:00:00Z" })) });

/** Serves the list from docs, and the folder routes by changing docs as the app would; answers what writes says
 * instead when it gives a response for the url. */
function serve(docs: Doc[], writes: (url: string, init?: RequestInit) => Response | undefined = () => undefined) {
  const fetch = vi.fn((url: string, init?: RequestInit) => {
    const written = writes(url, init);
    if (written !== undefined) return Promise.resolve(written);
    const body = typeof init?.body === "string" ? (JSON.parse(init.body) as Record<string, string>) : {};
    const filed = /^api\/documents\/(\d+)\/folder$/.exec(url);
    if (filed !== null) {
      const doc = docs.find((d) => d.id === Number(filed[1]));
      if (doc !== undefined) doc.folder = body.folder ?? "";
      return Promise.resolve(new Response(listed(doc === undefined ? [] : [doc]).replace('"documents":[', '"document":').replace(/]}$/, "}")));
    }
    if (url === "api/folders/rename") {
      let moved = 0;
      for (const d of docs) {
        if (d.folder === body.from) {
          d.folder = body.to ?? "";
          moved++;
        }
      }
      return Promise.resolve(new Response(JSON.stringify({ moved })));
    }
    const deleted = /^api\/documents\/(\d+)$/.exec(url);
    if (deleted !== null && init?.method === "DELETE") {
      docs.splice(docs.findIndex((d) => d.id === Number(deleted[1])), 1);
      return Promise.resolve(new Response(null, { status: 204 }));
    }
    if (url === "api/documents" && init?.method === "POST") {
      const folder = init.body instanceof FormData ? init.body.get("folder") : undefined;
      const added = { id: Math.max(0, ...docs.map((d) => d.id)) + 1, name: "new.xlsx", folder: typeof folder === "string" ? folder : "" };
      docs.unshift(added);
      return Promise.resolve(new Response(listed([added]).replace('"documents":[', '"document":').replace(/]}$/, ",\"queued\":false}"), { status: 201 }));
    }
    if (url === "api/documents") return Promise.resolve(new Response(listed(docs)));
    return Promise.resolve(new Response(notStarted));
  });
  vi.stubGlobal("fetch", fetch);
  return fetch;
}

it("shows the documents alone, with no headings, while nothing is filed", async () => {
  serve([
    { id: 2, name: "b.xlsx", folder: "" },
    { id: 1, name: "a.xlsx", folder: "" },
  ]);
  open("/TOKEN/");
  await screen.findByText("b.xlsx");
  expect(screen.queryByRole("heading", { level: 2 })).toBeNull();
  expect(screen.queryByRole("list", { name: "Folders" })).toBeNull();
  expect(screen.getAllByRole("combobox", { name: "Folder" }).map((s) => (s as HTMLSelectElement).value)).toEqual(["", ""]);
});

it("shows the folders in name order with their counts, then the documents in none", async () => {
  serve([
    { id: 4, name: "d.pptx", folder: "" },
    { id: 3, name: "c.xlsx", folder: "請求" },
    { id: 2, name: "b.xlsx", folder: "見積" },
    { id: 1, name: "a.xlsx", folder: "請求" },
  ]);
  open("/TOKEN/");
  await screen.findByText("d.pptx");
  expect(screen.getAllByRole("heading", { level: 2 }).map((h) => h.textContent)).toEqual(["Folders", "Not in a folder"]);
  expect(within(screen.getByRole("list", { name: "Folders" })).getAllByRole("link").map((a) => [a.textContent, a.getAttribute("href")])).toEqual([
    ["見積1", "/TOKEN/folder?name=%E8%A6%8B%E7%A9%8D"],
    ["請求2", "/TOKEN/folder?name=%E8%AB%8B%E6%B1%82"],
  ]);
  expect(documentRows().map((r) => within(r).getAllByRole("link")[0]?.textContent)).toEqual(["d.pptx"]);
  expect(within(screen.getByRole("combobox", { name: "Folder" })).getAllByRole("option").map((o) => o.textContent)).toEqual([
    "No folder",
    "見積",
    "請求",
    "New folder…",
  ]);
});

it("shows only the folders when every document is filed", async () => {
  serve([{ id: 1, name: "a.xlsx", folder: "x" }]);
  open("/TOKEN/");
  await screen.findByRole("list", { name: "Folders" });
  expect(screen.getAllByRole("heading", { level: 2 }).map((h) => h.textContent)).toEqual(["Folders"]);
  expect(screen.queryByRole("table")).toBeNull();
  expect(screen.queryByText("No documents yet.")).toBeNull();
});

it("opens a folder on its own page, and goes back up the breadcrumbs", async () => {
  serve([
    { id: 3, name: "c.xlsx", folder: "請求" },
    { id: 2, name: "b.xlsx", folder: "" },
    { id: 1, name: "a.xlsx", folder: "請求" },
  ]);
  open("/TOKEN/");
  fireEvent.click(await screen.findByRole("link", { name: /請求/ }));
  expect(here()).toBe("/TOKEN/folder?name=請求");
  const trail = screen.getByRole("navigation", { name: "Breadcrumb" });
  expect(within(trail).getByRole("heading", { level: 1 }).textContent).toBe("請求");
  expect(await screen.findByText("c.xlsx")).toBeDefined();
  expect(documentRows().map((r) => within(r).getAllByRole("link")[0]?.textContent)).toEqual(["c.xlsx", "a.xlsx"]);
  expect(screen.queryByText("b.xlsx")).toBeNull();

  fireEvent.click(within(trail).getByRole("link", { name: "Documents" }));
  expect(here()).toBe("/TOKEN/");
  expect(await screen.findByText("b.xlsx")).toBeDefined();
});

it("moves a document out of the folder it is in", async () => {
  const fetch = serve([
    { id: 2, name: "b.xlsx", folder: "見積" },
    { id: 1, name: "a.xlsx", folder: "見積" },
  ]);
  open("/TOKEN/folder?name=%E8%A6%8B%E7%A9%8D");
  await screen.findByText("a.xlsx");
  fireEvent.change(screen.getAllByRole("combobox", { name: "Folder" })[1] as HTMLElement, { target: { value: "" } });
  await vi.waitFor(() => {
    expect(screen.queryByText("a.xlsx")).toBeNull();
  });
  expect(screen.getByText("b.xlsx")).toBeDefined();
  expect(fetch).toHaveBeenCalledWith("api/documents/1/folder", expect.objectContaining({ method: "POST", body: '{"folder":""}' }));
});

it("moves a document to a new folder named on the spot, and lets the naming be cancelled", async () => {
  serve([{ id: 1, name: "a.xlsx", folder: "" }]);
  open("/TOKEN/");
  await screen.findByText("a.xlsx");
  fireEvent.change(screen.getByRole("combobox", { name: "Folder" }), { target: { value: "\u0000new" } });
  fireEvent.click(screen.getByRole("button", { name: "Cancel" }));
  expect(screen.getByRole("combobox", { name: "Folder" })).toBeDefined();

  fireEvent.change(screen.getByRole("combobox", { name: "Folder" }), { target: { value: "\u0000new" } });
  const field = screen.getByRole("textbox", { name: "New folder name" });
  const save = screen.getByRole("button", { name: "Save" });
  fireEvent.change(field, { target: { value: "   " } });
  expect((save as HTMLButtonElement).disabled).toBe(true);
  fireEvent.change(field, { target: { value: "  議事録 " } });
  fireEvent.click(save);
  expect(await screen.findByRole("link", { name: /議事録/ })).toBeDefined();
  expect(screen.queryByText("a.xlsx")).toBeNull();
});

it("files a document added on a folder's page in that folder", async () => {
  const fetch = serve([{ id: 1, name: "a.xlsx", folder: "見積" }]);
  open("/TOKEN/folder?name=%E8%A6%8B%E7%A9%8D");
  await screen.findByText("a.xlsx");
  fireEvent.change(screen.getByLabelText("choose one"), { target: { files: [new File(["PK"], "new.xlsx")] } });
  expect(await screen.findByRole("link", { name: "new.xlsx" })).toBeDefined();
  expect(fetch.mock.calls.map(([url]) => url)).not.toContain("api/documents/2/folder");
});

it("says a file wasn't added when the folder holds one of its name", async () => {
  serve([{ id: 1, name: "a.xlsx", folder: "x" }], (url, init) =>
    url === "api/documents" && init?.method === "POST"
      ? new Response(listed([{ id: 1, name: "a.xlsx", folder: "x" }]).replace('"documents":[', '"document":').replace(/]}$/, ",\"queued\":false}"))
      : undefined,
  );
  open("/TOKEN/folder?name=x");
  await screen.findByText("a.xlsx");
  fireEvent.change(screen.getByLabelText("choose one"), { target: { files: [new File(["PK"], "a.xlsx")] } });
  expect(await screen.findByText("a.xlsx wasn't added: a file of that name is already here.")).toBeDefined();
});

it("takes a deleted document off the list, at the top and in a folder", async () => {
  serve([
    { id: 3, name: "c.xlsx", folder: "x" },
    { id: 2, name: "b.xlsx", folder: "" },
    { id: 1, name: "a.xlsx", folder: "" },
  ]);
  open("/TOKEN/");
  await screen.findByText("a.xlsx");
  fireEvent.click(screen.getByRole("button", { name: "Delete a.xlsx" }));
  fireEvent.click(within(screen.getByRole("dialog", { name: "Delete a.xlsx?" })).getByRole("button", { name: "Delete" }));
  await vi.waitFor(() => {
    expect(screen.queryByText("a.xlsx")).toBeNull();
  });
  expect(screen.getByText("b.xlsx")).toBeDefined();

  cleanup();
  open("/TOKEN/folder?name=x");
  fireEvent.click(await screen.findByRole("button", { name: "Delete c.xlsx" }));
  fireEvent.click(within(screen.getByRole("dialog", { name: "Delete c.xlsx?" })).getByRole("button", { name: "Delete" }));
  expect(await screen.findByText("No documents in this folder.")).toBeDefined();
});

it("renames a folder from its page and moves to the new name, saying why when the app refuses", async () => {
  let refuse = true;
  const fetch = serve(
    [
      { id: 2, name: "b.xlsx", folder: "old" },
      { id: 1, name: "a.xlsx", folder: "old" },
    ],
    (url) => (url === "api/folders/rename" && refuse ? new Response("a folder name is at most 100 characters\n", { status: 400 }) : undefined),
  );
  open("/TOKEN/folder?name=old");
  await screen.findByText("a.xlsx");
  const before = window.history.length;
  fireEvent.click(screen.getByRole("button", { name: "Rename" }));
  const field = screen.getByRole("textbox", { name: "Folder name" });
  expect((field as HTMLInputElement).value).toBe("old");
  fireEvent.change(field, { target: { value: "new" } });
  fireEvent.click(screen.getByRole("button", { name: "Save" }));
  expect((await screen.findByRole("alert")).textContent).toBe("Couldn't rename the folder: a folder name is at most 100 characters.");

  refuse = false;
  fireEvent.click(screen.getByRole("button", { name: "Save" }));
  expect((await screen.findByRole("heading", { level: 1 })).textContent).toBe("new");
  expect(here()).toBe("/TOKEN/folder?name=new");
  expect(window.history.length).toBe(before);
  expect(await screen.findByText("a.xlsx")).toBeDefined();
  expect(fetch).toHaveBeenCalledWith("api/folders/rename", expect.objectContaining({ body: '{"from":"old","to":"new"}' }));
});

it("closes the rename without asking the app when the name is unchanged, or on Escape", async () => {
  const fetch = serve([{ id: 1, name: "a.xlsx", folder: "old" }]);
  open("/TOKEN/folder?name=old");
  fireEvent.click(await screen.findByRole("button", { name: "Rename" }));
  fireEvent.click(screen.getByRole("button", { name: "Save" }));
  expect(await screen.findByRole("button", { name: "Rename" })).toBeDefined();
  fireEvent.click(screen.getByRole("button", { name: "Rename" }));
  fireEvent.keyDown(screen.getByRole("textbox", { name: "Folder name" }), { key: "Escape" });
  expect(screen.getByRole("button", { name: "Rename" })).toBeDefined();
  expect(fetch.mock.calls.map(([url]) => url)).not.toContain("api/folders/rename");
});

it("says why a move failed and keeps the naming open", async () => {
  serve([{ id: 1, name: "a.xlsx", folder: "" }], (url) => (url === "api/documents/1/folder" ? new Response("refused", { status: 403 }) : undefined));
  open("/TOKEN/");
  await screen.findByText("a.xlsx");
  fireEvent.change(screen.getByRole("combobox", { name: "Folder" }), { target: { value: "\u0000new" } });
  fireEvent.change(screen.getByRole("textbox", { name: "New folder name" }), { target: { value: "x" } });
  fireEvent.click(screen.getByRole("button", { name: "Save" }));
  expect((await screen.findByRole("alert")).textContent).toMatch(/^Couldn't move the document: the app refused/);
  expect(screen.getByRole("textbox", { name: "New folder name" })).toBeDefined();
});

it("adds a file at the top to no folder", async () => {
  const fetch = serve([]);
  open("/TOKEN/");
  await screen.findByText("No documents yet.");
  fireEvent.change(screen.getByLabelText("choose one"), { target: { files: [new File(["PK"], "new.xlsx")] } });
  await screen.findByRole("link", { name: "new.xlsx" });
  const sent = fetch.mock.calls.find(([, init]) => init?.method === "POST")?.[1]?.body;
  expect(sent instanceof FormData ? sent.get("folder") : undefined).toBe("");
});
