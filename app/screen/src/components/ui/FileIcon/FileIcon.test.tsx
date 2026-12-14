// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, expect, it } from "vitest";
import { FileIcon } from "./FileIcon";

afterEach(cleanup);

/** Width over height of the icon's one rectangle, or undefined when it draws none. */
function rectRatio(icon: Element): number | undefined {
  const rects = icon.querySelectorAll("rect");
  const rect = rects[0];
  if (rects.length !== 1 || rect === undefined) return undefined;
  return Number(rect.getAttribute("width")) / Number(rect.getAttribute("height"));
}

it("draws a sheet as a green grid, about as wide as tall", () => {
  render(<FileIcon shape="sheet" aria-label="sheet" />);
  const icon = screen.getByRole("img", { name: "sheet" });
  expect(rectRatio(icon)).toBeLessThan(1.25);
  expect(icon.querySelector("path")?.getAttribute("d")?.match(/M/g)).toHaveLength(4);
  expect(icon.getAttribute("class")).toContain("text-green-");
});

it("draws a slide as an orange screen, clearly wider than tall", () => {
  render(<FileIcon shape="slide" aria-label="slide" />);
  const icon = screen.getByRole("img", { name: "slide" });
  expect(rectRatio(icon)).toBeGreaterThan(1.5);
  expect(icon.getAttribute("class")).toContain("text-orange-");
});

it("draws a page as a muted outline with no rectangle", () => {
  render(<FileIcon shape="page" aria-label="page" />);
  const icon = screen.getByRole("img", { name: "page" });
  expect(icon.querySelector("rect")).toBeNull();
  expect(icon.querySelector("path")).not.toBeNull();
  expect(icon.getAttribute("class")).toContain("text-muted");
});
