import { expect, it } from "vitest";
import { parseDocumentPages } from "./readDocument";

const page = { n: 1, name: "受付", title: "申込", hidden: false, left: false, ratio: 1.5, written: true, drafts: 0, questions: 1 };
const progress = { state: "written", pages: 1, written: 1, drafts: 0, waiting: 0, questions: 1, handed: false };
const document = { id: 1, name: "a.xlsx", file: "/a.xlsx", work: "/w", folder: "", kept: true, reviewed: false, createdAt: "2026-12-11T08:00:00Z" };

it("reads what the app sends", () => {
  expect(parseDocumentPages({ document, progress, pages: [page] })).toEqual({ document: { ...document, createdAt: new Date(document.createdAt) }, progress, pages: [page] });
});

it.each([{ ...page, n: 0 }, { ...page, ratio: 0 }, { ...page, name: null }, { ...page, left: undefined }, { ...page, questions: -1 }])("refuses a page %j", (bad) => {
  expect(parseDocumentPages({ document, progress, pages: [bad] })).toBeUndefined();
});
