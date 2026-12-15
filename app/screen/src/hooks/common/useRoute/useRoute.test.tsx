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

it("takes a plain click from the browser", () => {
  window.history.replaceState(null, "", "/TOKEN/");
  render(<Shown />);
  const leftToTheBrowser = fireEvent.click(screen.getByRole("link", { name: "to the document" }));
  expect(leftToTheBrowser).toBe(false);
});

it.each([{ metaKey: true }, { ctrlKey: true }, { shiftKey: true }, { altKey: true }, { button: 1 }])("leaves a click with %o to the browser", (click) => {
  window.history.replaceState(null, "", "/TOKEN/");
  render(<Shown />);
  const leftToTheBrowser = fireEvent.click(screen.getByRole("link", { name: "to the document" }), click);
  expect(leftToTheBrowser).toBe(true);
  expect(window.location.pathname).toBe("/TOKEN/");
});

it("leaves a click another handler already took", () => {
  window.history.replaceState(null, "", "/TOKEN/");
  render(<Shown />);
  const link = screen.getByRole("link", { name: "to the document" });
  const event = new MouseEvent("click", { bubbles: true, cancelable: true, button: 0 });
  event.preventDefault();
  fireEvent(link, event);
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

function Going() {
  const route = useRoute();
  return (
    <>
      <p>{JSON.stringify(route.view)}</p>
      <button
        type="button"
        onClick={() => {
          route.go({ screen: "folder", folder: "a" });
        }}
      >
        push
      </button>
      <button
        type="button"
        onClick={() => {
          route.go({ screen: "folder", folder: "b" }, true);
        }}
      >
        replace
      </button>
    </>
  );
}

it("goes to a view, adding to the history or taking the current URL's place", () => {
  window.history.replaceState(null, "", "/TOKEN/");
  render(<Going />);
  const before = window.history.length;
  fireEvent.click(screen.getByRole("button", { name: "push" }));
  expect(window.location.pathname + window.location.search).toBe("/TOKEN/folder?name=a");
  expect(window.history.length).toBe(before + 1);
  expect(screen.getByText('{"screen":"folder","folder":"a"}')).toBeDefined();
  fireEvent.click(screen.getByRole("button", { name: "replace" }));
  expect(window.location.pathname + window.location.search).toBe("/TOKEN/folder?name=b");
  expect(window.history.length).toBe(before + 1);
  expect(screen.getByText('{"screen":"folder","folder":"b"}')).toBeDefined();
});
