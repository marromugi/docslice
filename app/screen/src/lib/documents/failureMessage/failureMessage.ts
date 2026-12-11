import type { ListFailure } from "@/lib/documents/listDocuments";

/** What the person is told when the document list can't be had, and what they can do. */
export function failureMessage(failure: ListFailure): string {
  switch (failure) {
    case "unreachable":
      return "The app can't be reached. Check that docslice-app is still running, then reload.";
    case "refused":
      return "The app refused this page. Open the URL docslice-app printed when it started.";
    case "server":
      return "The app couldn't read its database. Its terminal says why.";
    case "malformed":
      return "The app answered in a form this page doesn't understand. Reload; if it persists, rebuild docslice-app.";
    default: {
      const unknown: never = failure;
      throw new Error(`no message for list failure ${String(unknown)}`);
    }
  }
}
