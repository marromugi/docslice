// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { ErrorBoundary } from "./ErrorBoundary";

afterEach(cleanup);

function Throws(): never {
  throw new Error("broken");
}

it("shows its children when they render", () => {
  render(
    <ErrorBoundary>
      <p>fine</p>
    </ErrorBoundary>,
  );
  expect(screen.getByText("fine")).toBeDefined();
});

it("shows a message for people when a child throws", () => {
  const logged = vi.spyOn(console, "error").mockImplementation(() => undefined);
  render(
    <ErrorBoundary>
      <Throws />
    </ErrorBoundary>,
  );
  expect(screen.getByText(/Something went wrong on this page/)).toBeDefined();
  expect(logged).toHaveBeenCalledWith(expect.objectContaining({ message: "broken" }), expect.any(String));
  vi.restoreAllMocks();
});
