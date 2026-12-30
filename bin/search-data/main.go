// Build optional search hints from an OurAirports snapshot.
package main

import (
	"encoding/csv"
	"encoding/json"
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

func main() {
	if len(os.Args) != 3 {
		log.Fatal("usage: go run bin/search-data/main.go airports.csv regions.csv")
	}
	regions := map[string]*Region{}
	for _, r := range read(os.Args[2], "id,code,local_code,name,continent,iso_country,wikipedia_link,keywords") {
		if r[5] == "US" && len(r[2]) == 2 {
			regions[r[2]] = &Region{Name: r[3]}
		}
	}
	source := map[string][]string{}
	for _, a := range read(os.Args[1], "id,ident,type,name,latitude_deg,longitude_deg,elevation_ft,continent,iso_country,iso_region,municipality,scheduled_service,icao_code,iata_code,gps_code,local_code,home_link,wikipedia_link,keywords") {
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
	if err := json.NewEncoder(os.Stdout).Encode(map[string]any{"states": regions, "scheduled": scheduled}); err != nil {
		log.Fatal(err)
	}
}
