import { useState } from "react";
import { uploadDocument } from "@/lib/documents/uploadDocument";
import type { UploadState } from "./type";

/** Sends the file a person gives, one at a time, and calls onAdded once the app has it. */
export function useUpload(onAdded: () => void): { state: UploadState; upload: (files: readonly File[]) => void } {
  const [state, setState] = useState<UploadState>({ status: "idle" });
  const upload = (files: readonly File[]) => {
    if (state.status === "uploading") return;
    const [file] = files;
    if (file === undefined) return;
    if (files.length > 1) {
      setState({ status: "several" });
      return;
    }
    setState({ status: "uploading", name: file.name });
    uploadDocument(file).then(
      (result) => {
        if (!result.ok) {
          setState({ status: "failed", name: file.name, failure: result.failure });
          return;
        }
        setState({ status: "added", document: result.document, created: result.created });
        onAdded();
      },
      (error: unknown) => {
        // Thrown from the updater so it surfaces at render, where the error boundary shows it.
        setState(() => {
          throw new Error(`uploading ${file.name} failed in a way uploadDocument does not return`, { cause: error });
        });
      },
    );
  };
  return { state, upload };
}
