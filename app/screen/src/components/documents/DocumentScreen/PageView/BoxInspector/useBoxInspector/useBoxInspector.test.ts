// @vitest-environment jsdom
import { cleanup, renderHook } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import type { PageBox } from "@/lib/documents/pageBoxes";
import type { Area } from "@/lib/documents/readPage";
import { useBoxInspector } from "./useBoxInspector";

afterEach(cleanup);

const area = (n: number, box: Area["box"]): Area => ({ n, kind: "flow", label: "", box, pageMdLines: null });
const a: PageBox = { index: 0, letter: "A", box: { kind: "note", at: [0, 0, 0.1, 0.1], said: "" }, area: null };
const b: PageBox = { index: 1, letter: "B", box: { kind: "flow", at: [0, 0, 0.1, 0.1], said: "", as: "refer", to: 2 }, area: null };
const boxes = [a, b];

function inspect(box: PageBox) {
  const onLink = vi.fn();
  const { result } = renderHook(() => useBoxInspector(box, boxes, [area(1, null), area(2, [0, 0, 1, 1])], vi.fn(), onLink, vi.fn()));
  return { inspector: result.current, onLink };
}

it("offers every other box and every area with a place on the page, and not the box itself", () => {
  expect(inspect(a).inspector.targets.map((t) => t.value)).toEqual(["box B", "area 2"]);
});

it("links to an area by its number and to a box by its letter", () => {
  const { inspector, onLink } = inspect(a);
  inspector.chooseLink("area 2");
  inspector.chooseLink("box B");
  inspector.chooseLink("");
  expect(onLink.mock.calls).toEqual([[2], ["B"], [null]]);
});

it("shows what a linked box is linked to and how", () => {
  const { inspector } = inspect(b);
  expect([inspector.link, inspector.as]).toEqual(["area 2", "refer"]);
});

it("names a box on an area by the area, with its kind when it isn't the area's own", () => {
  const on = (kind: string, index: number, letter: string): PageBox => ({ index, letter, box: { kind, at: [0, 0, 1, 1], said: "" }, area: area(2, [0, 0, 1, 1]) });
  const { result } = renderHook(() => useBoxInspector(a, [a, on("flow", 1, "B"), on("title", 2, "C"), { ...b, index: 3, letter: "D" }], [], vi.fn(), vi.fn(), vi.fn()));
  expect(result.current.targets.map((t) => t.label)).toEqual(["Box B, the note on Area 2", "Area 2 as title", "Box D flow"]);
});

it("tells boxes that give one area the same kind apart by their letters", () => {
  const title = (index: number, letter: string): PageBox => ({ index, letter, box: { kind: "title", at: [0, 0, 1, 1], said: "" }, area: area(2, [0, 0, 1, 1]) });
  const { result } = renderHook(() => useBoxInspector(a, [a, title(1, "B"), title(2, "C")], [], vi.fn(), vi.fn(), vi.fn()));
  expect(result.current.targets.map((t) => t.label)).toEqual(["Area 2 as title (Box B)", "Area 2 as title (Box C)"]);
});
