import { expect, it } from "vitest";
import { writeFailureMessage } from "./writeFailureMessage";

it.each([
  [{ failure: "unreachable" }, "Couldn't send the feedback: the app can't be reached. Check that docslice-app is still running, then try again."],
  [{ failure: "refused" }, "Couldn't send the feedback: the app refused. Open the URL docslice-app printed when it started."],
  [{ failure: "malformed" }, "The app answered in a form this page doesn't understand, so it isn't known whether it did send the feedback. Reload to see."],
  [{ failure: "said", message: "the draft is empty: there is nothing to send" }, "Couldn't send the feedback: the draft is empty: there is nothing to send."],
  [{ failure: "said", message: "" }, "Couldn't send the feedback. The app's terminal says why."],
] as const)("tells %j in words", (failure, message) => {
  expect(writeFailureMessage(failure, "send the feedback")).toBe(message);
});
