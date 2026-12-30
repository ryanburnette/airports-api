# Airports API

Look up an airport, see it on a map or fetch its details as JSON. The
[GitHub Pages site](https://ryanburnette.github.io/airports-api/) serves static
files. API requests need no key.

## Look up an airport

Search by airport name, city, ICAO code or IATA code. Try `Jacksonville, FL`,
`JAX` or `KJAX`. Exact codes rank first. City searches favor airports with
scheduled service. You can add a US state name or abbreviation where state data
is available.

Press `/` to focus the search box. Use the arrow keys and Enter to select an
airport, or click a result. The map centers on the airport. **Copy URL** copies
the airport’s JSON endpoint on the site you’re viewing.

## JSON API

| Request | Response |
| --- | --- |
| [`GET /airports-api/icao/kjax.json`](https://ryanburnette.github.io/airports-api/icao/kjax.json) | One airport |
| [`GET /airports-api/icao.json`](https://ryanburnette.github.io/airports-api/icao.json) | An array of all indexed airports |

Use the lowercase `icao` value in the filename. For Jacksonville International
Airport, use `kjax.json` even if you searched for its IATA code, `JAX`.

```sh
curl -fsSL https://ryanburnette.github.io/airports-api/icao/kjax.json
```

The CSV and `icao.json` contain the same summary fields as before. Individual
responses keep all of those fields and add optional `runways` and `faa_charts`
when data is available. The example below shows the summary fields only.
See [the complete Jacksonville record](icao/kjax.json) for the nested data.

```json
{
    "_csv_row": "3712",
    "airport_name": "Jacksonville International Airport",
    "city": "Jacksonville",
    "country": "United States",
    "iata": "JAX",
    "icao": "KJAX",
    "latitude": 30.492469,
    "longitude": -81.687813,
    "elevation": 30,
    "utc_offset": -5,
    "_class": "A",
    "timezone": "America/New_York"
}
```

The index contains 6,784 unique identifiers, including some legacy local codes.
Rows without an identifier stay in the CSV. The `_csv_row` string is the source
ID. Coordinates are in decimal degrees and elevation is in feet.

The stored `utc_offset` is in hours and can be fractional. It does not track
daylight saving time. For a specific date, use `timezone` with a time zone
database.

New Smyrna Beach uses FAA code `EVB` and is listed under `KEVB`. West Palm Beach
uses [`DJT` and `KDJT`](https://flydjt.org/about/name-change-faqs/). Searches for
`PBI` and `KPBI` still work. The old `icao/kpbi.json` URL returns the current
`KDJT` record without duplicating it in the index.

### Runways

Expand **Runways and FAA charts** on the airport card or read `runways` in the
individual response, such as [KEVB](icao/kevb.json). Each entry lists
both runway ends, full length and width in feet, and the source surface code.
Unknown dimensions are `null`.

The December 29, 2026 snapshot includes 7,498 runways at 5,284 airports. It
excludes rows marked closed or missing either end identifier. Missing data
does not mean an airport has no runways. Full length can include displaced
thresholds and overruns. Use current charts and NOTAMs for flight planning.

### FAA chart links

`faa_charts` lists the [FAA terminal procedure charts](https://www.faa.gov/air_traffic/flight_info/aeronav/digital_products/dtpp/)
matched by ICAO identifier. Each available group (`approaches`, `departures`,
`arrivals`, `airport_diagrams`) contains chart names and PDF URLs. Continuation
pages appear separately. The catalog contains no coded navigation instructions.

Check the cycle’s UTC timestamps before using a link. The homepage enables
PDF links from `effective_from` up to, but excluding, `effective_until`. The
JSON retains the dated URLs even after that window closes. An omitted group
means no matching entry in this snapshot.

## Preview locally

Run this command from the repository root with Caddy installed.

```sh
caddy file-server --listen 127.0.0.1:8080
```

Open [the homepage](http://127.0.0.1:8080/) or
[the local Jacksonville record](http://127.0.0.1:8080/icao/kjax.json).
Press Ctrl+C to stop the server.

The Vue page reads the same `icao.json` as API clients. Relative paths let it
run at the server root or under `/airports-api/` without a build step. The
browser loads Vue and Leaflet from jsDelivr and map tiles from OpenStreetMap.

## Data coverage

The December 29, 2026 refresh used a
[pinned OurAirports snapshot](https://github.com/davidmegginson/ourairports-data/tree/a842d5b3fb0ae15b061d5e20289322974134a499).
[OurAirports publishes its data in the public domain](https://ourairports.com/data/).

We matched existing identifiers to unique, non-closed entries by `icao_code`
within approximately 5 km of the original coordinates. Of 5,331 matches, 5,311
changed. We updated names and coordinates and used the source's elevation and
IATA code when available. City, country, time zone, UTC offset and `_class`
retain their previous values.

Unmatched records remain available. The snapshot does not add newly opened
airports or verify that every listed airport is still operating.

## Regenerate and test

From the repository root, use Go and the checked-in CSV.

```sh
go run bin/airports-csv-to-json.go --csv airport-data/airports.csv
go test bin/*.go
go vet bin/*.go
```

The generator joins the checked-in `ui/runways.json` and
`airport-data/charts.json` by identifier for the individual files only.
It writes `icao.json` and `icao/<code>.json`. It lists rows without
identifiers in `errors.log`. Duplicate identifiers, invalid numbers and
malformed CSV fail validation before any files are written. If you remove an
identifier, remove its old JSON file too. The tests check the directory against
the index.

### Search and runway data

The homepage uses `ui/search-data.json` for US states and scheduled service.
These fields and the runway inventory stay separate from the airport records.
To regenerate both files, download `airports.csv`, `regions.csv` and
`runways.csv` from the same pinned snapshot above into `tmp/`.
Keep the project CSV in `airport-data/`. Run the generator with Go and the
search tests with Node.js 22.

```sh
go run bin/search-data/main.go tmp/airports.csv tmp/regions.csv > ui/search-data.json
go run bin/search-data/main.go -runways tmp/airports.csv tmp/runways.csv > ui/runways.json
go run bin/airports-csv-to-json.go --csv airport-data/airports.csv
node --experimental-default-type=module test/search.mjs
```

### Refresh chart links

The [Refresh FAA charts workflow](.github/workflows/refresh-charts.yml) checks
the published catalog daily at 09:07 UTC. After expiry it looks for a newer
cycle whose FAA XML timestamps cover the current time. You can also run it
manually from Actions. A drop of more than 10% in either airport or chart
count stops the update for review.

To reproduce cycle 2613 locally, use the commands below. For another cycle,
replace `2613` in the download URL. The importer skips deleted charts.

```sh
mkdir -p tmp
curl -fsSL https://aeronav.faa.gov/d-tpp/2613/xml_data/d-TPP_Metafile.xml -o tmp/d-TPP_Metafile.xml
go run bin/charts/main.go tmp/d-TPP_Metafile.xml > tmp/charts.json &&
    mv tmp/charts.json airport-data/charts.json
go run bin/airports-csv-to-json.go --csv airport-data/airports.csv
go test bin/charts/*.go
go test bin/*.go
```

## License

[Apache License 2.0](LICENSE)
