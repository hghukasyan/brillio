package listing

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type listingID struct {
	Source string
	ID     string
}

// Load reads and validates listings from a JSON file.
// Duplicate (source, id) pairs are rejected. Same address across sources is allowed
// (listing identity ≠ physical property identity). Status is not filtered.
func Load(path string) ([]Listing, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read listings %q: %w", path, err)
	}
	return ParseDataset(raw)
}

// ParseDataset validates a JSON listing array in place and returns it.
func ParseDataset(raw []byte) ([]Listing, error) {
	var listings []Listing
	if err := json.Unmarshal(raw, &listings); err != nil {
		return nil, fmt.Errorf("parse listings JSON: %w", err)
	}

	seen := make(map[listingID]struct{}, len(listings))
	for i := range listings {
		l := &listings[i]
		if err := validateListing(i, *l); err != nil {
			return nil, err
		}
		key := listingID{Source: l.Source, ID: l.ID}
		if _, ok := seen[key]; ok {
			return nil, fmt.Errorf("listing[%d]: duplicate identity source=%q id=%q", i, l.Source, l.ID)
		}
		seen[key] = struct{}{}
	}
	return listings, nil
}

func validateListing(i int, l Listing) error {
	prefix := fmt.Sprintf("listing[%d]", i)
	if strings.TrimSpace(l.ID) == "" {
		return fmt.Errorf("%s: id is required", prefix)
	}
	if strings.TrimSpace(l.Source) == "" {
		return fmt.Errorf("%s: source is required", prefix)
	}
	if strings.TrimSpace(l.Address) == "" {
		return fmt.Errorf("%s: address is required", prefix)
	}
	if strings.TrimSpace(l.City) == "" {
		return fmt.Errorf("%s: city is required", prefix)
	}
	if !isFinite(l.Price) || l.Price < 0 {
		return fmt.Errorf("%s: price must be a finite number >= 0", prefix)
	}
	if l.Bedrooms < 0 {
		return fmt.Errorf("%s: bedrooms must be >= 0", prefix)
	}
	if !isFinite(l.Bathrooms) || l.Bathrooms < 0 {
		return fmt.Errorf("%s: bathrooms must be a finite number >= 0", prefix)
	}
	if l.Sqft < 0 {
		return fmt.Errorf("%s: sqft must be >= 0", prefix)
	}
	if !isFinite(l.Latitude) || !isFinite(l.Longitude) {
		return fmt.Errorf("%s: latitude/longitude must be finite", prefix)
	}
	if l.ListedDate.IsZero() {
		return fmt.Errorf("%s: listedDate is required", prefix)
	}
	switch l.Status {
	case "active", "pending", "sold":
	default:
		return fmt.Errorf("%s: status must be active|pending|sold", prefix)
	}
	return nil
}
