import { clsx } from "clsx";
import { useId } from "react";
import { Button } from "@/components/ui/Button";
import { Select } from "@/components/ui/Select";
import { TextArea } from "@/components/ui/TextArea";
import type { DrawnBoxFormProps } from "./type";
import { useDrawnBoxForm } from "./useDrawnBoxForm";

/** The kind, note and relation of the box just drawn, to put it in the draft or drop it. */
export function DrawnBoxForm({ letter, at, boxes, areas, disabled, onAdd, onCancel }: DrawnBoxFormProps) {
  const form = useDrawnBoxForm(at, boxes, areas, onAdd);
  const id = useId();
  return (
    <form
      aria-label={`Box ${letter}`}
      className={clsx(
        // layout
        "flex flex-wrap items-start gap-2",
        // spacing
        "px-4 py-2.5",
        // shape and color
        "border-b border-line bg-white",
      )}
      onSubmit={(event) => {
        event.preventDefault();
        form.add();
      }}
    >
      <span className="pt-1 text-xs font-semibold text-accent">Box {letter}</span>
      <Select
        aria-label={`Kind of box ${letter}`}
        // The form appears when the box is drawn; the keyboard starts in it.
        autoFocus
        value={form.kind}
        onChange={(event) => {
          form.chooseKind(event.target.value);
        }}
      >
        {form.kinds.map((kind) => (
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
        className="min-w-48 flex-1"
        placeholder="What is wrong here (may be left empty)"
        value={form.said}
        onChange={(event) => {
          form.write(event.target.value);
        }}
      />
      <Select
        aria-label={`What box ${letter} is to another box or area`}
        value={form.as}
        onChange={(event) => {
          form.chooseAs(event.target.value);
        }}
      >
        <option value="">On its own</option>
        <option value="on">A note on…</option>
        <option value="refer">Written apart, referred to from…</option>
      </Select>
      {form.as === "" ? null : (
        <Select
          aria-label={`The box or area box ${letter} is to`}
          value={form.other}
          onChange={(event) => {
            form.chooseOther(event.target.value);
          }}
        >
          <option value="" disabled>
            Choose a box or area…
          </option>
          {form.others.map((other) => (
            <option key={other.value} value={other.value}>
              {other.label}
            </option>
          ))}
        </Select>
      )}
      <Button type="submit" tone="accent" disabled={disabled || !form.canAdd}>
        Add to the draft
      </Button>
      <Button type="button" tone="outline" onClick={onCancel}>
        Drop it
      </Button>
    </form>
  );
}
