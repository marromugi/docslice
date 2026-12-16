import { expect, it } from "vitest";
import { pageItems } from "./pageItems";

const page = { n: 1, name: "Data", hidden: false, chartOnly: false, built: true, unreadable: false };
const link = (n: number) => ({ href: `/T/documents/1?page=${String(n)}`, onClick: () => undefined });
const picture = (n: number) => `pic${String(n)}`;

it("lists a built page with its picture and link, and marks the current one", () => {
  const [item] = pageItems([page], 1, picture, link);
  expect(item).toMatchObject({ n: 1, title: "Data", picture: "pic1", note: null, current: true });
  expect(item?.link.href).toBe("/T/documents/1?page=1");
  expect(pageItems([page], 2, picture, link)[0]?.current).toBe(false);
});

it.each([
  ["not built", { built: false }, "not built"],
  ["hidden and not built", { hidden: true, built: false }, "hidden · not built"],
  ["chart only", { name: null, chartOnly: true }, "chart only"],
  ["chart only, not built", { chartOnly: true, built: false }, "chart only, not built"],
  ["being written", { unreadable: true }, "being written"],
])("says a page is %s and shows no picture for it", (_, fields, note) => {
  const [item] = pageItems([{ ...page, ...fields }], 1, picture, link);
  expect(item?.note).toBe(note);
  expect(item?.picture).toBeNull();
});

it("calls a page with no name by its number", () => {
  expect(pageItems([{ ...page, n: 4, name: null }], 1, picture, link)[0]?.title).toBe("Page 4");
});
