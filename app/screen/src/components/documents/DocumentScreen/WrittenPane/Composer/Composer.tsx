import { useEffect, useRef } from "react";
import { Button } from "@/components/ui/Button";
import { TextArea } from "@/components/ui/TextArea";
import { composerId, useReviewed } from "../../useReview";

/** The box a comment, a reply or an answer is written in. ⌘ or Ctrl with Enter keeps it; Escape leaves it while nothing new is
 * in it. */
export function Composer() {
  const { view, writing, saving, type, save, cancel } = useReviewed();
  const box = useRef<HTMLTextAreaElement>(null);
  useEffect(() => {
    box.current?.focus();
    box.current?.scrollIntoView({ block: "nearest" });
  }, []);
  if (writing === null) return null;
  const { said, was } = writing;
  const asked = writing.ask !== 0 || view?.comments.find((c) => c.id === writing.reply)?.result === "asked";
  const name = asked ? "Answer" : writing.reply !== 0 ? "Reply" : "Comment";
  return (
    <div className="mt-1.5">
      <TextArea
        ref={box}
        id={composerId}
        rows={2}
        value={said}
        aria-label={name}
        placeholder={name === "Comment" ? "Add a comment…" : `${name}…`}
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
          {was !== null ? "Save" : name}
        </Button>
      </div>
    </div>
  );
}
