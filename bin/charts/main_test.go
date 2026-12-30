package main

import (
	"encoding/xml"
	"testing"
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
