// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { WidthHandle } from "../WidthHandle";
import { useDocumentWidth } from "./useDocumentWidth";

const capture = vi.fn();

function Pane() {
  const markdownWidth = useDocumentWidth();
  return (
    <div data-width={markdownWidth.width ?? 400}>
      <WidthHandle width={markdownWidth.width} {...markdownWidth.handle} />
      <output>{markdownWidth.width ?? "own"}</output>
    </div>
  );
}

beforeEach(() => {
  // the screen's own width is 400px, and it has room for 900px
  vi.spyOn(HTMLElement.prototype, "getBoundingClientRect").mockImplementation(function (this: HTMLElement) {
    return new DOMRect(0, 0, Math.min(Number(this.dataset.width), 900), 600);
  });
  capture.mockClear();
  HTMLElement.prototype.setPointerCapture = capture;
});

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

function shown(): string | null {
  return screen.getByRole("status").textContent;
}

it("widens by as much as the edge is dragged to the left, from the width shown", () => {
  render(<Pane />);
  const edge = screen.getByRole("separator");
  fireEvent.pointerDown(edge, { button: 0, clientX: 500, pointerId: 1 });
  expect(capture).toHaveBeenCalledWith(1);
  fireEvent.pointerMove(edge, { clientX: 450, pointerId: 1 });
  expect(shown()).toBe("450");
  fireEvent.pointerUp(edge, { clientX: 400, pointerId: 1 });
  fireEvent.lostPointerCapture(edge, { pointerId: 1 });
  expect(shown()).toBe("500");
  fireEvent.pointerMove(edge, { clientX: 100, pointerId: 1 });
  expect(shown()).toBe("500");
});

it("starts no drag of the browser's own on a press, and takes the focus for the keys", () => {
  render(<Pane />);
  const edge = screen.getByRole("separator");
  expect(fireEvent.mouseDown(edge)).toBe(false);
  expect(document.activeElement).toBe(edge);
});

it("is never narrower than 280px", () => {
  render(<Pane />);
  const edge = screen.getByRole("separator");
  fireEvent.pointerDown(edge, { button: 0, clientX: 500, pointerId: 1 });
  fireEvent.pointerUp(edge, { clientX: 900, pointerId: 1 });
  expect(shown()).toBe("280");
});

it("keeps the screen's own width after a click that doesn't move", () => {
  render(<Pane />);
  const edge = screen.getByRole("separator");
  fireEvent.pointerDown(edge, { button: 0, clientX: 500, pointerId: 1 });
  fireEvent.pointerMove(edge, { clientX: 500, clientY: 2, pointerId: 1 });
  fireEvent.pointerUp(edge, { clientX: 500, pointerId: 1 });
  expect(shown()).toBe("own");
});

it("goes back to where it started when the edge is dragged back there", () => {
  render(<Pane />);
  const edge = screen.getByRole("separator");
  fireEvent.pointerDown(edge, { button: 0, clientX: 500, pointerId: 1 });
  fireEvent.pointerMove(edge, { clientX: 300, pointerId: 1 });
  fireEvent.pointerUp(edge, { clientX: 500, pointerId: 1 });
  expect(shown()).toBe("400");
});

it("keeps the width the screen had room for, not the one asked for", () => {
  render(<Pane />);
  const edge = screen.getByRole("separator");
  fireEvent.pointerDown(edge, { button: 0, clientX: 1000, pointerId: 1 });
  fireEvent.pointerUp(edge, { clientX: 5, pointerId: 1 });
  expect(shown()).toBe("900");
  expect(edge.getAttribute("aria-valuenow")).toBe("900");
  fireEvent.keyDown(edge, { key: "ArrowLeft" });
  expect(shown()).toBe("900");
});

it("doesn't drag with another button, nor once the browser has taken the pointer away", () => {
  render(<Pane />);
  const edge = screen.getByRole("separator");
  fireEvent.pointerDown(edge, { button: 2, clientX: 500, pointerId: 1 });
  fireEvent.pointerMove(edge, { clientX: 300, pointerId: 1 });
  expect(shown()).toBe("own");
  fireEvent.pointerDown(edge, { button: 0, clientX: 500, pointerId: 1 });
  fireEvent.lostPointerCapture(edge, { pointerId: 1 });
  fireEvent.pointerMove(edge, { clientX: 300, pointerId: 1 });
  expect(shown()).toBe("own");
});

it("widens with Left and narrows with Right, 16px at a time", () => {
  render(<Pane />);
  const edge = screen.getByRole("separator");
  expect(edge.tabIndex).toBe(0);
  // false: the key's own effect, scrolling, is stopped
  expect(fireEvent.keyDown(edge, { key: "ArrowLeft" })).toBe(false);
  expect(shown()).toBe("416");
  fireEvent.keyDown(edge, { key: "ArrowRight" });
  expect(shown()).toBe("400");
  fireEvent.keyDown(edge, { key: "Enter" });
  expect(shown()).toBe("400");
  for (let i = 0; i < 10; i++) fireEvent.keyDown(edge, { key: "ArrowRight" });
  expect(shown()).toBe("280");
});
