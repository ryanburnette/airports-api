// Build search hints or a runway inventory from an OurAirports snapshot.
package main

import (
	"encoding/csv"
	"encoding/json"
	"flag"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
)

func read(path string, header string) [][]string {
	file, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	rows, err := csv.NewReader(file).ReadAll()
	if err != nil {
		log.Fatal(err)
	}
	if len(rows) == 0 || strings.Join(rows[0], ",") != header {
		log.Fatal("unexpected columns in ", path)
	}
	return rows[1:]
}

func number(s string) float64 {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		log.Fatal(err)
	}
	return v
}

type Region struct {
	Name  string   `json:"name"`
	Codes []string `json:"codes"`
}

type Runway struct {
	Low     string `json:"le_ident"`
	High    string `json:"he_ident"`
	Length  *int   `json:"length_ft"`
	Width   *int   `json:"width_ft"`
	Surface string `json:"surface"`
}

func feet(s string) *int {
	if s == "" || s == "0" {
		return nil
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 0 {
		log.Fatalf("invalid runway dimension %q", s)
	}
	return &n
}

func runways(path string, codes map[string]string) map[string][]Runway {
	result := map[string][]Runway{}
	for _, r := range read(path, "id,airport_ref,airport_ident,length_ft,width_ft,surface,lighted,closed,le_ident,le_latitude_deg,le_longitude_deg,le_elevation_ft,le_heading_degT,le_displaced_threshold_ft,he_ident,he_latitude_deg,he_longitude_deg,he_elevation_ft,he_heading_degT,he_displaced_threshold_ft") {
		// airport_ident can retain an old code (KPBI). Join on airport_ref.
		code := codes[r[1]]
		if code == "" || r[7] != "0" || r[8] == "" || r[14] == "" {
			continue
		}
		result[code] = append(result[code], Runway{r[8], r[14], feet(r[3]), feet(r[4]), r[5]})
	}
	return result
}

func main() {
	inventory := flag.Bool("runways", false, "read runways.csv instead of regions.csv")
	flag.Parse()
	if flag.NArg() != 2 {
		log.Fatal("usage: go run bin/search-data/main.go [-runways] airports.csv regions-or-runways.csv")
	}
	regions := map[string]*Region{}
	if !*inventory {
		for _, r := range read(flag.Arg(1), "id,code,local_code,name,continent,iso_country,wikipedia_link,keywords") {
			if r[5] == "US" && len(r[2]) == 2 {
				regions[r[2]] = &Region{Name: r[3]}
			}
		}
	}
	source := map[string][]string{}
	for _, a := range read(flag.Arg(0), "id,ident,type,name,latitude_deg,longitude_deg,elevation_ft,continent,iso_country,iso_region,municipality,scheduled_service,icao_code,iata_code,gps_code,local_code,home_link,wikipedia_link,keywords") {
		if a[2] == "closed" {
			continue
		}
		code := a[12]
		if code == "" && a[8] == "US" {
			code = a[1]
		}
		if _, exists := source[code]; exists {
			source[code] = nil
		} else {
			source[code] = a
		}
	}
	var scheduled []string
	codes := map[string]string{}
	for _, r := range read("airport-data/airports.csv", "id,airport_name,city,country,iata,icao,latitude,longitude,elevation,utc_offset,_class,timezone") {
		code := r[5]
		a := source[code]
		if code == "" || a == nil {
			continue
		}
		lat := number(r[6])
		distance := 111 * math.Hypot(lat-number(a[4]), (number(r[7])-number(a[5]))*math.Cos(lat*math.Pi/180))
		if distance > 5 {
			continue
		}
		codes[a[0]] = code
		if a[11] == "yes" {
			scheduled = append(scheduled, code)
		}
		if strings.HasPrefix(a[9], "US-") {
			if region := regions[strings.TrimPrefix(a[9], "US-")]; region != nil {
				region.Codes = append(region.Codes, code)
			}
		}
	}
	for abbr, r := range regions {
		if len(r.Codes) == 0 {
			delete(regions, abbr)
		}
	}
	var output any = map[string]any{"states": regions, "scheduled": scheduled}
	if *inventory {
		output = runways(flag.Arg(1), codes)
	}
	if err := json.NewEncoder(os.Stdout).Encode(output); err != nil {
		log.Fatal(err)
	}
}
