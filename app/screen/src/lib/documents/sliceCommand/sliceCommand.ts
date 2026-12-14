/** The line a person pastes into Claude Code to slice file into work: `/docslice:slice FILE WORK`. */
export function sliceCommand(file: string, work: string): string {
  return `/docslice:slice ${quote(file)} ${quote(work)}`;
}

/** Quotes a path the way a shell would read it back, leaving one that needs no quoting as it is. */
function quote(path: string): string {
  if (/^[\w./-]+$/.test(path)) return path;
  return `'${path.replaceAll("'", `'\\''`)}'`;
}
