import { clsx } from "clsx";
import { useState } from "react";
import { Button } from "@/components/ui/Button";
import type { CommandLineProps } from "./type";

/** A button that copies a command line, shown beside it unless hidden. */
export function CommandLine({ command, hideCommand = false }: CommandLineProps) {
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
    <div className="flex flex-wrap items-center gap-2">
      {hideCommand && copied !== "failed" ? null : (
        <code
            className={clsx(
            // typography
            "text-[0.8125rem]",
            // wrapping
            "break-all",
          )}
        >
          {command}
        </code>
      )}
      <Button type="button" onClick={copy} title={hideCommand ? command : undefined}>
        {copied === "yes" ? "Copied" : "Copy"}
      </Button>
      {copied === "failed" ? <span className="text-error">The browser didn't allow copying: select the line and copy it.</span> : null}
    </div>
  );
}
