package provider

import "time"

// Feed coverage is independent of settlement eligibility: all statuses, methods,
// amounts and outlets count toward the merchant-wide API total. Keep the exact
// worker request window fixed, using the same second precision as the wire.
type feedCoverage struct {
	request                           Request
	total                             *int
	count, offset, newIDs, invalidIDs int
	seen                              map[[2]string]Record
}

func newFeedCoverage(request Request) *feedCoverage {
	request.From = request.From.UTC().Truncate(time.Second)
	request.Until = request.Until.UTC().Truncate(time.Second)
	return &feedCoverage{request: request, seen: map[[2]string]Record{}}
}

func (c *feedCoverage) add(page Page) ([]Record, bool, string) {
	c.newIDs, c.invalidIDs = 0, 0
	if !c.request.From.Before(c.request.Until) {
		return nil, false, "search_window_invalid"
	}
	if *page.FilteredTotal < 0 || *page.FilteredTotal > 10000 {
		return nil, false, "search_total_out_of_bounds"
	}
	if c.total != nil && *c.total != *page.FilteredTotal {
		return nil, false, "search_total_changed"
	}
	total := *page.FilteredTotal
	c.total = &total
	unique := []Record{}
	for _, r := range page.Records {
		if !ValidID(r.ID) {
			c.invalidIDs++
		}
		if !ValidID(r.ID) || !ValidID(r.SourceMerchantID) || r.RawTime == "" || r.ReceivedAt.IsZero() {
			return nil, false, "search_record_invalid"
		}
		// Hash/provenance describes the page, not record content. The same record
		// may legitimately occur on two pages with different body hashes.
		comparable := r
		comparable.Evidence = Provenance{}
		key := [2]string{r.SourceMerchantID, r.ID}
		if previous, ok := c.seen[key]; ok {
			if previous != comparable {
				return nil, false, "search_record_conflict"
			}
			continue
		}
		c.seen[key] = comparable
		c.newIDs++
		unique = append(unique, r)
		// The API request has merchant_ids but no store filter. Including the
		// request end instant follows the portal's inclusive filter boundary;
		// individual payment expiry remains exclusive in the settlement worker.
		if r.SourceMerchantID == c.request.SourceMerchantID && !r.ReceivedAt.Before(c.request.From) && !r.ReceivedAt.After(c.request.Until) {
			c.count++
		}
	}
	if c.count > total {
		return nil, false, "search_coverage_exceeds_total"
	}
	if c.count == total {
		return unique, true, ""
	}
	if len(page.Records) == 0 {
		return nil, false, "search_empty_before_total"
	}
	if c.newIDs == 0 {
		return nil, false, "search_no_progress"
	}
	return unique, false, ""
}
