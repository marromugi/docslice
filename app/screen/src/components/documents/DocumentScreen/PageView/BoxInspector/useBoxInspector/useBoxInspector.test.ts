// @vitest-environment jsdom
import { act, cleanup, renderHook } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import type { PageBox } from "@/lib/documents/pageBoxes";
import type { Area } from "@/lib/documents/readPage";
import { useBoxInspector } from "./useBoxInspector";

afterEach(cleanup);

const area = (n: number, box: Area["box"]): Area => ({ n, kind: "flow", label: "", box, pageMdLines: null, flow: false, omitted: false });
const a: PageBox = { index: 0, letter: "A", box: { kind: "note", at: [0, 0, 0.1, 0.1], said: "" }, area: null, linkedTo: undefined };
const b: PageBox = { index: 1, letter: "B", box: { kind: "flow", at: [0, 0, 0.1, 0.1], said: "", as: "refer", to: 2 }, area: null, linkedTo: 2 };
const boxes = [a, b];

function inspect(box: PageBox) {
  const onLink = vi.fn();
  const { result } = renderHook(() => useBoxInspector(box, boxes, [area(1, null), area(2, [0, 0, 1, 1])], vi.fn(), vi.fn(), onLink, vi.fn()));
  return { inspector: result.current, onLink };
}

it("starts the layout from the box's own, and keeps it only when it differs from that but for the white space at its ends", () => {
  const onLayout = vi.fn();
  const laid: PageBox = { ...a, box: { ...a.box, reshape: "表にする" } };
  const { result, rerender } = renderHook(({ box }) => useBoxInspector(box, boxes, [], vi.fn(), onLayout, vi.fn(), vi.fn()), { initialProps: { box: laid } });
  expect(result.current.layout).toBe("表にする");
  act(() => {
    result.current.writeLayout(" 表にする ");
  });
  result.current.keepLayout();
  expect(onLayout).not.toHaveBeenCalled();
  act(() => {
    result.current.writeLayout("  ");
  });
  result.current.keepLayout();
  expect(onLayout.mock.calls).toEqual([["  "]]);
  rerender({ box: a });
  result.current.keepLayout();
  expect(onLayout.mock.calls).toEqual([["  "]]);
});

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

it("shows the number an area has now, not the one it had when the box was linked to it", () => {
  const { inspector } = inspect({ ...b, box: { ...b.box, to: 7 } });
  expect(inspector.link).toBe("area 2");
  expect(inspector.targets.map((t) => t.value)).toEqual(["box A", "area 2"]);
});

it("still offers the area a box is linked to once the page no longer has it, so the link can be taken off", () => {
  // Area 2 is on the page, but isn't the one the box was linked to.
  const { inspector } = inspect({ ...b, linkedTo: undefined });
  expect(inspector.targets.slice(1)).toEqual([
    { value: "area 2", label: "Area 2 flow" },
    { value: "area gone", label: "Area 2, not on the page now" },
  ]);
  expect(inspector.link).toBe("area gone");
});

it("still offers the area a box is linked to when the area has no place on the page", () => {
  expect(inspect({ ...b, linkedTo: 1 }).inspector.targets.map((t) => t.value)).toContain("area 1");
});

it("names a box on an area by the area, with its kind when it isn't the area's own", () => {
  const on = (kind: string, index: number, letter: string): PageBox => ({ index, letter, box: { kind, at: [0, 0, 1, 1], said: "" }, area: area(2, [0, 0, 1, 1]), linkedTo: undefined });
  const { result } = renderHook(() => useBoxInspector(a, [a, on("flow", 1, "B"), on("title", 2, "C"), { ...b, index: 3, letter: "D" }], [], vi.fn(), vi.fn(), vi.fn(), vi.fn()));
  expect(result.current.targets.map((t) => t.label)).toEqual(["Box B, the note on Area 2", "Area 2 as title", "Box D flow"]);
});

it("tells boxes that give one area the same kind apart by their letters", () => {
  const title = (index: number, letter: string): PageBox => ({ index, letter, box: { kind: "title", at: [0, 0, 1, 1], said: "" }, area: area(2, [0, 0, 1, 1]), linkedTo: undefined });
  const { result } = renderHook(() => useBoxInspector(a, [a, title(1, "B"), title(2, "C")], [], vi.fn(), vi.fn(), vi.fn(), vi.fn()));
  expect(result.current.targets.map((t) => t.label)).toEqual(["Area 2 as title (Box B)", "Area 2 as title (Box C)"]);
});
