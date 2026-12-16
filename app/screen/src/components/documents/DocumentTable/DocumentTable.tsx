import { clsx } from "clsx";
import { CommandLine } from "@/components/documents/CommandLine";
import { DeleteDocument } from "@/components/documents/DeleteDocument";
import { DocumentProgress } from "@/components/documents/DocumentProgress";
import { FileKindIcon } from "@/components/documents/FileKindIcon";
import { FolderPicker } from "@/components/documents/FolderPicker";
import { useRoute } from "@/hooks/common/useRoute";
import { fileKind } from "@/lib/documents/fileKind";
import { sliceCommand } from "@/lib/documents/sliceCommand";
import type { DocumentTableProps } from "./type";

/** One row per document: its name, where it stands, the line that slices it, the folder it is filed in, and its deletion. */
export function DocumentTable({ documents, folders, onChanged }: DocumentTableProps) {
  const { link } = useRoute();
  return (
    <table
      className={clsx(
        // layout
        "w-full table-fixed border-collapse",
        // each cell
        "[&_:is(th,td)]:border-b [&_:is(th,td)]:border-line [&_:is(th,td)]:px-3 [&_:is(th,td)]:py-2 [&_:is(th,td)]:text-left",
        // header cells
        "[&_th]:font-semibold [&_th]:text-muted",
      )}
    >
      <thead>
        <tr>
          <th className="w-2/5">Name</th>
          <th>Progress</th>
          <th className="w-44 whitespace-nowrap">Slice in Claude Code</th>
          <th className="w-48">Folder</th>
          <th className="w-24">
            <span className="sr-only">Delete</span>
          </th>
        </tr>
      </thead>
      <tbody>
        {documents.map((d) => (
          <tr key={d.id}>
            <td>
              <div className="grid grid-cols-[auto_1fr] items-center gap-x-1.5">
                <FileKindIcon kind={fileKind(d)} />
                <a {...link({ screen: "document", id: d.id, page: 1 })} className="truncate text-accent hover:underline">
                  {d.name}
                </a>
                <span className={clsx("col-start-2", "text-xs text-muted")}>Added {d.createdAt.toLocaleString()}</span>
              </div>
            </td>
            <td>
              <DocumentProgress id={d.id} />
            </td>
            <td>{d.file === "" ? <span className="text-muted">No copy of the file: add it again.</span> : <CommandLine command={sliceCommand(d.file, d.work)} hideCommand />}</td>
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
  );
}
