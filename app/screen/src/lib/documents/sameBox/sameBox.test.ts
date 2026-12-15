import { expect, it } from "vitest";
import type { DrawnBox } from "@/lib/documents/reply";
import { sameBox } from "./sameBox";

const box: DrawnBox = { kind: "?", at: [0.1, 0.2, 0.3, 0.4], said: "x", as: "on", to: "A" };

it("takes boxes alike in every member as the same, whatever order they were written in", () => {
  expect(sameBox(box, { to: "A", as: "on", said: "x", at: [0.1, 0.2, 0.3, 0.4], kind: "?" })).toBe(true);
  expect(sameBox({ ...box, reshape: "表にする" }, { reshape: "表にする", ...box })).toBe(true);
});

it("tells boxes apart by any member", () => {
  expect(sameBox(box, { ...box, kind: "note" })).toBe(false);
  expect(sameBox(box, { ...box, at: [0.1, 0.2, 0.3, 0.5] })).toBe(false);
  expect(sameBox(box, { ...box, said: "" })).toBe(false);
  expect(sameBox(box, { ...box, reshape: "表にする" })).toBe(false);
  expect(sameBox({ ...box, reshape: "表にする" }, { ...box, reshape: "箇条書きにする" })).toBe(false);
  expect(sameBox(box, { ...box, as: "refer" })).toBe(false);
  expect(sameBox(box, { ...box, to: 1 })).toBe(false);
  expect(sameBox(box, { kind: "?", at: box.at, said: "x" })).toBe(false);
});

it("tells links to one number apart by the area it was the number of", () => {
  const linked = (kind: string, top: number): DrawnBox => ({ ...box, to: 2, toArea: { kind, box: [0, top, 10, 10] } });
  expect(sameBox(linked("text", 0), linked("text", 0))).toBe(true);
  expect(sameBox(linked("text", 0), linked("text", 20))).toBe(false);
  expect(sameBox(linked("text", 0), linked("flow", 0))).toBe(false);
  expect(sameBox(linked("text", 0), { ...box, to: 2 })).toBe(false);
});
