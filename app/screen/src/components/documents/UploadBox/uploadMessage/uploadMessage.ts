import type { UploadState } from "@/components/documents/UploadBox/useUpload";

/** What the person is told of the last upload, and what they can do next; nothing before the first. */
export function uploadMessage(state: UploadState): string | undefined {
  switch (state.status) {
    case "idle":
      return undefined;
    case "uploading":
      return `Adding ${state.name}…`;
    case "several":
      return "Drop one file at a time.";
    case "added":
      if (!state.created) return `${state.document.name} wasn't added: a file of that name is already here.`;
      return state.queued
        ? `Added ${state.document.name} and sent it to herdr, where Claude Code slices it.`
        : `Added ${state.document.name}. Copy its command below and paste it into Claude Code to slice it.`;
    case "failed":
      return failureMessage(state.name, state.failure);
    default: {
      const unknown: never = state;
      throw new Error(`no message for upload state ${JSON.stringify(unknown)}`);
    }
  }
}

function failureMessage(name: string, failure: Extract<UploadState, { status: "failed" }>["failure"]): string {
  switch (failure) {
    case "unsupported":
      return `${name} can't be added: only .xlsx, .pptx and .docx files can.`;
    case "too-large":
      return `${name} can't be added: it is larger than 100 MiB, the most the app takes.`;
    case "unreachable":
      return "The app can't be reached. Check that docslice-app is still running, then try again.";
    case "refused":
      return "The app refused this page. Open the URL docslice-app printed when it started.";
    case "server":
      return `The app couldn't save ${name}. Its terminal says why.`;
    case "malformed":
      return "The app answered in a form this page doesn't understand. Reload; if it persists, rebuild docslice-app.";
    default: {
      const unknown: never = failure;
      throw new Error(`no message for upload failure ${String(unknown)}`);
    }
  }
}
