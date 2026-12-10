#!/usr/bin/env bash
clear
echo -e "\n\n========= Run at $(date '+%Y-%m-%d %H:%M:%S') ========="
time go test -p 1 -parallel 1 -count=1 -v -failfast
