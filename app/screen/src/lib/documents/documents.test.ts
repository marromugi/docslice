import { describe, expect, it } from "vitest";
import { parseDocuments } from "./documents";

describe("parseDocuments", () => {
  it("reads the documents the app sends", () => {
    expect(
      parseDocuments({ documents: [{ id: 3, name: "deck.pptx", work: "/w/deck", createdAt: "2026-12-11T08:00:00Z" }] }),
    ).toEqual([{ id: 3, name: "deck.pptx", work: "/w/deck", createdAt: new Date(Date.UTC(2026, 11, 11, 8)) }]);
  });

  it("reads an empty list", () => {
    expect(parseDocuments({ documents: [] })).toEqual([]);
  });

  it.each([
    ["not an object", "documents"],
    ["null", null],
    ["no documents field", {}],
    ["documents not an array", { documents: {} }],
    ["an item not an object", { documents: [1] }],
    ["an id not a number", { documents: [{ id: "3", name: "a", work: "/w", createdAt: "2026-12-11T08:00:00Z" }] }],
    ["a name missing", { documents: [{ id: 3, work: "/w", createdAt: "2026-12-11T08:00:00Z" }] }],
    ["a work not a string", { documents: [{ id: 3, name: "a", work: 1, createdAt: "2026-12-11T08:00:00Z" }] }],
    ["a createdAt that is no date", { documents: [{ id: 3, name: "a", work: "/w", createdAt: "yesterday" }] }],
  ])("refuses %s", (_, body) => {
    expect(parseDocuments(body)).toBeUndefined();
  });
});
