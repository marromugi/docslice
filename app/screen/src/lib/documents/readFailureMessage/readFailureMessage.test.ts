import { expect, it } from "vitest";
import { readFailureMessage } from "./readFailureMessage";

it("tells a missing document from a missing page", () => {
  expect(readFailureMessage("missing", "document")).toMatch(/no such document/);
  expect(readFailureMessage("missing", "page")).toMatch(/no such page/);
});

it("says to wait for build when a page can't be read", () => {
  expect(readFailureMessage("server", "page")).toMatch(/If build is running/);
});

it.each(["unreachable", "refused", "server", "malformed"] as const)("has a message for %s", (failure) => {
  expect(readFailureMessage(failure, "document")).not.toBe("");
});
