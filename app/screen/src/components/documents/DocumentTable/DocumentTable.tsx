import { clsx } from "clsx";
import { CommandLine } from "@/components/documents/CommandLine";
import { DeleteDocument } from "@/components/documents/DeleteDocument";
import { DocumentProgress } from "@/components/documents/DocumentProgress";
import { FileKindIcon } from "@/components/documents/FileKindIcon";
import { FolderPicker } from "@/components/documents/FolderPicker";
import { TidyStanding } from "@/components/documents/TidyStanding";
import { useId, useState } from "react";
import { Tabs } from "@/components/ui/Tabs";
import { useRoute } from "@/hooks/common/useRoute";
import { useProgresses } from "@/hooks/documents/useProgresses";
import { fileKind } from "@/lib/documents/fileKind";
import { sliceCommand } from "@/lib/documents/sliceCommand";
import { type Status, statuses, statusOf } from "@/lib/documents/statusOf";
import { tidyOfDocument } from "@/lib/documents/tidyOf";
import type { DocumentTableProps } from "./type";

const onlyWhenAny: ReadonlySet<Status> = new Set(["checking", "unknown"]);

/** One row per document: its name, where it stands, the line that slices it, its tidying, the folder it is filed in, and its deletion.
 * A tab for each status, with how many documents have it, shows those documents alone. The tabs for a document whose
 * progress is being read or could not be read appear only while one has it. Until a tab is chosen, the first with a
 * document is shown. */
export function DocumentTable({ documents, folders, tidies, onChanged }: DocumentTableProps) {
  const { link } = useRoute();
  const progresses = useProgresses(documents.map((d) => d.id));
  const rows = documents.map((d) => {
    const state = progresses.get(d.id) ?? { status: "loading" };
    return { document: d, state, status: statusOf(d.reviewed, state) };
  });
  const sections = statuses
    .map((s) => ({ ...s, rows: rows.filter((r) => r.status === s.status) }))
    .filter((s) => s.rows.length > 0 || !onlyWhenAny.has(s.status));
  const [chosen, setChosen] = useState<Status | null>(null);
  const shown = sections.find((s) => s.status === chosen) ?? sections.find((s) => s.rows.length > 0) ?? sections[0];
  const id = useId();
  const tabId = (status: Status) => `${id}-${status}`;
  return (
    <div>
      {shown === undefined ? null : (
        <Tabs
          label="Status"
          tabs={sections.map((s) => ({ key: s.status, label: s.label, count: s.rows.length }))}
          selected={shown.status}
          onSelect={setChosen}
          panel={`${id}-panel`}
          tabId={tabId}
        />
      )}
      <div id={`${id}-panel`} role="tabpanel" aria-labelledby={shown === undefined ? undefined : tabId(shown.status)} className="overflow-x-auto">
        <table
          className={clsx(
            // layout: the name takes what the others leave
            "w-full border-collapse",
            // each cell
            "[&_:is(th,td)]:border-b [&_:is(th,td)]:border-line [&_:is(th,td)]:px-3 [&_:is(th,td)]:py-2 [&_:is(th,td)]:text-left",
            // header cells
            "[&_th]:text-xs [&_th]:font-semibold [&_th]:whitespace-nowrap [&_th]:text-muted",
          )}
        >
          <thead>
            <tr>
              <th className="w-full min-w-44">Name</th>
              <th>Progress</th>
              <th title="The line to paste into Claude Code, unless the document was sent to herdr">Command</th>
              <th>Tidy</th>
              <th>Folder</th>
              <th>
                <span className="sr-only">Delete</span>
              </th>
            </tr>
          </thead>
          <tbody>
            {shown?.rows.length === 0 ? (
              <tr>
                <td colSpan={6} className="text-sm text-muted">
                  No documents here.
                </td>
              </tr>
            ) : null}
            {shown?.rows.map(({ document: d, state }) => (
                <tr key={d.id}>
                  <td>
                    <div className="grid grid-cols-[auto_1fr] items-start gap-x-1.5">
                      <FileKindIcon kind={fileKind(d)} />
                      <a {...link({ screen: "document", id: d.id, page: 1 })} className="text-sm wrap-anywhere text-accent hover:underline">
                        {d.name}
                      </a>
                      <span className={clsx("col-start-2", "text-xs text-muted")}>Added {d.createdAt.toLocaleString()}</span>
                    </div>
                  </td>
                  <td>
                    <DocumentProgress state={state} />
                  </td>
                  <td>
                    {d.file === "" ? (
                      <span className="inline-block w-28 text-xs text-muted">No copy of the file: add it again.</span>
                    ) : state.status === "loaded" && state.progress.handed ? (
                      <span className="inline-block w-28 text-xs text-muted">Sent to herdr.</span>
                    ) : (
                      <CommandLine command={sliceCommand(d.file, d.work)} hideCommand />
                    )}
                  </td>
                  <td>
                    {tidies === undefined ? null : <TidyStanding tidy={tidyOfDocument(tidies, d.id)} document={d.id} target={d.work} of={{ document: d.id }} name={d.name} start="Tidy" why={d.reviewed ? null : "Mark it reviewed first"} />}
                  </td>
                  <td>
                    <FolderPicker id={d.id} folder={d.folder} folders={folders} onMoved={onChanged} />
                  </td>
                  <td>
                    <DeleteDocument document={d} onChanged={onChanged} />
                  </td>
                </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
