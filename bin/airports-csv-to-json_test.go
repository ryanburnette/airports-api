package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPublishedAirports(t *testing.T) {
	runways, err := readInventory("../ui/runways.json")
	if err != nil || len(runways) == 0 {
		t.Fatalf("missing runway inventory: %v", err)
	}
	charts, err := readInventory("../airport-data/charts.json")
	if err != nil || len(charts) == 0 {
		t.Fatalf("missing FAA charts: %v", err)
	}
	data, err := os.ReadFile("../icao.json")
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(data, []byte(`"runways":`)) || bytes.Contains(data, []byte(`"faa_charts":`)) {
		t.Fatal("bulk index must keep its original fields")
	}
	var airports []Airport
	if err := json.Unmarshal(data, &airports); err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob("../icao/*.json")
	if err != nil || len(files) != len(airports)+1 || len(files) == 0 {
		t.Fatalf("%d files for %d records: %v", len(files), len(airports), err)
	}
	seen := map[string]bool{}
	for _, a := range airports {
		code := strings.ToLower(a.ICAO)
		if seen[code] || a.CSVRow == "id" || !identifier.MatchString(code) {
			t.Fatalf("unexpected identifier %q", code)
		}
		seen[code] = true
		raw, err := os.ReadFile("../icao/" + code + ".json")
		if err != nil {
			t.Fatal(err)
		}
		var single Airport
		if err := json.Unmarshal(raw, &single); err != nil || single != a {
			t.Fatalf("%s differs from index: %v", code, err)
		}
		expected, err := json.MarshalIndent(AirportDetail{a, runways[a.ICAO], charts[a.ICAO]}, "", "    ")
		if err != nil || !bytes.Equal(raw, expected) {
			t.Fatalf("%s differs from source inventories: %v", code, err)
		}
	}
	if !seen["kdjt"] || !seen["kevb"] || seen["kpbi"] {
		t.Fatal("expected KDJT and KEVB in the index with KPBI only as an alias")
	}
	current, err := os.ReadFile("../icao/kdjt.json")
	if err != nil {
		t.Fatal(err)
	}
	old, err := os.ReadFile("../icao/kpbi.json")
	if err != nil || string(current) != string(old) {
		t.Fatal("legacy KPBI URL must return the KDJT record")
	}
}

func TestGenerate(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "data.csv")
	const row = "1,Test,City,Country,TST,TEST,12,-30,100,5.75,A,Asia/Kathmandu\n"
	run := func(input string) error {
		if err := os.WriteFile(path, []byte(input), 0600); err != nil {
			t.Fatal(err)
		}
		return generate(path, dir)
	}
	if err := run(header + "\n" + row + strings.Replace(row, ",TEST,", ",,", 1)); err != nil {
		t.Fatal(err)
	}
	index := filepath.Join(dir, "icao.json")
	data, err := os.ReadFile(index)
	if err != nil {
		t.Fatal(err)
	}
	var got []Airport
	if err := json.Unmarshal(data, &got); err != nil || len(got) != 1 || got[0].ICAO != "TEST" || got[0].UTCOffset != 5.75 {
		t.Fatalf("unexpected index %s", data)
	}
	log, err := os.ReadFile(filepath.Join(dir, "errors.log"))
	if err != nil || !strings.Contains(string(log), "record 3") {
		t.Fatalf("missing skipped row: %s", log)
	}
	for _, bad := range []string{"short,row", strings.Replace(row, "TEST", "test", 1), strings.Replace(row, "TEST", "../x", 1), strings.Replace(row, "12", "NaN", 1), strings.Replace(row, "100", "bad", 1)} {
		if err := run(header + "\n" + row + strings.Replace(bad, "TEST", "OTHR", 1)); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
	if err := run(row); err == nil {
		t.Error("accepted missing header")
	}
	after, err := os.ReadFile(index)
	if err != nil || string(after) != string(data) {
		t.Fatal("invalid input changed index")
	}
}
