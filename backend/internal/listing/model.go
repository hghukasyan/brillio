package listing

import (
	"encoding/json"
	"strconv"
	"time"
)

// Listing is one MLS feed record. Identity is (Source, ID) — ID is unique per source only.
type Listing struct {
	ID          string  `json:"id"`
	Source      string  `json:"source"`
	Address     string  `json:"address"`
	City        string  `json:"city"`
	State       string  `json:"state"`
	Zip         string  `json:"zip"`
	Price       float64 `json:"price"`
	Bedrooms    int     `json:"bedrooms"`
	Bathrooms   float64 `json:"bathrooms"`
	Sqft        int     `json:"sqft"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	ListedDate  Date    `json:"listedDate"`
	Status      string  `json:"status"`
	Description string  `json:"description"`
}

// Result is a listing with a presentation score (rounded). Ranking uses full precision internally.
type Result struct {
	Listing
	RelevanceScore float64 `json:"relevanceScore"`
}

type SearchParams struct {
	MinPrice     *float64
	MaxPrice     *float64
	MinBedrooms  *int
	City         string
	Keyword      string
	TargetBudget float64
	Page         int
	PageSize     int
}

type SearchResponse struct {
	Results      []Result `json:"results"`
	Page         int      `json:"page"`
	PageSize     int      `json:"pageSize"`
	TotalResults int      `json:"totalResults"`
	TotalPages   int      `json:"totalPages"`
}

// Date is a calendar day (YYYY-MM-DD) in JSON.
type Date struct{ time.Time }

func (d *Date) UnmarshalJSON(b []byte) error {
	s, err := strconv.Unquote(string(b))
	if err != nil {
		return err
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return err
	}
	d.Time = t
	return nil
}

func (d Date) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.Format("2006-01-02"))
}
