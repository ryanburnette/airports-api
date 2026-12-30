// Convert the FAA d-TPP chart catalog into a dated reference index.
package main

import (
	"encoding/csv"
	"encoding/json"
	"encoding/xml"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"sort"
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

var cycleID = regexp.MustCompile(`^[0-9]{4}$`)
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
	if !cycleID.MatchString(source.Cycle) || !end.After(start) {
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
			*dest = append(*dest, chart{r.Name, directory + source.Cycle + "/" + r.File})
			out[a.ICAO] = group
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no matching chart records")
	}
	return out, nil
}

const directory = "https://aeronav.faa.gov/d-tpp/"

func download(url string) ([]byte, error) {
	client := http.Client{Timeout: 90 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", url, resp.Status)
	}
	const limit = 64 << 20
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if len(body) > limit {
		return nil, fmt.Errorf("%s exceeds size limit", url)
	}
	return body, err
}

func chartCount(data map[string]*charts) int {
	n := 0
	for _, c := range data {
		n += len(c.Approaches) + len(c.Departures) + len(c.Arrivals) + len(c.Diagrams)
	}
	return n
}

// The directory includes prepublished cycles. Only the XML window determines
// which edition is effective. Never promote a future or older catalog.
func refresh(now time.Time, previous map[string]*charts, known map[string]bool, fetch func(string) ([]byte, error)) (map[string]*charts, error) {
	var old *charts
	for _, c := range previous {
		if c == nil || c.From.IsZero() || !c.Until.After(c.From) || !cycleID.MatchString(c.Cycle) {
			return nil, fmt.Errorf("invalid installed chart metadata")
		}
		if old != nil && (c.Cycle != old.Cycle || !c.From.Equal(old.From) || !c.Until.Equal(old.Until)) {
			return nil, fmt.Errorf("mixed installed chart cycles")
		}
		old = c
	}
	if old == nil || now.Before(old.From) {
		return nil, fmt.Errorf("missing or future installed chart cycle")
	}
	if now.Before(old.Until) {
		log.Printf("cycle %s is effective until %s", old.Cycle, old.Until)
		return nil, nil
	}
	listing, err := fetch(directory)
	if err != nil {
		return nil, err
	}
	links := regexp.MustCompile(`(?i)href=["']/d-tpp/([0-9]{4})/["']`).FindAllSubmatch(listing, -1)
	var ids []string
	for _, m := range links {
		if id := string(m[1]); id > old.Cycle {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	for _, id := range ids {
		data, err := fetch(directory + id + "/xml_data/d-TPP_Metafile.xml")
		if err != nil {
			return nil, err
		}
		var source catalog
		if err := xml.Unmarshal(data, &source); err != nil {
			return nil, err
		}
		if source.Cycle != id {
			return nil, fmt.Errorf("expected cycle %s, got %s", id, source.Cycle)
		}
		next, err := build(source, known)
		if err != nil {
			return nil, err
		}
		var sample *charts
		for _, c := range next {
			sample = c
			break
		}
		if now.Before(sample.From) || !now.Before(sample.Until) {
			continue
		}
		// A truncated or reformatted feed can still be valid XML.
		if len(next)*10 < len(previous)*9 || chartCount(next)*10 < chartCount(previous)*9 {
			return nil, fmt.Errorf("cycle %s lost over 10%% of airports or chart entries; review manually", id)
		}
		log.Printf("cycle %s: %d airports and %d charts", id, len(next), chartCount(next))
		return next, nil
	}
	return nil, fmt.Errorf("no effective FAA cycle after %s at %s", old.Cycle, now)
}

func main() {
	update := flag.Bool("refresh", false, "write the next effective FAA catalog to stdout, or nothing if current")
	flag.Parse()
	if (*update && flag.NArg() != 0) || (!*update && flag.NArg() != 1) {
		log.Fatal("usage: go run bin/charts/main.go [-refresh | d-TPP_Metafile.xml]")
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
	var out map[string]*charts
	if *update {
		data, err := os.ReadFile("airport-data/charts.json")
		if err != nil {
			log.Fatal(err)
		}
		var previous map[string]*charts
		if err := json.Unmarshal(data, &previous); err != nil {
			log.Fatal(err)
		}
		out, err = refresh(time.Now().UTC(), previous, known, download)
		if err != nil {
			log.Fatal(err)
		}
		if out == nil {
			return
		}
	} else {
		data, err := os.ReadFile(flag.Arg(0))
		if err != nil {
			log.Fatal(err)
		}
		var source catalog
		if err := xml.Unmarshal(data, &source); err != nil {
			log.Fatal(err)
		}
		out, err = build(source, known)
		if err != nil {
			log.Fatal(err)
		}
	}
	if err := json.NewEncoder(os.Stdout).Encode(out); err != nil {
		log.Fatal(err)
	}
}
