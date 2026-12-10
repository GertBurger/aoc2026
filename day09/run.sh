#!/usr/bin/env bash
clear
echo -e "\n\n========= Run at $(date '+%Y-%m-%d %H:%M:%S') ========="
bin="${TMPDIR:-/tmp}/$(basename "$PWD").test"
go test -c -o "$bin" || exit 1
exec "$bin" -test.count=1 -test.v -test.failfast -test.parallel=1
