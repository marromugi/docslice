import { clsx } from "clsx";
import { useId } from "react";
import { Button } from "@/components/ui/Button";
import { Select } from "@/components/ui/Select";
import { TextArea } from "@/components/ui/TextArea";
import { areaKind } from "@/lib/documents/areaKind";
import type { BoxInspectorProps } from "./type";
import { useBoxInspector } from "./useBoxInspector";

/** The selected box, to change in the draft: its kind, what is written of it (kept when the field is left, or on
 * Enter), what it is linked to and how, and a button that takes it out. */
export function BoxInspector({ box, boxes, areas, disabled, onKind, onSaid, onLink, onAs, onTakeOut }: BoxInspectorProps) {
  const inspector = useBoxInspector(box, boxes, areas, onSaid, onLink, onAs);
  const id = useId();
  const { letter } = box;
  return (
    <div role="group" aria-label={`Box ${letter}`} className="flex shrink-0 items-center gap-2">
      <span className={clsx("shrink-0 text-xs font-semibold", areaKind(box.box.kind))}>Box {letter}</span>
      <Select
        aria-label={`Kind of box ${letter}`}
        value={box.box.kind}
        disabled={disabled}
        onChange={(event) => {
          onKind(event.target.value);
        }}
      >
        {inspector.kinds.map((kind) => (
          <option key={kind.value} value={kind.value}>
            {kind.label}
          </option>
        ))}
      </Select>
      <label htmlFor={id} className="sr-only">
        Note on box {letter}
      </label>
      <TextArea
        id={id}
        rows={1}
        className="w-56 resize-none"
        placeholder="What is wrong here (may be left empty)"
        value={inspector.said}
        onChange={(event) => {
          inspector.write(event.target.value);
        }}
        onBlur={inspector.keep}
        onKeyDown={(event) => {
          if (event.key !== "Enter" || event.shiftKey || event.nativeEvent.isComposing) return;
          event.preventDefault();
          inspector.keep();
        }}
      />
      <Select
        aria-label={`What box ${letter} is linked to`}
        value={inspector.link}
        disabled={disabled}
        onChange={(event) => {
          inspector.chooseLink(event.target.value);
        }}
      >
        <option value="">Not linked</option>
        {inspector.targets.map((target) => (
          <option key={target.value} value={target.value}>
            Linked to {target.label}
          </option>
        ))}
      </Select>
      {inspector.link === "" ? null : (
        <Select
          aria-label={`What box ${letter} is to what it is linked to`}
          value={inspector.as}
          disabled={disabled}
          onChange={(event) => {
            inspector.chooseAs(event.target.value);
          }}
        >
          <option value="on">as a note on it</option>
          <option value="refer">written apart, referred to from it</option>
        </Select>
      )}
      <Button tone="outline" className="shrink-0 text-xs/4" disabled={disabled} onClick={onTakeOut}>
        Take it out of the draft
      </Button>
    </div>
  );
}
