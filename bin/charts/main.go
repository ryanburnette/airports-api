// Convert the FAA d-TPP chart catalog into a dated reference index.
package main

import (
	"encoding/csv"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"log"
	"os"
	"regexp"
	"strings"
	"time"
)

type catalog struct {
	XMLName  xml.Name `xml:"digital_tpp"`
	Cycle    string   `xml:"cycle,attr"`
	From     string   `xml:"from_edate,attr"`
	Until    string   `xml:"to_edate,attr"`
	Airports []struct {
		ICAO    string `xml:"icao_ident,attr"`
		Records []struct {
			Type   string `xml:"chart_code"`
			Name   string `xml:"chart_name"`
			File   string `xml:"pdf_name"`
			Action string `xml:"useraction"`
		} `xml:"record"`
	} `xml:"state_code>city_name>airport_name"`
}

type chart struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type charts struct {
	Cycle      string    `json:"cycle"`
	From       time.Time `json:"effective_from"`
	Until      time.Time `json:"effective_until"`
	Approaches []chart   `json:"approaches,omitempty"`
	Departures []chart   `json:"departures,omitempty"`
	Arrivals   []chart   `json:"arrivals,omitempty"`
	Diagrams   []chart   `json:"airport_diagrams,omitempty"`
}

func parseDate(value string) (time.Time, error) {
	return time.Parse("1504Z 01/02/06", strings.Join(strings.Fields(value), " "))
}

var pdf = regexp.MustCompile(`^[A-Za-z0-9_-]+[.]PDF$`)

func build(source catalog, known map[string]bool) (map[string]*charts, error) {
	start, err := parseDate(source.From)
	if err != nil {
		return nil, err
	}
	end, err := parseDate(source.Until)
	if err != nil {
		return nil, err
	}
	if !regexp.MustCompile(`^[0-9]{4}$`).MatchString(source.Cycle) || !end.After(start) {
		return nil, fmt.Errorf("invalid chart cycle %q", source.Cycle)
	}
	out := map[string]*charts{}
	for _, a := range source.Airports {
		if a.ICAO == "" || !known[a.ICAO] {
			continue
		}
		group := out[a.ICAO]
		if group == nil {
			group = &charts{Cycle: source.Cycle, From: start, Until: end}
		}
		for _, r := range a.Records {
			if r.Action == "D" {
				continue
			}
			var dest *[]chart
			switch r.Type {
			case "IAP":
				dest = &group.Approaches
			case "DP", "ODP":
				dest = &group.Departures
			case "STR":
				dest = &group.Arrivals
			case "APD":
				dest = &group.Diagrams
			default:
				continue
			}
			if !pdf.MatchString(r.File) || r.Name == "" {
				return nil, fmt.Errorf("invalid chart for %s: %q %q", a.ICAO, r.Name, r.File)
			}
			*dest = append(*dest, chart{r.Name, "https://aeronav.faa.gov/d-tpp/" + source.Cycle + "/" + r.File})
			out[a.ICAO] = group
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no matching chart records")
	}
	return out, nil
}

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: go run bin/charts/main.go d-TPP_Metafile.xml")
	}
	f, err := os.Open("airport-data/airports.csv")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		log.Fatal(err)
	}
	if len(rows) == 0 || len(rows[0]) < 6 || rows[0][5] != "icao" {
		log.Fatal("unexpected airport header")
	}
	known := map[string]bool{}
	for _, row := range rows[1:] {
		known[row[5]] = true
	}
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	var source catalog
	if err := xml.Unmarshal(data, &source); err != nil {
		log.Fatal(err)
	}
	out, err := build(source, known)
	if err != nil {
		log.Fatal(err)
	}
	if err := json.NewEncoder(os.Stdout).Encode(out); err != nil {
		log.Fatal(err)
	}
}
