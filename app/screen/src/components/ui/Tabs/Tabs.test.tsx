// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { useState } from "react";
import { afterEach, expect, it } from "vitest";
import { Tabs } from "./Tabs";

afterEach(() => {
  cleanup();
});

function Picker() {
  const [selected, setSelected] = useState<"a" | "b" | "c">("a");
  return (
    <Tabs
      label="Letters"
      tabs={[
        { key: "a", label: "A", count: 2 },
        { key: "b", label: "B" },
        { key: "c", label: "C", count: 0 },
      ]}
      selected={selected}
      onSelect={setSelected}
      panel="panel"
      tabId={(key) => `tab-${key}`}
    />
  );
}

const selected = () => screen.getAllByRole("tab", { selected: true }).map((t) => t.textContent);

it("shows each tab with its count, the selected one alone reached by Tab", () => {
  render(<Picker />);
  expect(screen.getByRole("tablist", { name: "Letters" })).toBeDefined();
  expect(screen.getAllByRole("tab").map((t) => [t.textContent, t.tabIndex, t.getAttribute("aria-controls")])).toEqual([
    ["A2", 0, "panel"],
    ["B", -1, "panel"],
    ["C0", -1, "panel"],
  ]);
});

it("selects the tab clicked", () => {
  render(<Picker />);
  fireEvent.click(screen.getByRole("tab", { name: "B" }));
  expect(selected()).toEqual(["B"]);
});

it("moves with the arrow keys round the ends, and to either end with Home and End", () => {
  render(<Picker />);
  const list = screen.getByRole("tablist");
  fireEvent.keyDown(list, { key: "ArrowLeft" });
  expect(selected()).toEqual(["C0"]);
  expect(document.activeElement?.id).toBe("tab-c");
  fireEvent.keyDown(list, { key: "ArrowRight" });
  expect(selected()).toEqual(["A2"]);
  fireEvent.keyDown(list, { key: "End" });
  expect(selected()).toEqual(["C0"]);
  fireEvent.keyDown(list, { key: "Home" });
  expect(selected()).toEqual(["A2"]);
  fireEvent.keyDown(list, { key: "a" });
  expect(selected()).toEqual(["A2"]);
});
