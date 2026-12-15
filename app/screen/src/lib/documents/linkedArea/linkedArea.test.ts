import { expect, it } from "vitest";
import type { Area } from "@/lib/documents/readPage";
import type { DrawnBox } from "@/lib/documents/reply";
import cases from "../../../../../server/internal/server/testdata/links.json";
import { areasAt, linkedArea } from "./linkedArea";

type Box = [number, number, number, number];
const areaOf = ({ n, kind, box }: { n: number; kind: string; box: number[] | null }): Area => ({ n, kind, label: "", box: box as Box | null, pageMdLines: null, flow: false, omitted: false });

// The Go server's test holds what it sends to the same cases.
it.each(cases)("finds $does", ({ areas, was, fit }) => {
  expect(areasAt(areas.map(areaOf), { kind: was.kind, box: was.box as Box }, was.n).map((a) => a.n)).toEqual(fit);
});

it("finds by the number alone in a link that has no area, and nothing for a link to a box or none", () => {
  const areas = [areaOf({ n: 1, kind: "text", box: null }), areaOf({ n: 2, kind: "text", box: [0, 0, 1, 1] })];
  const box: DrawnBox = { kind: "note", at: [0, 0, 1, 1], said: "" };
  const linked = (to: string | number) => linkedArea({ ...box, as: "on", to }, areas)?.n;
  expect([linked(1), linked(2), linked(3), linked("A"), linkedArea(box, areas)]).toEqual([1, 2, undefined, undefined, undefined]);
});

it("finds none when more than one may be it, unless one has the number it had", () => {
  const twice = [1, 2].map((n) => areaOf({ n, kind: "text", box: [0, 0, 1, 1] }));
  const linked = (to: number) => linkedArea({ kind: "note", at: [0, 0, 1, 1], said: "", as: "on", to, toArea: { kind: "text", box: [0, 0, 1, 1] } }, twice)?.n;
  expect([linked(3), linked(2)]).toEqual([undefined, 2]);
});
