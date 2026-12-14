// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { WidthHandle } from "../WidthHandle";
import { useMarkdownWidth } from "./useMarkdownWidth";

function Pane() {
  const markdownWidth = useMarkdownWidth();
  return (
    <div data-testid="pane">
      <WidthHandle width={markdownWidth.width} {...markdownWidth.handle} />
      <output>{markdownWidth.width ?? "own"}</output>
    </div>
  );
}

beforeEach(() => {
  vi.spyOn(HTMLElement.prototype, "getBoundingClientRect").mockReturnValue(new DOMRect(0, 0, 400, 600));
  HTMLElement.prototype.setPointerCapture = vi.fn();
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
  fireEvent.pointerMove(edge, { clientX: 450, pointerId: 1 });
  expect(shown()).toBe("450");
  fireEvent.pointerUp(edge, { clientX: 400, pointerId: 1 });
  fireEvent.lostPointerCapture(edge, { pointerId: 1 });
  expect(shown()).toBe("500");
  fireEvent.pointerMove(edge, { clientX: 100, pointerId: 1 });
  expect(shown()).toBe("500");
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
  fireEvent.pointerUp(edge, { clientX: 500, pointerId: 1 });
  expect(shown()).toBe("own");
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
  fireEvent.keyDown(edge, { key: "ArrowLeft" });
  expect(shown()).toBe("416");
  fireEvent.keyDown(edge, { key: "ArrowRight" });
  expect(shown()).toBe("384");
  fireEvent.keyDown(edge, { key: "Enter" });
  expect(shown()).toBe("384");
});
