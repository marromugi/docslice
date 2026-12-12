// @vitest-environment jsdom
import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, it } from "vitest";
import { useRoute } from "./useRoute";

afterEach(() => {
  cleanup();
  window.history.replaceState(null, "", "/");
});

function Shown() {
  const route = useRoute();
  return (
    <>
      <p>{JSON.stringify(route.view)}</p>
      <a {...route.link({ screen: "document", id: 4, page: 2 })}>to the document</a>
    </>
  );
}

it("reads the view from the URL, and shows another on a plain click without leaving the page", () => {
  window.history.replaceState(null, "", "/TOKEN/");
  render(<Shown />);
  expect(screen.getByText('{"screen":"documents"}')).toBeDefined();
  const link = screen.getByRole("link", { name: "to the document" });
  expect(link.getAttribute("href")).toBe("/TOKEN/documents/4?page=2");

  fireEvent.click(link);
  expect(window.location.pathname + window.location.search).toBe("/TOKEN/documents/4?page=2");
  expect(screen.getByText('{"screen":"document","id":4,"page":2}')).toBeDefined();
});

it("leaves a click with a modifier to the browser", () => {
  window.history.replaceState(null, "", "/TOKEN/");
  render(<Shown />);
  const notHandled = fireEvent.click(screen.getByRole("link", { name: "to the document" }), { metaKey: true });
  expect(notHandled).toBe(true);
  expect(window.location.pathname).toBe("/TOKEN/");
});

it("follows the browser's back button", () => {
  window.history.replaceState(null, "", "/TOKEN/");
  render(<Shown />);
  fireEvent.click(screen.getByRole("link", { name: "to the document" }));
  act(() => {
    window.history.replaceState(null, "", "/TOKEN/");
    window.dispatchEvent(new PopStateEvent("popstate"));
  });
  expect(screen.getByText('{"screen":"documents"}')).toBeDefined();
});
