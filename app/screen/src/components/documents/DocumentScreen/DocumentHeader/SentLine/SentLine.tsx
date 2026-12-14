import { clsx } from "clsx";
import { CommandLine } from "@/components/documents/CommandLine";
import { Button } from "@/components/ui/Button";
import { Note } from "@/components/ui/Note";
import type { SentLineProps } from "./type";

/** Under the header: the line to paste into Claude Code after a send, or why the send failed. */
export function SentLine({ sent, problem, onClose }: SentLineProps) {
  return (
    <section
      aria-label="Sent feedback"
      aria-live="polite"
      className={clsx(
        // layout
        "absolute top-full right-4 z-10 flex w-[560px] max-w-[calc(100%-2rem)] flex-col gap-2",
        // spacing
        "mt-2 px-4 py-3",
        // shape
        "rounded-md border border-line shadow-md",
        // color
        "bg-white",
        // typography
        "text-[13px]",
      )}
    >
      {sent === null ? null : (
        <>
          <p>
            Sent to <code className="font-mono text-xs break-all">{sent.file}</code>. Paste this line into
            Claude Code to take it in:
          </p>
          <CommandLine command={sent.line} />
        </>
      )}
      {problem === null ? null : <Note tone="error" role="alert">{problem}</Note>}
      <Button tone="outline" className="self-end" onClick={onClose}>
        Close
      </Button>
    </section>
  );
}
