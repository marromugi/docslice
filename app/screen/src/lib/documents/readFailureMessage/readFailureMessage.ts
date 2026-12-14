import type { ReadFailure } from "@/lib/documents/getJson";

/** What the person is told when a document or one of its pages can't be had, and what they can do. */
export function readFailureMessage(failure: ReadFailure, what: "document" | "page"): string {
  switch (failure) {
    case "unreachable":
      return "The app can't be reached. Check that docslice-app is still running, then reload.";
    case "refused":
      return "The app refused this page. Open the URL docslice-app printed when it started.";
    case "missing":
      return what === "document" ? "The app has no such document. Go back to the list." : "This document has no such page.";
    case "server":
      return what === "document"
        ? "The app couldn't read this document. Its terminal says why."
        : "The app couldn't read this page from the WORK folder. If build is running, wait for it, then reload.";
    case "malformed":
      return "The app answered in a form this page doesn't understand. Reload; if it persists, rebuild docslice-app.";
    default: {
      const unknown: never = failure;
      throw new Error(`no message for read failure ${String(unknown)}`);
    }
  }
}
