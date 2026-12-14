import { expect, it } from "vitest";
import type { Area } from "@/lib/documents/readPage";
import { boxName } from "./boxName";

const area: Area = { n: 2, kind: "flow", label: "", box: null, pageMdLines: null };
const box = (kind: string) => ({ kind, at: [0, 0, 1, 1] as [number, number, number, number], said: "" });

it("names a box that gives its area another kind by the area, and any other by its letter", () => {
  expect(boxName("B", box("title"), area)).toBe("Area 2 as title");
  expect(boxName("B", box("flow"), area)).toBe("Box B");
  expect(boxName("B", box("title"), null)).toBe("Box B");
});
