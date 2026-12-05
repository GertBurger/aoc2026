#!/usr/bin/env bash
echo -e "\n\n========= Run at $(date '+%Y-%m-%d %H:%M:%S') ========="
time { go test -v -failfast && go run .; }
