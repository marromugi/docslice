#!/bin/sh
# Builds docslice-app, the screen embedded, from anywhere:
#
#   app/build.sh [OUT]
#
# OUT defaults to app/docslice-app. Needs Go, Node.js and pnpm.
set -eu
here=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
out=${1:-$here/docslice-app}
case $out in /*) ;; *) out=$(pwd)/$out ;; esac
(cd "$here/screen" && pnpm install --frozen-lockfile && pnpm build)
(cd "$here/server" && CGO_ENABLED=0 go build -trimpath -o "$out" ./cmd/docslice-app)
