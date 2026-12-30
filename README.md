# Airports API

Look up an airport by its lowercase identifier or download the
[full index](https://ryanburnette.github.io/airports-api/icao.json). GitHub
Pages serves both as static JSON.

```sh
curl -fsSL https://ryanburnette.github.io/airports-api/icao/katl.json
```

```json
{
    "_csv_row": "3682",
    "airport_name": "Hartsfield Jackson Atlanta International Airport",
    "city": "Atlanta",
    "country": "United States",
    "iata": "ATL",
    "icao": "KATL",
    "latitude": 33.6367,
    "longitude": -84.428101,
    "elevation": 1026,
    "utc_offset": -5,
    "_class": "A",
    "timezone": "America/New_York"
}
```

The index contains 6,783 unique identifiers. Some legacy identifiers are local
codes. The `_csv_row` string is the source ID. Elevation is in feet and
coordinates are in decimal degrees. The stored UTC offset can be fractional and
does not track daylight saving time. For a specific date, use the airport’s
`timezone` and a time zone database. Rows without an identifier stay in the CSV
and have no ICAO endpoint.

## Preview the homepage

Serve this directory with a local static HTTP server and open `index.html`. The
Vue page loads the same `icao.json` as API clients. It uses relative paths so
the site works under `/airports-api/` without a router or build step. Vue and
Leaflet load from jsDelivr. Map tiles come from OpenStreetMap.

The search ranks exact codes first and favors scheduled service. It accepts US
state names and abbreviations where a nearby source record supplies a state. To
rebuild the search hints, download `airports.csv` and `regions.csv` from the
pinned snapshot below into `tmp/`. Keep the project CSV in `airport-data/`.

```sh
go run bin/search-data/main.go tmp/airports.csv tmp/regions.csv > ui/search-data.json
node --experimental-default-type=module test/search.mjs
```

The dedicated release branch is `gh-pages`. Before merging the first homepage
release, switch the Pages source to the root of that branch while it still
matches the live site. Publish approved releases by fast-forwarding `gh-pages`
to the reviewed commit on `master`.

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

The generator writes `icao.json` and `icao/<code>.json`. It lists rows without
identifiers in `errors.log`. Duplicate identifiers, invalid numbers and
malformed CSV fail validation before any files are written. If you remove an
identifier, remove its old JSON file too. The tests check the directory against
the index.

## License

[Apache License 2.0](LICENSE)
