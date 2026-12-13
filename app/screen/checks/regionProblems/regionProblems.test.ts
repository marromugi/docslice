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

it("finds a region reaching past the window's left side, and one too low", () => {
  region(screen, "Off", { left: -20, top: 0, width: 500, height: 600 });
  region(screen, "Flat", { left: 480, top: 0, width: 520, height: 30 });
  expect(regionProblems(screen)).toEqual(["Off reaches past the window: -20 to 480 in a window 1000 px wide", "Flat is 520×30 px, smaller than 320×40"]);
});

it("finds something drawn above, below or left of its region, each side on its own", () => {
  const middle = region(screen, "Middle", { left: 300, top: 300, width: 400, height: 300 });
  child(middle, { left: 310, top: 280, width: 50, height: 40 });
  child(middle, { left: 310, top: 580, width: 50, height: 40 });
  child(middle, { left: 280, top: 400, width: 50, height: 40 });
  expect(regionProblems(screen)).toEqual([
    "a div (inside) in Middle is drawn outside it",
    "a div (inside) in Middle is drawn outside it",
    "a div (inside) in Middle is drawn outside it",
  ]);
});

it("leaves out what a box scrolling up and down cuts off, what the region itself cuts off, and what has no size", () => {
  const left = region(screen, "Left", { left: 0, top: 0, width: 400, height: 600 });
  const scroller = child(left, { left: 0, top: 100, width: 400, height: 100 }, "overflow-y: auto");
  child(scroller, { left: 0, top: 150, width: 400, height: 900 });
  const clipped = region(screen, "Clipped", { left: 400, top: 0, width: 600, height: 600 });
  clipped.setAttribute("style", "overflow: hidden");
  child(clipped, { left: 400, top: 500, width: 600, height: 400 });
  child(left, { left: 500, top: 10, width: 0, height: 0 });
  expect(regionProblems(screen)).toEqual([]);
});

it("finds a region below the window only when the screen can't scroll to it", () => {
  Object.defineProperty(document.documentElement, "clientHeight", { configurable: true, value: 800 });
  region(screen, "Top", { left: 0, top: 0, width: 1000, height: 600 });
  region(screen, "Bottom", { left: 0, top: 600, width: 1000, height: 600 });
  screen.setAttribute("style", "position: fixed; overflow-y: visible");
  expect(regionProblems(screen)).toEqual(["Bottom reaches below the window, to 1200 of 800 px, and the screen can't scroll"]);
  screen.setAttribute("style", "position: fixed; overflow-y: auto");
  expect(regionProblems(screen)).toEqual([]);
});
