import { Button } from "@/components/ui/Button";
import { Note } from "@/components/ui/Note";
import { TextArea } from "@/components/ui/TextArea";
import { useNoteForm } from "@/hooks/documents/useNoteForm";
import type { AreaNoteProps } from "./type";

/** The note on the selected area, put in the draft with the button or Enter; Shift+Enter starts a line. Escape in the
 * field lets the area go and brings back the words about the whole page. When the draft has come to hold another note
 * on the area, the words adding these would replace are shown beside the button. */
export function AreaNote({ selected, notes, disabled, onNote, onEnter, onLeave }: AreaNoteProps) {
  const form = useNoteForm(selected, notes, onNote);
  const name = `area ${String(selected.area.n)}`;
  const canAdd = !disabled && form.canAdd;
  return (
    <form
      className="flex min-w-0 flex-1 items-center gap-2"
      onSubmit={(event) => {
        event.preventDefault();
        if (canAdd) form.add();
      }}
    >
      <TextArea
        aria-label={`Note on ${name}`}
        rows={1}
        className="min-w-24 flex-1"
        placeholder={selected.area.flow ? "What was read wrong in the flow" : "About this area, e.g. this is a figure, not a table"}
        value={form.text}
        onFocus={onEnter}
        onChange={(event) => {
          form.write(event.target.value);
        }}
        onKeyDown={(event) => {
          if (event.nativeEvent.isComposing) return;
          if (event.key === "Escape") {
            event.preventDefault();
            onLeave();
            return;
          }
          if (event.key !== "Enter" || event.shiftKey) return;
          event.preventDefault();
          if (canAdd) form.add();
        }}
      />
      {form.replaces === null ? null : (
        <Note role="status" className="max-w-60 shrink-0 truncate text-xs" title={form.replaces}>
          Replaces: {form.replaces}
        </Note>
      )}
      <Button type="submit" tone="outline" className="shrink-0 text-xs/4" aria-label={`${form.adds}: note on ${name}`} disabled={!canAdd}>
        {form.adds}
      </Button>
    </form>
  );
}
