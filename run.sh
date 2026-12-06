#!/bin/sh
set -eu
project_dir="$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)"
if [ "${1:-}" = "--test" ]; then
    cd "$project_dir"
    exec go test ./...
fi

caller_dir="$(pwd)"
cd "$project_dir"
# Go собирает программу в модуле, а конфигурация читается относительно папки вызова.
go build -o "$project_dir/bin/config17" ./src
cd "$caller_dir"
exec "$project_dir/bin/config17" "$@"
