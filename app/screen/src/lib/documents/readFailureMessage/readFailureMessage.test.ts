import { expect, it } from "vitest";
import { readFailureMessage } from "./readFailureMessage";

it("tells a missing document from a missing page", () => {
  expect(readFailureMessage("missing", "document")).toMatch(/no such document/);
  expect(readFailureMessage("missing", "page")).toMatch(/no such page/);
});

it("says where a page that can't be read is", () => {
  expect(readFailureMessage("server", "page")).toBe("The app couldn't read this page from the WORK folder. Its terminal says why.");
});

it.each([
  ["unreachable", "The app can't be reached. Check that docslice-app is still running, then reload."],
  ["refused", "The app refused this page. Open the URL docslice-app printed when it started."],
  ["server", "The app couldn't read this document. Its terminal says why."],
  ["malformed", "The app answered in a form this page doesn't understand. Reload; if it persists, rebuild docslice-app."],
] as const)("tells the person what %s means and what to do", (failure, message) => {
  expect(readFailureMessage(failure, "document")).toBe(message);
});
