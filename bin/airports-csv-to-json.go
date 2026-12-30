package main

import (
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

type Airport struct {
	CSVRow      string  `json:"_csv_row"`
	AirportName string  `json:"airport_name"`
	City        string  `json:"city"`
	Country     string  `json:"country"`
	IATA        string  `json:"iata"`
	ICAO        string  `json:"icao"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	Elevation   int     `json:"elevation"`
	UTCOffset   float64 `json:"utc_offset"`
	Class       string  `json:"_class"`
	Timezone    string  `json:"timezone"`
}

// Keep search and bulk downloads small. Only individual responses carry details.
type AirportDetail struct {
	Airport
	Runways json.RawMessage `json:"runways,omitempty"`
	Charts  json.RawMessage `json:"faa_charts,omitempty"`
}

var (
	commit  = "0000000"
	version = "0.0.0-pre0+0000000"
	date    = "0000-00-00T00:00:00+0000"
)

func showVersion() {
	fmt.Printf("airports-csv-to-json v%s (%s) %s\n", version, commit[:7], date)
}

func showHelp() {
	showVersion()
	fmt.Println()
	fmt.Println("USAGE")
	fmt.Println("    airports-csv-to-json --csv <csv>")
	fmt.Println()
	fmt.Println("EXAMPLE")
	fmt.Println("    airports-csv-to-json --csv ./airport-data/airports.csv")
	fmt.Println()
}

func main() {
	if len(os.Args) > 1 {
		if "version" == strings.TrimLeft(os.Args[1], "-") || "-V" == os.Args[1] {
			showVersion()
			os.Exit(0)
			return
		}
		if "help" == strings.TrimLeft(os.Args[1], "-") {
			showHelp()
			os.Exit(0)
			return
		}
	}

	if len(os.Args) == 1 {
		showHelp()
		os.Exit(1)
		return
	}

	var csvFile string
	flag.StringVar(&csvFile, "csv", "", "path to CSV file")
	flag.Parse()

	if csvFile == "" {
		showHelp()
		os.Exit(1)
		return
	}

	if err := generate(csvFile, "."); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

const header = "id,airport_name,city,country,iata,icao,latitude,longitude,elevation,utc_offset,_class,timezone"

// The legacy dataset includes local identifiers such as 03N and CN-0.
var identifier = regexp.MustCompile("^[A-Za-z0-9_-]{1,4}$")

func parseAirport(row []string) (Airport, error) {
	a := Airport{CSVRow: row[0], AirportName: row[1], City: row[2], Country: row[3],
		IATA: row[4], ICAO: row[5], Class: row[10], Timezone: row[11]}
	if !identifier.MatchString(a.ICAO) {
		return a, fmt.Errorf("invalid identifier %q", a.ICAO)
	}
	var err error
	a.Latitude, err = strconv.ParseFloat(row[6], 64)
	if err != nil || math.IsNaN(a.Latitude) || math.Abs(a.Latitude) > 90 {
		return a, fmt.Errorf("invalid latitude %q", row[6])
	}
	a.Longitude, err = strconv.ParseFloat(row[7], 64)
	if err != nil || math.IsNaN(a.Longitude) || math.Abs(a.Longitude) > 180 {
		return a, fmt.Errorf("invalid longitude %q", row[7])
	}
	a.Elevation, err = strconv.Atoi(row[8])
	if err != nil {
		return a, fmt.Errorf("invalid elevation %q", row[8])
	}
	a.UTCOffset, err = strconv.ParseFloat(row[9], 64)
	if err != nil || math.IsNaN(a.UTCOffset) || math.Abs(a.UTCOffset) > 14 {
		return a, fmt.Errorf("invalid UTC offset %q", row[9])
	}
	return a, nil
}

// Keep old endpoint names available after an airport changes its identifier.
var legacyPaths = map[string]string{"kdjt": "kpbi"}

func generate(csvFile, dir string) error {
	file, err := os.Open(csvFile)
	if err != nil {
		return err
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.FieldsPerRecord = 12
	rows, err := reader.ReadAll()
	if err != nil {
		return err
	}
	if len(rows) == 0 || strings.Join(rows[0], ",") != header {
		return fmt.Errorf("expected CSV header %s", header)
	}

	// Validate the entire input before replacing any published files.
	var airports []Airport
	var skipped strings.Builder
	seen := map[string]bool{}
	for i, row := range rows[1:] {
		if row[5] == "" {
			fmt.Fprintf(&skipped, "record %d (id %s): missing identifier\n", i+2, row[0])
			continue
		}
		a, err := parseAirport(row)
		if err != nil {
			return fmt.Errorf("record %d: %w", i+2, err)
		}
		code := strings.ToLower(a.ICAO)
		if seen[code] {
			return fmt.Errorf("record %d: duplicate identifier %s", i+2, code)
		}
		seen[code] = true
		airports = append(airports, a)
	}
	if len(airports) == 0 {
		return fmt.Errorf("no airports with identifiers")
	}
	runways, err := readInventory(filepath.Join(dir, "ui", "runways.json"))
	if err != nil {
		return err
	}
	charts, err := readInventory(filepath.Join(dir, "airport-data", "charts.json"))
	if err != nil {
		return err
	}
	out := filepath.Join(dir, "icao")
	if err := os.MkdirAll(out, 0755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "errors.log"), []byte(skipped.String()), 0644); err != nil {
		return err
	}
	for _, a := range airports {
		code := strings.ToLower(a.ICAO)
		id := strings.ToUpper(code)
		detail := AirportDetail{Airport: a, Runways: runways[id], Charts: charts[id]}
		if err := writeJSON(filepath.Join(out, code+".json"), detail); err != nil {
			return err
		}
		if old := legacyPaths[code]; old != "" && !seen[old] {
			if err := writeJSON(filepath.Join(out, old+".json"), detail); err != nil {
				return err
			}
		}
	}
	if err := writeJSON(filepath.Join(dir, "icao.json"), airports); err != nil {
		return err
	}
	fmt.Printf("Wrote %d airports. Skipped %d records without identifiers (see errors.log).\n", len(airports), len(rows)-1-len(airports))
	return nil
}

func readInventory(path string) (map[string]json.RawMessage, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		// Standalone CSV conversions have no supplemental data.
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var records map[string]json.RawMessage
	if err := json.Unmarshal(data, &records); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return records, nil
}

func writeJSON(path string, value interface{}) error {
	data, err := json.MarshalIndent(value, "", "    ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}
