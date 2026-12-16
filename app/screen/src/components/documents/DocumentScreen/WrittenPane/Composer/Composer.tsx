import { useEffect, useRef } from "react";
import { Button } from "@/components/ui/Button";
import { TextArea } from "@/components/ui/TextArea";
import { composerId, useReviewed } from "../../useReview";

/** The box a comment or an answer is written in. ⌘ or Ctrl with Enter keeps it; Escape leaves it while nothing new is
 * in it. */
export function Composer() {
  const { writing, saving, type, save, cancel } = useReviewed();
  const box = useRef<HTMLTextAreaElement>(null);
  useEffect(() => {
    box.current?.focus();
    box.current?.scrollIntoView({ block: "nearest" });
  }, []);
  if (writing === null) return null;
  const { said, was } = writing;
  const answering = writing.reply !== 0 || writing.ask !== 0;
  return (
    <div className="mt-1.5">
      <TextArea
        ref={box}
        id={composerId}
        rows={2}
        value={said}
        aria-label={answering ? "Answer" : "Comment"}
        placeholder={answering ? "Answer…" : "Add a comment…"}
        onChange={(event) => {
          type(event.target.value);
        }}
        onKeyDown={(event) => {
          if (event.nativeEvent.isComposing) return;
          if (event.key === "Enter" && (event.metaKey || event.ctrlKey)) save();
          if (event.key === "Escape" && (said.trim() === "" || said === was?.said)) cancel();
        }}
        className="field-sizing-content"
      />
      <div className="mt-2 flex justify-end gap-2">
        <Button type="button" tone="outline" onClick={cancel}>
          Cancel
        </Button>
        <Button type="button" tone="accent" disabled={saving || said.trim() === ""} onClick={save}>
          {was !== null ? "Save" : answering ? "Answer" : "Comment"}
        </Button>
      </div>
    </div>
  );
}
