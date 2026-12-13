import { clsx } from "clsx";
import { Button } from "@/components/ui/Button";
import { areaKind } from "@/lib/documents/areaKind";
import type { SelectedBoxProps } from "./type";

/** The drawn box selected: its letter, kind and note, and a button that takes it out of the draft. */
export function SelectedBox({ box, disabled, onTakeOut }: SelectedBoxProps) {
  return (
    <div
      role="group"
      aria-label={`Box ${box.letter}`}
      className={clsx(
        // layout
        "flex items-baseline gap-2.5",
        // spacing
        "px-4 py-2.5",
        // shape and color
        "border-b border-line bg-white text-[13px]",
      )}
    >
      <span className={clsx("shrink-0 text-xs font-semibold", areaKind(box.box.kind))}>
        Box {box.letter} {box.box.kind}
      </span>
      <span className="min-w-0 flex-1 whitespace-pre-wrap">{box.box.said === "" ? <span className="text-faint">No note</span> : box.box.said}</span>
      <Button tone="outline" className="shrink-0 text-xs/4" disabled={disabled} onClick={onTakeOut}>
        Take it out of the draft
      </Button>
    </div>
  );
}
