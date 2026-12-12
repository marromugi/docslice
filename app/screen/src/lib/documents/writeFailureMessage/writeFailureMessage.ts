import type { WriteFailure } from "@/lib/documents/writeJson";

/** What the person is told when the app didn't do what they asked; what is the thing asked, such as "send the feedback". */
export function writeFailureMessage(failure: WriteFailure, what: string): string {
  switch (failure.failure) {
    case "unreachable":
      return `Couldn't ${what}: the app can't be reached. Check that docslice-app is still running, then try again.`;
    case "refused":
      return `Couldn't ${what}: the app refused. Open the URL docslice-app printed when it started.`;
    case "malformed":
      return `The app answered in a form this page doesn't understand, so it isn't known whether it did ${what}. Reload to see.`;
    case "said":
      return failure.message === "" ? `Couldn't ${what}. The app's terminal says why.` : `Couldn't ${what}: ${failure.message}.`;
    default: {
      const unknown: never = failure;
      throw new Error(`no message for write failure ${JSON.stringify(unknown)}`);
    }
  }
}
