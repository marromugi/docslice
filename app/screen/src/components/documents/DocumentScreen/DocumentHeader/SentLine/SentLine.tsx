import { clsx } from "clsx";
import { CommandLine } from "@/components/documents/CommandLine";
import { Button } from "@/components/ui/Button";
import { Note } from "@/components/ui/Note";
import type { SentLineProps } from "./type";

/** Under the header: how many comments were sent, and that they went to herdr or else the line for Claude Code in case
 * nothing there waits for them; or why they weren't sent. */
export function SentLine({ sending: { sent, problem, close }, command }: SentLineProps) {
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
      {sent === null ? null : sent.queued ? (
        <p>
          Sent {sent.sent} {sent.sent === 1 ? "comment" : "comments"} to herdr, where Claude Code answers them. What was done about each shows here.
        </p>
      ) : (
        <>
          <p>
            Sent {sent.sent} {sent.sent === 1 ? "comment" : "comments"} to Claude. What was done about each shows here. If nothing happens, paste this line into Claude Code:
          </p>
          {command === null ? null : <CommandLine command={command} />}
        </>
      )}
      {problem === null ? null : (
        <Note tone="error" role="alert">
          {problem}
        </Note>
      )}
      <Button type="button" tone="outline" className="self-end" onClick={close}>
        Close
      </Button>
    </section>
  );
}
