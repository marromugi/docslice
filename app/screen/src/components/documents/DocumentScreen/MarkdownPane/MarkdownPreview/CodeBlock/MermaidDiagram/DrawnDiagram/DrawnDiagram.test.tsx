// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterAll, afterEach, beforeAll, expect, it, vi } from "vitest";
import { DrawnDiagram } from "./DrawnDiagram";

// jsdom has no modal dialogs: these open and close one as a browser does, by its open attribute.
beforeAll(() => {
  HTMLDialogElement.prototype.showModal = function (this: HTMLDialogElement) {
    this.open = true;
  };
  HTMLDialogElement.prototype.close = function (this: HTMLDialogElement) {
    this.open = false;
  };
});

afterAll(() => {
  Reflect.deleteProperty(HTMLDialogElement.prototype, "showModal");
  Reflect.deleteProperty(HTMLDialogElement.prototype, "close");
});

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

function drawing() {
  const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
  svg.id = "docslice-mermaid-1";
  svg.setAttribute("viewBox", "0 0 400 200");
  svg.style.maxWidth = "400px";
  svg.style.minWidth = "min(400px, 40rem)";
  svg.setAttribute("height", "565");
  svg.append(document.createElementNS("http://www.w3.org/2000/svg", "g"));
  return { svg, sheet: new CSSStyleSheet(), size: { width: 400, height: 200 } };
}

function show() {
  const drawn = drawing();
  render(
    <DrawnDiagram
      drawn={drawn}
      show={(host) => {
        host?.attachShadow({ mode: "open" }).replaceChildren(drawn.svg);
      }}
    />,
  );
  return drawn;
}

function dialog() {
  const element = document.querySelector("dialog");
  if (element === null) throw new Error("no <dialog>");
  return element;
}

/** The element the dialog draws the diagram's copy in. */
function copyHost() {
  const host = screen.getByLabelText("The diagram, zoomed").querySelector(":scope > div > div");
  if (!(host instanceof HTMLDivElement)) throw new Error("no host for the copy");
  return host;
}

function zoom() {
  return screen.getByLabelText("Zoom", { selector: "output" }).textContent;
}

function open() {
  fireEvent.click(screen.getByRole("button", { name: "Open the diagram larger" }));
}

it("opens a copy of the diagram, with its styles, over the whole window when it is clicked", () => {
  const drawn = show();
  expect(dialog().open).toBe(false);
  open();
  expect(dialog().open).toBe(true);
  const root = copyHost().shadowRoot;
  const copy = root?.querySelector("svg");
  expect(copy).not.toBe(drawn.svg);
  expect(copy?.id).toBe("docslice-mermaid-1");
  expect(copy?.style.maxWidth).toBe("");
  expect(copy?.style.minWidth).toBe("");
  expect(copy?.style.display).toBe("block");
  expect(copy?.hasAttribute("height")).toBe(false);
  expect(copy?.querySelector("g")).not.toBeNull();
  expect(root?.adoptedStyleSheets[0]).toBe(drawn.sheet);
  expect(drawn.svg.style.maxWidth).toBe("400px");
});

it("zooms with its buttons and keys, drawing the diagram at its scale", () => {
  show();
  open();
  // jsdom lays nothing out, so the window has no room and fitting goes to the smallest scale.
  expect(zoom()).toBe("10%");
  fireEvent.click(screen.getByRole("button", { name: "100%" }));
  expect(zoom()).toBe("100%");
  expect(copyHost().style.width).toBe("400px");
  fireEvent.click(screen.getByRole("button", { name: "Zoom in" }));
  expect(zoom()).toBe("125%");
  expect(copyHost().style.width).toBe("500px");
  fireEvent.click(screen.getByRole("button", { name: "Zoom out" }));
  expect(zoom()).toBe("100%");
  fireEvent.keyDown(dialog(), { key: "+" });
  expect(zoom()).toBe("125%");
  fireEvent.keyDown(dialog(), { key: "-" });
  expect(zoom()).toBe("100%");
  fireEvent.keyDown(dialog(), { key: "-", ctrlKey: true });
  expect(zoom()).toBe("100%");
  fireEvent.keyDown(dialog(), { key: "0" });
  expect(zoom()).toBe("10%");
  fireEvent.click(screen.getByRole("button", { name: "Fit" }));
  expect(zoom()).toBe("10%");
});

