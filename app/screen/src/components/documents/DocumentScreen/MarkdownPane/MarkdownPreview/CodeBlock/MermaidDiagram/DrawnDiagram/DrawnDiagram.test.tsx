// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterAll, afterEach, beforeAll, expect, it } from "vitest";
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

afterEach(cleanup);

function drawing() {
  const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
  svg.id = "docslice-mermaid-1";
  svg.setAttribute("viewBox", "0 0 400 200");
  svg.style.maxWidth = "400px";
  svg.style.minWidth = "min(400px, 40rem)";
  svg.setAttribute("height", "565");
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
  expect(root?.adoptedStyleSheets).toEqual([drawn.sheet]);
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
  viewport.setPointerCapture = () => undefined;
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
  fireEvent.pointerDown(viewport, { button: 0, clientX: 300, clientY: 300 });
  fireEvent.pointerMove(viewport, { buttons: 1, clientX: 260, clientY: 290 });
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
