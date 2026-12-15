// @vitest-environment jsdom
import { cleanup, render, screen, within } from "@testing-library/react";
import { afterEach, expect, it } from "vitest";
import { Breadcrumbs } from "./Breadcrumbs";

afterEach(() => {
  cleanup();
});

const link = (href: string) => ({ href, onClick: () => undefined });

it("links each view above, in order, then names this one as current", () => {
  render(<Breadcrumbs trail={[{ label: "Documents", link: link("/T/") }, { label: "見積", link: link("/T/folder?name=見積") }]} current="a.xlsx" />);
  const nav = screen.getByRole("navigation", { name: "Breadcrumb" });
  expect(within(nav).getAllByRole("link").map((a) => [a.textContent, a.getAttribute("href")])).toEqual([
    ["Documents", "/T/"],
    ["見積", "/T/folder?name=見積"],
  ]);
  const items = within(nav).getAllByRole("listitem");
  expect(items.map((li) => li.getAttribute("aria-current"))).toEqual([null, null, "page"]);
  expect(items[2]?.textContent).toBe("a.xlsx");
  expect(screen.queryByRole("heading")).toBeNull();
});

it("makes this view's name the heading when asked, and shows … until it is known", () => {
  render(<Breadcrumbs trail={[]} current={null} heading />);
  expect(screen.getByRole("heading", { level: 1 }).textContent).toBe("…");
  expect(screen.queryByRole("link")).toBeNull();
});
