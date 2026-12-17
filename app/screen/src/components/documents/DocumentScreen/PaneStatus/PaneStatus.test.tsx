// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import type { Handoff } from "@/lib/documents/handoff";
import { PaneStatus } from "./PaneStatus";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const sentAgain = vi.fn();

function app(held: Handoff, refusal?: string) {
  sentAgain.mockClear();
  const posted: string[] = [];
  vi.stubGlobal("fetch", (url: string, init: RequestInit) => {
    if (init.method === "POST") {
      posted.push(url);
      return Promise.resolve(refusal === undefined ? Response.json({ queued: true }) : new Response(refusal, { status: 409 }));
    }
    return Promise.resolve(Response.json(held));
  });
  render(<PaneStatus id={7} onSentAgain={sentAgain} />);
  return posted;
}

it("says a pane is at work, with no way to send again", async () => {
  app({ state: "working", note: "", left: true, again: false });
  expect(await screen.findByText("Pane working")).toBeDefined();
  expect(screen.queryByRole("button")).toBeNull();
});

it("sends the document to herdr again when its pane was lost", async () => {
  const posted = app({ state: "lost", note: "its pane went away before it finished", left: true, again: true });
  expect((await screen.findByText("Pane lost")).title).toBe("its pane went away before it finished");
  fireEvent.click(screen.getByRole("button", { name: "Send to herdr again" }));
  expect(await screen.findByText("Queued for a pane")).toBeDefined();
  expect(posted).toEqual(["api/documents/7/handoff"]);
  expect(sentAgain).toHaveBeenCalledOnce();
});

it("says why sending again didn't work", async () => {
  app({ state: "ended", note: "", left: true, again: true }, "herdr did not take the document");
  fireEvent.click(await screen.findByRole("button", { name: "Send to herdr again" }));
  expect((await screen.findByRole("alert")).textContent).toContain("herdr did not take the document");
});

it("shows nothing once nothing is left", async () => {
  const fetch = vi.fn(() => Promise.resolve(Response.json({ state: "ended", note: "", left: false, again: false })));
  vi.stubGlobal("fetch", fetch);
  const { container } = render(<PaneStatus id={7} onSentAgain={sentAgain} />);
  await vi.waitFor(() => {
    expect(fetch).toHaveBeenCalled();
  });
  await new Promise((done) => setTimeout(done, 20));
  expect(container.textContent).toBe("");
});

it("drops why it didn't work once what is read has changed", async () => {
  vi.useFakeTimers({ shouldAdvanceTime: true });
  const held: Handoff = { state: "lost", note: "", left: true, again: true };
  app(held, "herdr did not take the document");
  fireEvent.click(await screen.findByRole("button", { name: "Send to herdr again" }));
  await screen.findByRole("alert");
  held.state = "working";
  held.again = false;
  await vi.advanceTimersByTimeAsync(2500);
  held.state = "lost";
  held.again = true;
  await vi.advanceTimersByTimeAsync(2500);
  expect(await screen.findByText("Pane lost")).toBeDefined();
  expect(screen.queryByRole("alert")).toBeNull();
  vi.useRealTimers();
});

it.each([
  ["off", "Not handing to herdr"],
  ["away", "herdr isn't answering"],
  ["none", "No pane"],
  ["starting", "Pane starting"],
  ["blocked", "Pane waits on you in herdr"],
  ["idle", "Pane idle"],
  ["unknown", "Pane open"],
  ["ended", "No pane"],
] as const)("names the state %s", async (state, text) => {
  app({ state, note: "", left: true, again: false });
  expect(await screen.findByText(text)).toBeDefined();
});

it("shows a job on its way though nothing is left", async () => {
  app({ state: "working", note: "", left: false, again: false });
  expect(await screen.findByText("Pane working")).toBeDefined();
});
