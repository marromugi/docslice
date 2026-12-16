#!/bin/sh
# Takes the scripts anew from the app's screen, after `pnpm install` there. The versions named in webjs.go follow.
set -eu
here=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
from=$here/../../../app/screen/node_modules
gzip -9 -n -c "$from/mermaid/dist/mermaid.min.js" > "$here/mermaid.min.js.gz"
gzip -9 -n -c "$from/marked/lib/marked.umd.js" > "$here/marked.umd.js.gz"
cp "$from/mermaid/LICENSE" "$here/mermaid.LICENSE"
cp "$from/marked/LICENSE.md" "$here/marked.LICENSE"