it("zooms with the wheel only while ctrl or ⌘ is held, as a trackpad's pinch sends it", () => {
  show();
  open();
  fireEvent.click(screen.getByRole("button", { name: "100%" }));
  const viewport = screen.getByLabelText("The diagram, zoomed");
  expect(fireEvent.wheel(viewport, { deltaY: -200 })).toBe(true);
  expect(zoom()).toBe("100%");
  expect(fireEvent.wheel(viewport, { deltaY: -200, ctrlKey: true })).toBe(false);
  expect(zoom()).toBe("272%");
  fireEvent.wheel(viewport, { deltaY: 200, metaKey: true });
  expect(zoom()).toBe("100%");
});

it("keeps the scale within its limits", () => {
  show();
  open();
  fireEvent.click(screen.getByRole("button", { name: "Zoom out" }));
  expect(zoom()).toBe("10%");
  const viewport = screen.getByLabelText("The diagram, zoomed");
  fireEvent.wheel(viewport, { deltaY: -5000, ctrlKey: true });
  expect(zoom()).toBe("800%");
});

/** A viewport 800×600 at the window's top left, pressed at (300, 300) with the primary button. */
function pressed() {
  const viewport = screen.getByLabelText("The diagram, zoomed");
  viewport.setPointerCapture = vi.fn();
  Object.defineProperty(viewport, "clientWidth", { value: 800 });
  Object.defineProperty(viewport, "clientHeight", { value: 600 });
  fireEvent.pointerDown(viewport, { button: 0, clientX: 300, clientY: 300 });
  return viewport;
}

it("moves the diagram as it is dragged", () => {
  show();
  open();
  const viewport = pressed();
  viewport.scrollLeft = 100;
  viewport.scrollTop = 50;
  const capture = vi.spyOn(viewport, "setPointerCapture");
  fireEvent.pointerDown(viewport, { button: 0, pointerId: 7, clientX: 300, clientY: 200 });
  expect(capture).toHaveBeenCalledWith(7);
  fireEvent.pointerMove(viewport, { buttons: 1, clientX: 260, clientY: 190 });
  expect([viewport.scrollLeft, viewport.scrollTop]).toEqual([140, 60]);
  fireEvent.pointerUp(viewport);
  fireEvent.pointerMove(viewport, { buttons: 1, clientX: 0, clientY: 0 });
  expect([viewport.scrollLeft, viewport.scrollTop]).toEqual([140, 60]);
});

it("ends a drag whose pointerup never came, once a move comes with no button held", () => {
  show();
  open();
  const viewport = pressed();
  fireEvent.click(screen.getByRole("button", { name: "Close" }));
  open();
  fireEvent.pointerMove(viewport, { buttons: 0, clientX: 200, clientY: 200 });
  fireEvent.pointerMove(viewport, { buttons: 1, clientX: 100, clientY: 100 });
  expect([viewport.scrollLeft, viewport.scrollTop]).toEqual([0, 0]);
});

it("ends a drag when the viewport loses the pointer", () => {
  show();
  open();
  const viewport = pressed();
  fireEvent(viewport, new Event("lostpointercapture", { bubbles: true }));
  fireEvent.pointerMove(viewport, { buttons: 1, clientX: 200, clientY: 200 });
  expect([viewport.scrollLeft, viewport.scrollTop]).toEqual([0, 0]);
});

