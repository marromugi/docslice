import { useCallback, useState } from "react";
import { CommandLine } from "@/components/documents/CommandLine";
import { Button } from "@/components/ui/Button";
import { usePolled } from "@/hooks/documents/usePolled";
import { handAgain, type PaneState, readTidyHandoff } from "@/lib/documents/handoff";
import { readFailureMessage } from "@/lib/documents/readFailureMessage";
import { writeFailureMessage } from "@/lib/documents/writeFailureMessage";
import type { TidyPaneProps } from "./type";

/** What a pane that has the tidying is doing. In any other state none has it. */
const busy: Partial<Record<PaneState, string>> = {
  queued: "Waiting for a pane in herdr, or for other work on these documents to end.",
  starting: "A pane is starting in herdr.",
  working: "A pane in herdr is at work on it.",
  blocked: "The pane in herdr is asking you something. Answer it there.",
  idle: "A pane in herdr has it.",
  unknown: "A pane in herdr has it.",
};

/** While Claude has something to do for a tidying: what the pane in herdr that has it does, or, when none has it, the
 * ways to have it done. */
export function TidyPane({ id, redoing }: TidyPaneProps) {
  const { value, failure, change } = usePolled(useCallback((signal: AbortSignal) => readTidyHandoff(id, signal), [id]));
  const [sending, setSending] = useState(false);
  const [problem, setProblem] = useState<string | null>(null);
  const what = redoing ? "What you asked for is made in Claude Code." : "Claude is writing a clean copy. The pages to review show here when it is done.";
  if (failure !== null) {
    return (
      <p role="alert" className="w-full text-error">
        {what} Whether a pane in herdr is at it can&apos;t be told now. {readFailureMessage(failure, "tidying")}
      </p>
    );
  }
  if (value === undefined) return <p className="w-full text-muted">{what}</p>;
  const doing = busy[value.state];
  if (doing !== undefined) {
    return (
      <p role="status" className="w-full text-muted">
        {what} {doing}
      </p>
    );
  }
  const send = () => {
    setSending(true);
    setProblem(null);
    void handAgain("tidies", id).then((written) => {
      setSending(false);
      if (written.ok) change({ ...value, state: "queued", note: "", again: false });
      else setProblem(writeFailureMessage(written, "send it to herdr"));
    });
  };
  return (
    <div role="status" className="flex w-full flex-wrap items-center gap-2">
      <span>
        {what} {value.state === "lost" ? `The pane in herdr was lost${value.note === "" ? "" : ` (${value.note})`}.` : "No pane in herdr has it."} Unless a Claude Code of yours is at it, paste this line into one:
      </span>
      <CommandLine command={value.command} />
      {value.again ? (
        <Button type="button" tone="outline" disabled={sending} onClick={send}>
          {sending ? "Sending…" : "Send to herdr"}
        </Button>
      ) : null}
      {problem === null ? null : (
        <span role="alert" className="text-error">
          {problem}
        </span>
      )}
    </div>
  );
}
