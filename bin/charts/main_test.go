package main

import (
	"encoding/xml"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestBuild(t *testing.T) {
	const input = `<digital_tpp cycle="2613" from_edate="0901Z  12/24/26" to_edate="0901Z  01/21/27">
 <state_code><city_name>
 <airport_name icao_ident="TEST">
 <record><chart_code>IAP</chart_code><chart_name>Approach</chart_name><pdf_name>TEST.PDF</pdf_name></record>
 <record><chart_code>IAP</chart_code><useraction>D</useraction><pdf_name>DELETED_JOB.PDF</pdf_name></record>
 <record><chart_code>STR</chart_code><chart_name>Arrival</chart_name><pdf_name>ARR.PDF</pdf_name></record>
 <record><chart_code>DP</chart_code><chart_name>Departure</chart_name><pdf_name>DEP.PDF</pdf_name></record>
 <record><chart_code>APD</chart_code><chart_name>Airport diagram</chart_name><pdf_name>APD.PDF</pdf_name></record>
 </airport_name>
 <airport_name icao_ident="SKIP"><record><chart_code>IAP</chart_code></record></airport_name>
 </city_name></state_code></digital_tpp>`
	var source catalog
	if err := xml.Unmarshal([]byte(input), &source); err != nil {
		t.Fatal(err)
	}
	known := map[string]bool{"TEST": true}
	data, err := build(source, known)
	if err != nil {
		t.Fatal(err)
	}
	c := data["TEST"]
	if len(data) != 1 || c == nil || len(c.Approaches) != 1 || len(c.Arrivals) != 1 || len(c.Departures) != 1 || len(c.Diagrams) != 1 {
		t.Fatalf("unexpected catalog: %+v", c)
	}
	if c.Until.Format("2006-01-02T15:04Z") != "2027-01-21T09:01Z" || c.Approaches[0].URL != "https://aeronav.faa.gov/d-tpp/2613/TEST.PDF" {
		t.Fatalf("wrong cycle data: %+v", c)
	}
	source.Until = source.From
	if _, err := build(source, known); err == nil {
		t.Fatal("accepted invalid cycle dates")
	}
}

func TestRefresh(t *testing.T) {
	now := time.Date(2027, 1, 21, 9, 1, 0, 0, time.UTC)
	previous := map[string]*charts{"TEST": {Cycle: "2613", From: now.AddDate(0, 0, -28), Until: now, Approaches: []chart{{Name: "old"}}}}
	known := map[string]bool{"TEST": true}
	const listing = `<a href="/d-tpp/2702/">future</a><a HREF="/d-tpp/2613/">old</a><a href="/d-tpp/2701/">current</a>`
	const xmlData = `<digital_tpp cycle="2701" from_edate="0901Z  01/21/27" to_edate="0901Z  02/18/27">
	<state_code><city_name><airport_name icao_ident="TEST">
	<record><chart_code>IAP</chart_code><chart_name>New</chart_name><pdf_name>TEST.PDF</pdf_name></record>
	</airport_name></city_name></state_code></digital_tpp>`
	unchanged, err := refresh(now.Add(-time.Second), previous, known, func(string) ([]byte, error) { t.Fatal("download before expiry"); return nil, nil })
	if err != nil || unchanged != nil {
		t.Fatal("expected a no-op before expiry")
	}
	for _, tc := range []struct {
		name, body string
		ok         bool
	}{
		{"rollover", xmlData, true},
		{"wrong cycle", strings.Replace(xmlData, "2701", "2702", 1), false},
		{"future", strings.Replace(xmlData, "01/21/27", "01/22/27", 1), false},
		{"expired", strings.ReplaceAll(xmlData, "/27", "/26"), false},
		{"truncated", xmlData[:100], false},
		{"empty", strings.Replace(xmlData, "TEST", "SKIP", 1), false},
		{"lost coverage", xmlData, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.name == "lost coverage" {
				previous["OTHER"] = previous["TEST"]
				defer delete(previous, "OTHER")
			}
			next, err := refresh(now, previous, known, func(url string) ([]byte, error) {
				switch url {
				case directory:
					return []byte(listing), nil
				case directory + "2701/xml_data/d-TPP_Metafile.xml":
					return []byte(tc.body), nil
				default:
					return nil, fmt.Errorf("unexpected URL: %s", url)
				}
			})
			if !tc.ok {
				if err == nil {
					t.Fatal("invalid cycle accepted")
				}
				return
			}
			if err != nil || next["TEST"] == nil || next["TEST"].Cycle != "2701" {
				t.Fatalf("unexpected refresh: %v %v", next, err)
			}
		})
	}
}
