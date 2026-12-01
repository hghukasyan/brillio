package listing

import (
	"strings"
	"testing"
)

func TestLoadSampleDataset(t *testing.T) {
	listings, err := Load("../../../sample_listings.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(listings) != 12 {
		t.Fatalf("got %d", len(listings))
	}
}

func TestParseDatasetRejectsDuplicatesAndBadFields(t *testing.T) {
	_, err := ParseDataset([]byte(`[{"id":"1","source":"A","address":"x","city":"c","state":"VA","zip":"1","price":1,"bedrooms":1,"bathrooms":1,"sqft":1,"latitude":1,"longitude":1,"listedDate":"2026-01-01","status":"active","description":"d"},{"id":"1","source":"A","address":"y","city":"c","state":"VA","zip":"1","price":1,"bedrooms":1,"bathrooms":1,"sqft":1,"latitude":1,"longitude":1,"listedDate":"2026-01-01","status":"active","description":"d"}]`))
	if err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("want duplicate err, got %v", err)
	}

	_, err = ParseDataset([]byte(`[{"id":"","source":"A","address":"x","city":"c","state":"VA","zip":"1","price":1,"bedrooms":1,"bathrooms":1,"sqft":1,"latitude":1,"longitude":1,"listedDate":"2026-01-01","status":"active","description":"d"}]`))
	if err == nil || !strings.Contains(err.Error(), "id") {
		t.Fatalf("want id err, got %v", err)
	}

	// Same id different sources is OK
	out, err := ParseDataset([]byte(`[{"id":"1","source":"A","address":"x","city":"c","state":"VA","zip":"1","price":1,"bedrooms":1,"bathrooms":1,"sqft":1,"latitude":1,"longitude":1,"listedDate":"2026-01-01","status":"pending","description":"d"},{"id":"1","source":"B","address":"x","city":"c","state":"VA","zip":"1","price":1,"bedrooms":1,"bathrooms":1,"sqft":1,"latitude":1,"longitude":1,"listedDate":"2026-01-01","status":"sold","description":"d"}]`))
	if err != nil || len(out) != 2 {
		t.Fatalf("%v %d", err, len(out))
	}
}
