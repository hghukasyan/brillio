package listing

// totalPages returns ceil(total/pageSize) for positive totals and page sizes.
func totalPages(total, pageSize int) int {
	if total <= 0 || pageSize <= 0 {
		return 0
	}
	return 1 + (total-1)/pageSize
}

// pageBounds returns [start, end) for a validated page/pageSize, or empty if out of range.
// Checks page against totalPages before multiplying to avoid int overflow panics.
func pageBounds(total, page, pageSize int) (start, end int) {
	pages := totalPages(total, pageSize)
	if total == 0 || pages == 0 || page < 1 || page > pages {
		return 0, 0
	}
	start = (page - 1) * pageSize
	n := pageSize
	if rem := total - start; rem < n {
		n = rem
	}
	return start, start + n
}
