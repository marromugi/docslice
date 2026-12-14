import { expect, it } from "vitest";
import { failureMessage } from "./failureMessage";

it.each([
  ["unreachable", "The app can't be reached. Check that docslice-app is still running, then reload."],
  ["refused", "The app refused this page. Open the URL docslice-app printed when it started."],
  ["server", "The app couldn't read its database. Its terminal says why."],
  ["malformed", "The app answered in a form this page doesn't understand. Reload; if it persists, rebuild docslice-app."],
] as const)("tells the person what %s means and what to do", (failure, message) => {
  expect(failureMessage(failure)).toBe(message);
});