it("leaves a press on a scrollbar to the scrollbar", () => {
  show();
  open();
  const viewport = screen.getByLabelText("The diagram, zoomed");
  viewport.setPointerCapture = () => undefined;
  Object.defineProperty(viewport, "clientWidth", { value: 800 });
  Object.defineProperty(viewport, "clientHeight", { value: 600 });
  fireEvent.pointerDown(viewport, { button: 0, clientX: 805, clientY: 300 });
  fireEvent.pointerMove(viewport, { buttons: 1, clientX: 700, clientY: 200 });
  expect([viewport.scrollLeft, viewport.scrollTop]).toEqual([0, 0]);
});

it("closes with its Close button", () => {
  show();
  open();
  fireEvent.click(screen.getByRole("button", { name: "Close" }));
  expect(dialog().open).toBe(false);
});

it("ends a drag on pointercancel", () => {
  show();
  open();
  const viewport = pressed();
  fireEvent.pointerCancel(viewport);
  fireEvent.pointerMove(viewport, { buttons: 1, clientX: 200, clientY: 200 });
  expect([viewport.scrollLeft, viewport.scrollTop]).toEqual([0, 0]);
});

it("starts no drag with any button but the primary one", () => {
  show();
  open();
  const viewport = screen.getByLabelText("The diagram, zoomed");
  viewport.setPointerCapture = vi.fn();
  Object.defineProperty(viewport, "clientWidth", { value: 800 });
  Object.defineProperty(viewport, "clientHeight", { value: 600 });
  fireEvent.pointerDown(viewport, { button: 2, clientX: 300, clientY: 300 });
  fireEvent.pointerMove(viewport, { buttons: 1, clientX: 200, clientY: 200 });
  expect([viewport.scrollLeft, viewport.scrollTop]).toEqual([0, 0]);
});

it("can be scrolled from the keyboard, and keeps its hint out of what is read aloud", () => {
  show();
  expect(screen.getByLabelText("The diagram, zoomed").tabIndex).toBe(0);
  expect(screen.getByText("Click to enlarge").getAttribute("aria-hidden")).toBe("true");
});

it("takes + and = to zoom in, and leaves other keys and keys with ⌘ or alt to the browser", () => {
  show();
  open();
  fireEvent.click(screen.getByRole("button", { name: "100%" }));
  expect(fireEvent.keyDown(dialog(), { key: "+" })).toBe(false);
  expect(zoom()).toBe("125%");
  expect(fireEvent.keyDown(dialog(), { key: "=" })).toBe(false);
  expect(zoom()).toBe("156%");
  expect(fireEvent.keyDown(dialog(), { key: "+", metaKey: true })).toBe(true);
  expect(fireEvent.keyDown(dialog(), { key: "-", altKey: true })).toBe(true);
  expect(zoom()).toBe("156%");
  expect(fireEvent.keyDown(dialog(), { key: "Tab" })).toBe(true);
  expect(fireEvent.keyDown(dialog(), { key: " " })).toBe(true);
});

/** A 2000 by 1000 diagram whose viewport, once the dialog is open, is 800 by 600 at (100, 50) in the window, and
 * whose copy sits 24 pixels in from the viewport's corner: jsdom lays nothing out. */
function laidOut(size = { width: 2000, height: 1000 }) {
  const drawn = { ...drawing(), size };
  const view = render(<DrawnDiagram drawn={drawn} show={() => undefined} />);
  const viewport = screen.getByLabelText("The diagram, zoomed");
  Object.defineProperty(viewport, "clientWidth", { get: () => (dialog().open ? 800 : 0) });
  Object.defineProperty(viewport, "clientHeight", { get: () => (dialog().open ? 600 : 0) });
  viewport.getBoundingClientRect = () => DOMRect.fromRect({ x: 100, y: 50, width: 800, height: 600 });
  Object.defineProperty(copyHost(), "offsetLeft", { value: 24 });
  Object.defineProperty(copyHost(), "offsetTop", { value: 24 });
  return { viewport, drawn, ...view };
}

