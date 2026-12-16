import { type DragEvent, useState } from "react";
import { DropBox } from "@/components/ui/DropBox";
import { Note } from "@/components/ui/Note";
import type { UploadBoxProps } from "./type";
import { uploadMessage } from "./uploadMessage";
import { useUpload } from "./useUpload";

/** Takes an .xlsx, .pptx or .docx, chosen or dropped, and sends it to the app. */
export function UploadBox({ folder, onAdded }: UploadBoxProps) {
  const { state, upload } = useUpload(folder, onAdded);
  const [dragging, setDragging] = useState(false);
  const busy = state.status === "uploading";
  const message = uploadMessage(state);
  const notAdded = state.status === "failed" || state.status === "several" || (state.status === "added" && !state.created);

  const onDragOver = (event: DragEvent<HTMLElement>) => {
    event.preventDefault();
    setDragging(true);
  };
  const onDragLeave = (event: DragEvent<HTMLElement>) => {
    if (event.relatedTarget instanceof Node && event.currentTarget.contains(event.relatedTarget)) return;
    setDragging(false);
  };
  const onDrop = (event: DragEvent<HTMLElement>) => {
    event.preventDefault();
    setDragging(false);
    upload(Array.from(event.dataTransfer.files));
  };

  return (
    <DropBox tone={dragging ? "highlighted" : "plain"} aria-label="Add a document" onDragOver={onDragOver} onDragLeave={onDragLeave} onDrop={onDrop}>
      <p>
        Drop an .xlsx, .pptx or .docx file here, or{" "}
        <label className="cursor-pointer text-accent underline">
          choose one
          <input
            className="absolute size-px opacity-0"
            type="file"
            accept=".xlsx,.pptx,.docx"
            disabled={busy}
            onChange={(event) => {
              const files = Array.from(event.currentTarget.files ?? []);
              event.currentTarget.value = "";
              upload(files);
            }}
          />
        </label>
        .
      </p>
      <Note role="status" tone={notAdded ? "error" : "muted"} className="mt-2 min-h-5">
        {message ?? ""}
      </Note>
    </DropBox>
  );
}
