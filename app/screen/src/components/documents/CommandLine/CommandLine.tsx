import { useState } from "react";
import type { CommandLineProps } from "./type";

/** Shows a command line with a button that copies it. */
export function CommandLine({ command }: CommandLineProps) {
  const [copied, setCopied] = useState<"no" | "yes" | "failed">("no");
  const copy = () => {
    navigator.clipboard.writeText(command).then(
      () => {
        setCopied("yes");
      },
      () => {
        setCopied("failed");
      },
    );
  };
  return (
    <div className="command">
      <code>{command}</code>
      <button type="button" onClick={copy}>
        {copied === "yes" ? "Copied" : "Copy"}
      </button>
      {copied === "failed" ? <span className="note error">The browser didn't allow copying: select the line and copy it.</span> : null}
    </div>
  );
}