/** The point of the diagram, in its own units, at `at` in the viewport. */
function pointAt(viewport: HTMLElement, at: { x: number; y: number }) {
  const scale = parseFloat(copyHost().style.width) / 2000;
  return [(viewport.scrollLeft + at.x - 24) / scale, (viewport.scrollTop + at.y - 24) / scale];
}

it("fits the diagram in the open window, less the space kept around it", () => {
  laidOut();
  open();
  // min(752 / 2000, 552 / 1000)
  expect(copyHost().style.width).toBe("752px");
  cleanup();
  laidOut({ width: 1000, height: 2000 });
  open();
  // min(752 / 1000, 552 / 2000) of 1000
  expect(copyHost().style.width).toBe("276px");
});

it("opens at the diagram's top left", () => {
  const { viewport } = laidOut();
  viewport.scrollLeft = 500;
  viewport.scrollTop = 400;
  open();
  expect([viewport.scrollLeft, viewport.scrollTop]).toEqual([0, 0]);
});

it("keeps the point at the middle of the window where it was as its buttons zoom", () => {
  const { viewport } = laidOut();
  open();
  fireEvent.click(screen.getByRole("button", { name: "100%" }));
  viewport.scrollLeft = 300;
  viewport.scrollTop = 200;
  const middle = { x: 400, y: 300 };
  const before = pointAt(viewport, middle);
  fireEvent.click(screen.getByRole("button", { name: "Zoom in" }));
  fireEvent.click(screen.getByRole("button", { name: "Zoom in" }));
  const after = pointAt(viewport, middle);
  expect(after[0]).toBeCloseTo(before[0] ?? NaN);
  expect(after[1]).toBeCloseTo(before[1] ?? NaN);
});

it("keeps the point under the pointer where it was as the wheel zooms", () => {
  const { viewport } = laidOut();
  open();
  fireEvent.click(screen.getByRole("button", { name: "100%" }));
  viewport.scrollLeft = 300;
  viewport.scrollTop = 200;
  const under = { x: 150, y: 400 };
  const before = pointAt(viewport, under);
  fireEvent.wheel(viewport, { deltaY: -100, ctrlKey: true, clientX: 250, clientY: 450 });
  fireEvent.wheel(viewport, { deltaY: -100, ctrlKey: true, clientX: 250, clientY: 450 });
  const after = pointAt(viewport, under);
  expect(after[0]).toBeCloseTo(before[0] ?? NaN);
  expect(after[1]).toBeCloseTo(before[1] ?? NaN);
});

it("draws a new drawing, with its own styles, in place of the old copy", () => {
  const { drawn, rerender } = laidOut();
  const sheet = new CSSStyleSheet();
  rerender(<DrawnDiagram drawn={{ ...drawn, sheet }} show={() => undefined} />);
  const root = copyHost().shadowRoot;
  expect(root?.querySelectorAll("svg")).toHaveLength(1);
  expect(root?.adoptedStyleSheets).toHaveLength(1);
  expect(root?.adoptedStyleSheets[0]).toBe(sheet);
});

it("takes its wheel listener off the window's viewport when it goes", () => {
  const added = vi.spyOn(EventTarget.prototype, "addEventListener");
  const removed = vi.spyOn(EventTarget.prototype, "removeEventListener");
  const { viewport, unmount } = laidOut();
  open();
  fireEvent.click(screen.getByRole("button", { name: "Zoom in" }));
  unmount();
  const wheel = (calls: unknown[][], self: unknown[]) => calls.filter((call, at) => call[0] === "wheel" && self[at] === viewport).length;
  expect(wheel(added.mock.calls, added.mock.contexts)).toBeGreaterThan(1);
  expect(wheel(removed.mock.calls, removed.mock.contexts)).toBe(wheel(added.mock.calls, added.mock.contexts));
});
