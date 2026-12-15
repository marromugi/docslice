// @vitest-environment jsdom
import { act, cleanup, renderHook, waitFor } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import type { Shown } from "@/lib/documents/draftItems";
import type { DrawnBox } from "@/lib/documents/reply";
import { useFeedbackDrafts } from "./useFeedbackDrafts";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const note: DrawnBox = { kind: "flow", at: [0.1, 0.4, 0.4, 0.5], said: "sent" };
const area: Shown["areas"][number]["area"] = { n: 2, kind: "flow", label: "", box: [10, 20, 40, 25], pageMdLines: null, flow: false, omitted: false };
const shown: Shown = { page: 1, size: [100, 50], areas: [{ area, box: { ...note, said: "" } }] };
const kept = (id: number, said: string, sent: object | null) => ({ id, target: "p1 areas", reply: { page: 1, boxes: [{ ...note, said }] }, updatedAt: "2026-12-12T12:00:00Z", sent });

it("tells whether the app took a note, one that takes the page back to what was last sent among them", async () => {
  let refuse = false;
  const asked: string[] = [];
  vi.stubGlobal("fetch", (_url: string, init: RequestInit | undefined) => {
    const method = init?.method ?? "GET";
    if (method === "GET") return Promise.resolve(new Response(JSON.stringify({ replies: [kept(1, "sent", { n: 1, at: "" }), kept(2, "changed", null)], sends: [] })));
    asked.push(method);
    if (refuse) return Promise.resolve(new Response("the disk is full", { status: 500 }));
    return Promise.resolve(method === "DELETE" ? new Response(null, { status: 204 }) : new Response(JSON.stringify({ reply: kept(3, "again", null) })));
  });
  const { result } = renderHook(() => useFeedbackDrafts(7, 1, shown));
  await waitFor(() => {
    expect(result.current.ready).toBe(true);
  });
  const put = (said: string) => act(() => result.current.note({ area, box: note }, said));

  refuse = true;
  expect(await put("sent")).toBe(false);
  expect(result.current.onAreas.get(2)).toBe("changed");
  refuse = false;
  expect(await put("sent")).toBe(true);
  expect(result.current.onAreas.get(2)).toBe("sent");
  expect(result.current.items).toEqual([]);
  expect(await put("sent")).toBe(true); // as it is, so the app is asked nothing
  expect(await put("again")).toBe(true);
  expect(result.current.onAreas.get(2)).toBe("again");
  expect(asked).toEqual(["DELETE", "DELETE", "POST"]);
});
