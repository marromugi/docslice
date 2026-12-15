import { expect, it } from "vitest";
import type { Area } from "@/lib/documents/readPage";
import type { At } from "@/lib/documents/reply";
import examples from "../../../../../server/internal/reply/testdata/over.json";
import { overlapped } from ".";

// The Go server's test in internal/reply hands the same examples, over.json, to the real CLI.
const cases = examples.sets.flatMap(({ areas_are, areas, boxes }) =>
  boxes.map((box) => ({ ...box, areas_are, areas: areas.map((a): Area => ({ n: a.n, kind: "text", label: "", box: a.box as Area["box"], pageMdLines: null, flow: false, omitted: false })) })),
);

it.each(cases)("gives the areas the CLI gives for a box $is ($areas_are)", ({ at, areas, over }) => {
  expect(overlapped(at as At, areas, examples.size as [number, number])).toEqual(over);
});
