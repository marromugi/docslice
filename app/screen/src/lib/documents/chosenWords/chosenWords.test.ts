// @vitest-environment jsdom
import { afterEach, beforeEach, expect, it } from "vitest";
import { chosenIn, rangeOf } from "./chosenWords";

const body = ["# 受付", "", "申込書を出す。申込書は 2 枚", "", "```mermaid", "flowchart LR", '  p1s2["受付"] -->|"はい"| p1s3["承認"]', "```"].join("\n");
let root: HTMLElement;

beforeEach(() => {
  root = document.createElement("article");
  root.innerHTML = `<section data-from="1" data-to="1"><h1>受付</h1></section>
<section data-from="3" data-to="3"><p>申込書を<b>出す</b>。申込書は 2 枚</p><button data-added>申込書</button></section>
<section data-from="5" data-to="8"><svg><g class="node" id="m1-flowchart-p1s3-1"><text>承認</text></g><g class="edgeLabel"><text>はい</text></g></svg></section>`;
  document.body.append(root);
});

afterEach(() => {
  root.remove();
});

const none = { from: 3, to: 3, what: "", quote: "", nth: 0 };

/** Chooses quote, as it is drawn the nth time in the block at line from. */
function choose(quote: string, from: number, nth = 0) {
  const range = rangeOf(root, { ...none, from, to: from, quote, nth });
  if (range === null) throw new Error(`${quote} is not drawn`);
  getSelection()?.removeAllRanges();
  getSelection()?.addRange(range);
}

it("finds words by what they read, whatever elements and spaces part them", () => {
  expect(rangeOf(root, { ...none, quote: "申込書を出す。" })?.toString()).toBe("申込書を出す。");
  expect(rangeOf(root, { ...none, quote: "は2\n枚" })?.toString()).toBe("は 2 枚");
});

it("finds words that moved to other lines, and none that are gone or were added by the screen", () => {
  expect(rangeOf(root, { ...none, from: 90, to: 90, quote: "申込書" })?.toString()).toBe("申込書");
  expect(rangeOf(root, { ...none, quote: "申込書", nth: 2 })?.startContainer).toBe(rangeOf(root, { ...none, quote: "申込書" })?.startContainer);
  expect(rangeOf(root, { ...none, quote: "受付票" })).toBeNull();
  expect(rangeOf(root, none)).toBeNull();
});

it("tells which of the same words were chosen", () => {
  choose("申込書", 3, 1);
  expect(chosenIn(root, body)?.place).toEqual({ ...none, quote: "申込書", nth: 1 });
});

it("tells the line of a chart that names the box or the labelled line chosen", () => {
  choose("承認", 5);
  expect(chosenIn(root, body)?.place).toMatchObject({ from: 7, to: 7, quote: "承認" });
  choose("はい", 5);
  expect(chosenIn(root, body)?.place).toMatchObject({ from: 7, to: 7, quote: "はい" });
});

it("tells of nothing when nothing is chosen, or something outside the document", () => {
  getSelection()?.removeAllRanges();
  expect(chosenIn(root, body)).toBeNull();
  const outside = document.createElement("p");
  outside.textContent = "申込書";
  document.body.append(outside);
  getSelection()?.selectAllChildren(outside);
  expect(chosenIn(root, body)).toBeNull();
  outside.remove();
});
