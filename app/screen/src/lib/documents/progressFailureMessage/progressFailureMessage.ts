import type { ProgressFailure } from "@/lib/documents/readProgress";

/** What the person is told when a document's progress can't be had, and what they can do. */
export function progressFailureMessage(failure: ProgressFailure): string {
  switch (failure) {
    case "unreachable":
      return "Progress unknown: the app can't be reached. Check that docslice-app is still running.";
    case "refused":
      return "Progress unknown: the app refused this page. Open the URL docslice-app printed when it started.";
    case "missing":
      return "Progress unknown: the app no longer has this document. Reload.";
    case "server":
      return "Progress unknown: the app couldn't read its database or the document's WORK folder. Its terminal says why.";
    case "malformed":
      return "Progress unknown: the app answered in a form this page doesn't understand. Reload; if it persists, rebuild docslice-app.";
    default: {
      const unknown: never = failure;
      throw new Error(`no message for progress failure ${String(unknown)}`);
    }
  }
}
