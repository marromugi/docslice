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

it("still offers the area a box is linked to once the page no longer has it, so the link can be taken off", () => {
  const { inspector } = inspect({ ...b, box: { ...b.box, to: 9 } });
  expect(inspector.link).toBe("area 9");
  expect(inspector.targets.at(-1)).toEqual({ value: "area 9", label: "Area 9, not on the page now" });
});

it("still offers the area a box is linked to when the area has no place on the page", () => {
  expect(inspect({ ...b, box: { ...b.box, to: 1 } }).inspector.targets.map((t) => t.value)).toContain("area 1");
});
