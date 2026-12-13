// @vitest-environment jsdom
import { afterEach, beforeEach, expect, it } from "vitest";
import { regionProblems } from "./regionProblems.js";

type Box = { left: number; top: number; width: number; height: number };

function place(element: Element, { left, top, width, height }: Box) {
  element.getBoundingClientRect = () => new DOMRect(left, top, width, height);
}

function region(screen: Element, label: string, box: Box) {
  const element = document.createElement("section");
  element.setAttribute("aria-label", label);
  place(element, box);
  screen.append(element);
  return element;
}

function child(parent: Element, box: Box, style = "") {
  const element = document.createElement("div");
  element.setAttribute("style", style);
  element.textContent = "inside";
  place(element, box);
  parent.append(element);
  return element;
}

let screen: HTMLElement;

beforeEach(() => {
  Object.defineProperty(document.documentElement, "clientWidth", { configurable: true, value: 1000 });
  screen = document.createElement("div");
  document.body.append(screen);
});

afterEach(() => {
  screen.remove();
});

it("finds nothing when the regions sit side by side inside the window and hold what they draw", () => {
  const left = region(screen, "Left", { left: 0, top: 0, width: 400, height: 600 });
  region(screen, "Right", { left: 400, top: 0, width: 600, height: 600 });
  child(left, { left: 10, top: 10, width: 380, height: 20 });
  expect(regionProblems(screen)).toEqual([]);
});

it("finds two regions that overlap", () => {
  region(screen, "Left", { left: 0, top: 0, width: 500, height: 600 });
  region(screen, "Right", { left: 400, top: 0, width: 600, height: 600 });
  expect(regionProblems(screen)).toEqual(["Left and Right overlap"]);
});

it("finds a region squeezed narrower than the limit, which a region of its own limit isn't", () => {
  region(screen, "Pages", { left: 0, top: 0, width: 196, height: 600 });
  region(screen, "Page", { left: 196, top: 0, width: 44, height: 600 });
  region(screen, "Markdown", { left: 240, top: 0, width: 760, height: 600 });
  expect(regionProblems(screen, { minWidths: { Pages: 160 } })).toEqual(["Page is 44×600 px, smaller than 320×40"]);
});

it("finds a region reaching past the window's side", () => {
  region(screen, "Wide", { left: 0, top: 0, width: 1200, height: 600 });
  expect(regionProblems(screen)).toEqual(["Wide reaches past the window: 0 to 1200 in a window 1000 px wide"]);
});

it("finds something drawn outside its region, and not what a scrolling box inside the region cuts off", () => {
  const left = region(screen, "Left", { left: 0, top: 0, width: 400, height: 600 });
  region(screen, "Right", { left: 400, top: 0, width: 600, height: 600 });
  child(left, { left: 380, top: 10, width: 60, height: 20 });
  const scroller = child(left, { left: 0, top: 100, width: 400, height: 100 }, "overflow-x: auto");
  child(scroller, { left: 0, top: 110, width: 900, height: 20 });
  expect(regionProblems(screen)).toEqual(["a div (inside) in Left is drawn outside it"]);
});
