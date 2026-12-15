import { expect, it } from "vitest";
import { noteBox } from "./noteBox";

const area = { n: 2, kind: "flow", label: "業務フロー", pageMdLines: null, flow: false, omitted: false };

it("places the box as the area is, in fractions of the page, with the area's kind", () => {
  expect(noteBox({ ...area, box: [10, 20, 40, 25] }, [100, 50], "x")).toEqual({ kind: "flow", at: [0.1, 0.4, 0.4, 0.5], said: "x" });
});

it("gives fractions that come back to the area's box in page units", () => {
  // The deck's area 2 on a page 1123 x 794.5, as docslice answer multiplies them back.
  const box = noteBox({ ...area, box: [45.8, 97.1, 621.4, 528.7] }, [1123, 794.5], "");
  const back = box?.at.map((part, i) => Math.round(part * (i % 2 === 0 ? 1123 : 794.5) * 10) / 10);
  expect(back).toEqual([45.8, 97.1, 621.4, 528.7]);
});

it("keeps every fraction within the page", () => {
  expect(noteBox({ ...area, box: [-1, 0, 120, 60] }, [100, 50], "")?.at).toEqual([0, 0, 1, 1]);
});

it("gives no box for an area with no place on the page", () => {
  expect(noteBox({ ...area, box: null }, [100, 50], "x")).toBeNull();
});

it("gives no box for an area with no width or no height, which the CLI refuses", () => {
  expect(noteBox({ ...area, box: [0, 60, 70, 0] }, [100, 100], "x")).toBeNull();
  expect(noteBox({ ...area, box: [70, 60, 0, 0] }, [100, 100], "x")).toBeNull();
});

it("puts a note on an area build left out in omit, so it asks nothing back", () => {
  expect(noteBox({ ...area, box: [10, 20, 40, 25], omitted: true }, [100, 50], "x")?.kind).toBe("omit");
});
