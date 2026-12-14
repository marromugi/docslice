import { expect, it, vi } from "vitest";
import type { Link } from "@/lib/documents/linkLines";
import { shownLinks } from "./shownLinks";

const link: Link = { index: 2, letter: "C", kind: "?", as: "refer", to: "Area 1", from: [0.1, 0.1], end: [0.5, 0.5] };

function key(name: string) {
  return { key: name, preventDefault: vi.fn(), stopPropagation: vi.fn() };
}

it("reads each link by its ends and how they are linked, and marks the selected box's", () => {
  const [one] = shownLinks([link], 2, "x", vi.fn(), vi.fn());
  expect(one?.label).toBe("Link from Box C to Area 1: referred to from it");
  expect(one?.selected).toBe(true);
  expect(one?.marker).toBe("x-2");
  expect(shownLinks([{ ...link, as: "on" }], null, "x", vi.fn(), vi.fn())[0]?.label).toBe("Link from Box C to Area 1: a note on it");
});

it("selects its box on Enter or Space, takes it off on Delete or Backspace, and lets other keys go on", () => {
  const select = vi.fn();
  const unlink = vi.fn();
  const [one] = shownLinks([link], null, "x", select, unlink);
  for (const name of ["Enter", " ", "Delete", "Backspace", "a"]) {
    const event = key(name);
    one?.onKeyDown(event);
    expect(event.stopPropagation).toHaveBeenCalledTimes(name === "a" ? 0 : 1);
  }
  expect(select.mock.calls).toEqual([[2], [2]]);
  expect(unlink.mock.calls).toEqual([[2], [2]]);
});
