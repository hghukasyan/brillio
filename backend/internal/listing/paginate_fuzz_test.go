package listing

import "testing"

func FuzzPageBounds(f *testing.F) {
	f.Add(12, 1, 10)
	f.Add(0, 1, 10)
	f.Add(100, 999999, 100)
	f.Fuzz(func(t *testing.T, total, page, pageSize int) {
		if page < 1 || pageSize < 1 || pageSize > MaxPageSize || total < 0 {
			return
		}
		pages := totalPages(total, pageSize)
		start, end := pageBounds(total, page, pageSize)
		if start < 0 || end < start || end > total {
			t.Fatalf("invalid bounds total=%d page=%d size=%d => [%d,%d)", total, page, pageSize, start, end)
		}
		if total == 0 {
			if pages != 0 || start != 0 || end != 0 {
				t.Fatalf("empty dataset pages=%d bounds=[%d,%d)", pages, start, end)
			}
			return
		}
		wantPages := 1 + (total-1)/pageSize
		if pages != wantPages {
			t.Fatalf("totalPages=%d want %d", pages, wantPages)
		}
		if page > pages {
			if start != 0 || end != 0 {
				t.Fatalf("out-of-range page should be empty")
			}
			return
		}
		wantLen := pageSize
		if rem := total - start; rem < wantLen {
			wantLen = rem
		}
		if end-start != wantLen {
			t.Fatalf("page len=%d want %d", end-start, wantLen)
		}
	})
}
