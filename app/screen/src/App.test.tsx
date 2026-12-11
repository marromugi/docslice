// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import { StrictMode } from "react";
import { afterEach, expect, it, vi } from "vitest";
import { App } from "./App";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

/** Answers api/documents with body, and rejects a request aborted before it is answered, as fetch does. */
function serve(body: string, status = 200) {
  vi.stubGlobal("fetch", (_url: string, init: RequestInit) => {
    const { signal } = init;
    return new Promise<Response>((resolve, reject) => {
      setTimeout(() => {
        if (signal?.aborted === true) reject(new DOMException("aborted", "AbortError"));
        else resolve(new Response(body, { status }));
      }, 0);
    });
  });
}

function renderApp() {
  render(
    <StrictMode>
      <App />
    </StrictMode>,
  );
}

it("says it is loading, then that there are no documents", async () => {
  serve('{"documents":[]}');
  renderApp();
  expect(screen.getByText("Loading…")).toBeDefined();
  expect(await screen.findByText("No documents yet.")).toBeDefined();
  expect(screen.queryByText("Loading…")).toBeNull();
});

it("lists each document with its WORK folder", async () => {
  serve(
    JSON.stringify({
      documents: [
        { id: 2, name: "deck.pptx", work: "/w/deck", createdAt: "2026-12-11T08:00:00Z" },
        { id: 1, name: "book.xlsx", work: "/w/book", createdAt: "2026-12-10T08:00:00Z" },
      ],
    }),
  );
  renderApp();
  expect(await screen.findByText("deck.pptx")).toBeDefined();
  expect(screen.getByText("/w/deck")).toBeDefined();
  expect(screen.getByText("book.xlsx")).toBeDefined();
  expect(screen.getAllByRole("row")).toHaveLength(3);
  expect(screen.queryByText("No documents yet.")).toBeNull();
});

it("tells the person what to do when the app refuses the page", async () => {
  serve("refused", 403);
  renderApp();
  expect(await screen.findByText(/Open the URL docslice-app printed/)).toBeDefined();
});
