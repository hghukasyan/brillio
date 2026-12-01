package listing

import (
	"cmp"
	"slices"
	"strings"
	"time"
)

// ranked stores only an index into the immutable listings slice plus full-precision score.
type ranked struct {
	index int
	score float64
}

// Search filters, ranks, and paginates listings.
// asOf defaults to today UTC when zero. Future listed dates get age 0 for recency.
func Search(listings []Listing, p SearchParams, asOf time.Time) (SearchResponse, error) {
	if err := ValidateParams(&p); err != nil {
		return SearchResponse{}, err
	}
	if asOf.IsZero() {
		asOf = time.Now().UTC()
	}
	asOf = day(asOf)
	keyword := strings.ToLower(p.Keyword)

	matched := make([]ranked, 0, len(listings))
	for i := range listings {
		l := &listings[i]
		if !match(l, p, keyword) {
			continue
		}
		matched = append(matched, ranked{
			index: i,
			score: Relevance(l.Price, day(l.ListedDate.Time), asOf, p.TargetBudget),
		})
	}

	slices.SortFunc(matched, func(a, b ranked) int {
		if c := cmp.Compare(b.score, a.score); c != 0 {
			return c
		}
		la, lb := &listings[a.index], &listings[b.index]
		if c := cmp.Compare(lb.ListedDate.Unix(), la.ListedDate.Unix()); c != 0 {
			return c
		}
		if c := cmp.Compare(la.Source, lb.Source); c != 0 {
			return c
		}
		return cmp.Compare(la.ID, lb.ID)
	})

	total := len(matched)
	pages := totalPages(total, p.PageSize)
	start, end := pageBounds(total, p.Page, p.PageSize)

	pageItems := make([]Result, 0, end-start)
	for _, item := range matched[start:end] {
		pageItems = append(pageItems, Result{
			Listing:        listings[item.index],
			RelevanceScore: roundScore(item.score),
		})
	}

	return SearchResponse{
		Results:      pageItems,
		Page:         p.Page,
		PageSize:     p.PageSize,
		TotalResults: total,
		TotalPages:   pages,
	}, nil
}

func match(l *Listing, p SearchParams, keywordLower string) bool {
	if p.MinPrice != nil && l.Price < *p.MinPrice {
		return false
	}
	if p.MaxPrice != nil && l.Price > *p.MaxPrice {
		return false
	}
	if p.MinBedrooms != nil && l.Bedrooms < *p.MinBedrooms {
		return false
	}
	if p.City != "" && !strings.EqualFold(l.City, p.City) {
		return false
	}
	if keywordLower != "" && !strings.Contains(strings.ToLower(l.Description), keywordLower) {
		return false
	}
	return true
}

func day(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
