import { useCallback, useState } from "react";
import { Button } from "@/components/ui/Button";
import { Pill } from "@/components/ui/Pill";
import type { PillProps } from "@/components/ui/Pill/type";
import { usePolled } from "@/hooks/documents/usePolled";
import { handAgain, type Handoff, type PaneState, readHandoff } from "@/lib/documents/handoff";
import { writeFailureMessage } from "@/lib/documents/writeFailureMessage";
import type { PaneStatusProps } from "./type";

const said: Record<PaneState, { text: string; tone: PillProps["tone"] }> = {
  off: { text: "Not handing to herdr", tone: "neutral" },
  away: { text: "herdr isn't answering", tone: "warning" },
  none: { text: "No pane", tone: "warning" },
  queued: { text: "Queued for a pane", tone: "neutral" },
  starting: { text: "Pane starting", tone: "accent" },
  working: { text: "Pane working", tone: "accent" },
  blocked: { text: "Pane waits on you in herdr", tone: "warning" },
  idle: { text: "Pane idle", tone: "neutral" },
  unknown: { text: "Pane open", tone: "neutral" },
  ended: { text: "No pane", tone: "warning" },
  lost: { text: "Pane lost", tone: "danger" },
};

/** The states that have a job on its way through a pane: shown whether or not anything is left. */
const busy: ReadonlySet<PaneState> = new Set(["queued", "starting", "working", "blocked", "idle", "unknown"]);

/** In the header: whether a pane in herdr is at work on the document with id, read every few seconds, and handing the
 * document to herdr again when none is. Nothing shows once nothing is left to do and no pane is at it. */
export function PaneStatus({ id, onSentAgain }: PaneStatusProps) {
  const read = useCallback((signal: AbortSignal) => readHandoff("documents", id, signal), [id]);
  const { value, failure, change } = usePolled(read);
  const [sending, setSending] = useState<{ busy: boolean; problem: string | null; of: Handoff | null }>({ busy: false, problem: null, of: null });
  if (value === undefined || (!value.left && !busy.has(value.state))) return null;
  const { text, tone } = failure === null ? said[value.state] : { text: "Pane not known", tone: "neutral" as const };
  const send = () => {
    setSending({ busy: true, problem: null, of: null });
    void handAgain("documents", id).then((written) => {
      if (written.ok) {
        change({ ...value, state: "queued", note: "", again: false });
        onSentAgain();
      }
      // The problem stands only while what it was pressed on is still what is read.
      setSending({ busy: false, problem: written.ok ? null : writeFailureMessage(written, "send it to herdr again"), of: value });
    });
  };
  return (
    <div className="flex min-w-0 shrink-0 items-center gap-2">
      <Pill tone={tone} title={value.note === "" ? undefined : value.note} role="status">
        {text}
      </Pill>
      {value.again && failure === null ? (
        <Button type="button" tone="outline" disabled={sending.busy} onClick={send}>
          {sending.busy ? "Sending…" : "Send to herdr again"}
        </Button>
      ) : null}
      {sending.problem === null || sending.of !== value ? null : (
        <span role="alert" className="text-xs text-error">
          {sending.problem}
        </span>
      )}
    </div>
  );
}
