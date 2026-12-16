import { useState } from "react";
import { sendComments } from "@/lib/documents/sendComments";
import { writeFailureMessage } from "@/lib/documents/writeFailureMessage";

export type Sending = {
  busy: boolean;
  /** How many comments the last send sent, until it is closed. */
  sent: number | null;
  /** Why the last send failed, in words for people. */
  problem: string | null;
  send: () => void;
  close: () => void;
};

/** Sends the comments written of the document with id, all pages' at once, unless one is half written. */
export function useSending(id: number, unfinished: () => boolean): Sending {
  const [state, setState] = useState<Pick<Sending, "busy" | "sent" | "problem">>({ busy: false, sent: null, problem: null });
  return {
    ...state,
    send: () => {
      if (state.busy || unfinished()) return;
      setState({ busy: true, sent: null, problem: null });
      void sendComments(id).then((written) => {
        setState(written.ok ? { busy: false, sent: written.value, problem: null } : { busy: false, sent: null, problem: writeFailureMessage(written, "send the comments") });
      });
    },
    close: () => {
      setState({ busy: false, sent: null, problem: null });
    },
  };
}
