// @vitest-environment jsdom
import { expect, it } from "vitest";
import { viewBoxSize } from "./viewBoxSize";

function svgWith(viewBox: string | null) {
  const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
  if (viewBox !== null) svg.setAttribute("viewBox", viewBox);
  return svg;
}

it("reads the width and height from the viewBox", () => {
  expect(viewBoxSize(svgWith("4 4 2054 1417"))).toEqual({ width: 2054, height: 1417 });
  expect(viewBoxSize(svgWith(" -8,0, 10.5 ,20 "))).toEqual({ width: 10.5, height: 20 });
});

it("stops on a diagram with no size", () => {
  expect(() => viewBoxSize(svgWith(null))).toThrow("the diagram's viewBox gives no size: null");
  expect(() => viewBoxSize(svgWith("0 0 0 10"))).toThrow();
  expect(() => viewBoxSize(svgWith("0 0 10"))).toThrow();
  expect(() => viewBoxSize(svgWith("0 0 a 10"))).toThrow();
});
