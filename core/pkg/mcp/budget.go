package mcp

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// Response budget.
//
// Findings and topology payloads in a real engagement are large enough to end
// a conversation on the first tool call. Every list tool therefore caps its
// page, and every response is measured before it is returned.
//
// When something is cut the agent is told so explicitly. A silently truncated
// result is worse than a large one: the model reasons confidently over a
// partial picture and has no way to know it should narrow the filter.
const (
	// DefaultPageSize is what a list tool returns when the caller does not
	// ask for a size.
	DefaultPageSize = 25
	// MaxPageSize is the ceiling regardless of what the caller asks for.
	MaxPageSize = 50
	// MaxResponseBytes bounds the encoded payload of a single tool result.
	MaxResponseBytes = 60 * 1024
)

// clampPageSize normalizes a caller-supplied limit.
func clampPageSize(requested int) int {
	if requested <= 0 {
		return DefaultPageSize
	}
	if requested > MaxPageSize {
		return MaxPageSize
	}
	return requested
}

// page is the envelope every list tool returns. Notes is where truncation and
// other "you are not seeing everything" facts are surfaced, in prose, because
// that is what the model actually reads.
type page[T any] struct {
	Items      []T      `json:"items"`
	Returned   int      `json:"returned"`
	NextCursor string   `json:"nextCursor,omitempty"`
	Notes      []string `json:"notes,omitempty"`
}

// encodeResult is the single encoder for every tool response.
//
// It has to be the same one fit measures with. It previously was not — fit
// measured compact JSON while the dispatcher sent indented — so a fitted page
// went out about a third larger than the budget it had just been trimmed to.
// Sharing one function is what stops that drifting apart again.
//
// Compact rather than indented: whitespace is pure token cost to a model, and
// nothing reads these by eye. And without HTML escaping, which json.Marshal
// does by default: < > & went out as six-byte \u003c sequences, in command
// output, markup and paths, read by no browser. The text is a string inside
// the JSON-RPC reply, which the SDK encodes again on its own terms.
func encodeResult(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), nil
}

// fit trims a page until its encoded form is within MaxResponseBytes, and says
// what it dropped.
//
// Halving finds a size that fits in O(log n) encodes; a binary search between
// the last failing and first passing sizes then recovers the rows the halving
// threw away — a page one row over budget used to lose half its rows.
func fit[T any](p page[T]) (page[T], error) {
	original := len(p.Items)
	fits := func(n int) (bool, error) {
		trial := p
		trial.Items = p.Items[:n]
		encoded, err := encodeResult(trial)
		if err != nil {
			return false, fmt.Errorf("failed to encode result: %w", err)
		}
		return len(encoded) <= MaxResponseBytes, nil
	}

	ok, err := fits(original)
	if err != nil {
		return p, err
	}
	if !ok {
		lo, hi := 0, original // lo fits (empty always does), hi does not
		for n := original / 2; n > 0; n /= 2 {
			ok, err := fits(n)
			if err != nil {
				return p, err
			}
			if ok {
				lo = n
				break
			}
			hi = n
		}
		for hi-lo > 1 {
			mid := (lo + hi) / 2
			ok, err := fits(mid)
			if err != nil {
				return p, err
			}
			if ok {
				lo = mid
			} else {
				hi = mid
			}
		}
		p.Items = p.Items[:lo]
	}

	if len(p.Items) < original {
		p.Notes = append(p.Notes, fmt.Sprintf(
			"Truncated to fit the response budget: %d of %d results shown. Narrow the filter or page with the cursor.",
			len(p.Items), original))
	}
	p.Returned = len(p.Items)
	return p, nil
}

// newPage builds and fits a page in one step.
func newPage[T any](items []T, nextCursor string, notes ...string) (page[T], error) {
	return fit(page[T]{Items: items, NextCursor: nextCursor, Notes: notes})
}

// listCut is one list of a single record's view that fitView may shorten:
// its name for the note, its length, and how to show its first k rows.
type listCut struct {
	name string
	n    int
	keep func(k int)
}

// cut builds a listCut over a slice field of a view. keep re-slices the
// original, so a search may grow the list back as well as shorten it.
func cut[T any](name string, list *[]T) listCut {
	all := *list
	return listCut{name: name, n: len(all), keep: func(k int) { *list = all[:k] }}
}

// fitNoteRoom is left in the budget for the notes fitView returns.
const fitNoteRoom = 1024

// fitView shortens a single record's lists, in the order given, until the
// view (a pointer, which keep changes) is within the response budget, and
// says what it cut.
//
// Pages are fitted row by row (fit); one record was not, and some carry lists
// with no bound of their own: a host's logins from an import of a megabyte, a
// credential's comments. A view past the budget is cut where it is longest
// and least needed, and the agent told, as a page's truncation is told.
// Secret material and scalar fields are never cut: only the lists named.
func fitView(view any, lists ...listCut) ([]string, error) {
	size := func() (int, error) {
		encoded, err := encodeResult(view)
		return len(encoded), err
	}
	var notes []string
	for _, l := range lists {
		n, err := size()
		if err != nil {
			return nil, fmt.Errorf("failed to encode result: %w", err)
		}
		if n <= MaxResponseBytes-fitNoteRoom {
			break
		}
		lo, hi := 0, l.n // the most rows known to fit, and the fewest known not to
		for hi-lo > 1 {
			mid := (lo + hi) / 2
			l.keep(mid)
			if n, err = size(); err != nil {
				return nil, fmt.Errorf("failed to encode result: %w", err)
			}
			if n <= MaxResponseBytes-fitNoteRoom {
				lo = mid
			} else {
				hi = mid
			}
		}
		l.keep(lo)
		if lo < l.n {
			notes = append(notes, fmt.Sprintf("%s: %d of %d shown, to fit the response budget.", l.name, lo, l.n))
		}
	}
	return notes, nil
}

// connectionPage builds a list tool's page from rows read off a connection,
// cursors[i] being the cursor of the edge items[i] came from, with the next
// cursor after the last row fit kept (cursorAfter).
func connectionPage[T any](items []T, cursors []string, endCursor string, notes ...string) (page[T], error) {
	p, err := newPage(items, endCursor, notes...)
	if err != nil {
		return p, err
	}
	if len(cursors) == len(items) {
		p.NextCursor = cursorAfter(cursors, p.Returned, p.NextCursor)
	}
	return p, nil
}

// cursorAfter is where the next page starts once a page of rows (cursors, a
// row's each) is fitted to kept of them: after the last row shown. The
// resolver's next is after the last row it read, and the rows fit cut were
// never read again, by an agent paging on as the truncation note told it
// to; a cut last page had no next page at all. A first row too large to
// show alone is passed, so paging goes on.
//
// Every list tool that pages a resolver's connection goes through it (or
// connectionPage): three reviews found the same skip in three areas.
func cursorAfter(cursors []string, kept int, next string) string {
	if kept >= len(cursors) {
		return next
	}
	return cursors[max(kept, 1)-1]
}
