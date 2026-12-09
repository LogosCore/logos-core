package resolver

import "github.com/logoscore/logos-core/core/pkg/pagination"

// forwardPage is the page info of a list read forward (first/after): next
// is where the following page starts ("" on the last), after where this
// one did.
func forwardPage(next, after string) *pagination.PageInfo {
	p := &pagination.PageInfo{HasNextPage: next != "", HasPreviousPage: after != ""}
	if next != "" {
		p.EndCursor = &next
	}
	return p
}

// backwardPage is the page info of a list read newest first (last/before):
// older is where the next (older) page starts (nil on the oldest).
func backwardPage(older *string) *pagination.PageInfo {
	p := &pagination.PageInfo{HasPreviousPage: older != nil && *older != ""}
	if p.HasPreviousPage {
		p.StartCursor = older
	}
	return p
}
