import { clsx } from "clsx";
import { type DragEvent, useState } from "react";
import type { UploadBoxProps } from "./type";
import { uploadMessage } from "./uploadMessage";
import { useUpload } from "./useUpload";

/** Takes an .xlsx or .pptx, chosen or dropped, and sends it to the app. */
export function UploadBox({ onAdded }: UploadBoxProps) {
  const { state, upload } = useUpload(onAdded);
  const [dragging, setDragging] = useState(false);
  const busy = state.status === "uploading";
  const message = uploadMessage(state);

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
    <section
      className={clsx(
        // shape
        "rounded-md border border-dashed border-line",
        // spacing
        "mb-6 px-5 py-4",
        // while a file is dragged over it
        "data-dragging:border-accent data-dragging:bg-[#ddf4ff]",
      )}
      data-dragging={dragging ? "" : undefined}
      aria-label="Add a document"
      onDragOver={onDragOver}
      onDragLeave={onDragLeave}
      onDrop={onDrop}
    >
      <p>
        Drop an .xlsx or .pptx file here, or{" "}
        <label className="cursor-pointer text-accent underline">
          choose one
          <input
            className="absolute size-px opacity-0"
            type="file"
            accept=".xlsx,.pptx"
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
      <p
        role="status"
        className={clsx(
          // spacing
          "mt-2 min-h-5",
          // color
          state.status === "failed" || state.status === "several" ? "text-error" : "text-muted",
        )}
      >
        {message ?? ""}
      </p>
    </section>
  );
}
