#!/bin/sh
set -eu

go test bin/charts/*.go
g_catalog=$(mktemp)
trap 'rm -f "$g_catalog"' EXIT
go run bin/charts/main.go -refresh > "$g_catalog"
if [ ! -s "$g_catalog" ]; then
   exit 0
fi

cp "$g_catalog" airport-data/charts.json
go run bin/airports-csv-to-json.go --csv airport-data/airports.csv
go test bin/*.go
