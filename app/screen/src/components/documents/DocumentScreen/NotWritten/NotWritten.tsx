import { CommandLine } from "@/components/documents/CommandLine";
import { Note } from "@/components/ui/Note";
import { sliceCommand } from "@/lib/documents/sliceCommand";
import type { NotWrittenProps } from "./type";

/** What to do about a document, or a page of it, that is not written yet. */
export function NotWritten({ document, progress, left }: NotWrittenProps) {
  if (document.file === "") return <Note>The app has no copy of this file. Add it again from the list.</Note>;
  if (left === "blank") return <Note>Claude found nothing on this page to write, so it is left out of the document. To have it written anyway, ask for it in Claude Code by its number.</Note>;
  if (left === "hidden") return <Note>This page is hidden in the file, so it is left out of the document. To have it written too, ask for it in Claude Code by its name or number.</Note>;
  if (progress.handed && progress.state !== "older") {
    return (
      <Note>
        {progress.state === "none"
          ? "Nothing is written yet. It was sent to herdr, where Claude Code slices it; its pages show here as they are written."
          : "This page isn't written yet. The document was sent to herdr, where Claude Code slices it; the page shows here as soon as it is written."}
      </Note>
    );
  }
  const why =
    progress.state === "older"
      ? "This document was made by an earlier version of docslice, which this page can't show. Its files are still in its WORK folder. To write it again, paste this line into Claude Code:"
      : progress.state === "none"
        ? "Nothing is written yet. Paste this line into Claude Code to begin:"
        : "This page isn't written yet. It shows here as soon as it is. If nothing is writing it, paste this line into Claude Code:";
  return (
    <div className="flex flex-col gap-2 text-[13px]/relaxed">
      <Note>{why}</Note>
      <CommandLine command={sliceCommand(document.file, document.work)} />
    </div>
  );
}
