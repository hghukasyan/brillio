package listing

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestValidateListingBranches(t *testing.T) {
	valid := Listing{
		ID: "1", Source: "A", Address: "x", City: "c", State: "VA", Zip: "1",
		Price: 1, Bedrooms: 1, Bathrooms: 1, Sqft: 1, Latitude: 1, Longitude: 1,
		ListedDate: Date{Time: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)},
		Status:     "active", Description: "d",
	}
	cases := []func(Listing) Listing{
		func(l Listing) Listing { l.Source = ""; return l },
		func(l Listing) Listing { l.Address = ""; return l },
		func(l Listing) Listing { l.City = ""; return l },
		func(l Listing) Listing { l.Price = -1; return l },
		func(l Listing) Listing { l.Bedrooms = -1; return l },
		func(l Listing) Listing { l.Bathrooms = -1; return l },
		func(l Listing) Listing { l.Sqft = -1; return l },
		func(l Listing) Listing { l.Latitude = math.NaN(); return l },
		func(l Listing) Listing { l.ListedDate = Date{}; return l },
		func(l Listing) Listing { l.Status = "nope"; return l },
	}
	for i, mut := range cases {
		bad, _ := json.Marshal([]Listing{mut(valid)})
		if _, err := ParseDataset(bad); err == nil {
			t.Fatalf("case %d expected error", i)
		}
	}
}

func TestLoadMissingFileAndMarshalDate(t *testing.T) {
	_, err := Load(filepath.Join(t.TempDir(), "missing.json"))
	if err == nil || !strings.Contains(err.Error(), "read listings") {
		t.Fatalf("got %v", err)
	}
	d := Date{Time: time.Date(2026, 2, 3, 0, 0, 0, 0, time.UTC)}
	b, err := json.Marshal(d)
	if err != nil || string(b) != `"2026-02-03"` {
		t.Fatalf("%s %v", b, err)
	}
	var d2 Date
	if err := json.Unmarshal([]byte(`"bad"`), &d2); err == nil {
		t.Fatal("expected parse error")
	}
}

func TestLoadInvalidJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(path, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := Load(path)
	if err == nil {
		t.Fatal("expected parse error")
	}
}
