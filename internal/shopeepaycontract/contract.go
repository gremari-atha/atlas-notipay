// Package shopeepaycontract is the offline investigation/replay tool. It shares
// strict wire decoding with the HTTP adapter, not production settlement policy.
package shopeepaycontract

import (
	"atlas-notipay/internal/shopeepaywire"
	"strings"
)

// Aliases preserve the probe interface and its independent evidence metadata.
type Evidence = shopeepaywire.Evidence
type Page = shopeepaywire.Page
type Rules = shopeepaywire.Rules
type Source = shopeepaywire.Source
type Amount = shopeepaywire.Amount
type Status = shopeepaywire.Status
type Timestamp = shopeepaywire.Timestamp
type Outlet = shopeepaywire.Outlet
type Transaction = shopeepaywire.Transaction
type PageObservation = shopeepaywire.PageObservation

type Report struct {
	Complete     bool          `json:"complete"`
	Hypotheses   Rules         `json:"hypotheses"`
	Failure      string        `json:"failure,omitempty"`
	Transactions []Transaction `json:"transactions,omitempty"`
}

func InspectPage(page Page, rules Rules, namespace string) PageObservation {
	return shopeepaywire.InspectPage(page, rules, namespace)
}

// Replay inspects a finite sequence of sanitized HTTP responses. Completeness
// means only that supplied pages follow the observed cursor/terminal protocol,
// not that a changing provider dataset was a snapshot or a payment was proved.
func Replay(pages []Page, rules Rules, namespace string) Report {
	if strings.TrimSpace(namespace) == "" {
		return Report{Failure: "invalid_source"}
	}
	incomplete := Report{Failure: "incomplete"}
	if len(pages) == 0 || len(pages) > 100 {
		return incomplete
	}
	cursor := ""
	seen := map[string]bool{}
	// The portal capture repeats an opaque cursor while returning new records.
	// Track record identities only for progress, not for payment consumption.
	type recordKey struct{ merchant, outlet, id string }
	seenRecords := map[recordKey]bool{}
	var transactions []Transaction
	for index, page := range pages {
		if page.RequestCursor != cursor {
			return incomplete
		}
		observation := InspectPage(page, rules, namespace)
		if observation.Failure != "" {
			return Report{Failure: observation.Failure}
		}
		progress := false
		for _, tx := range observation.Transactions {
			if tx.ID == "" {
				continue
			}
			key := recordKey{tx.Source.MerchantID, tx.Outlet.ID, tx.ID}
			if !seenRecords[key] {
				progress = true
				seenRecords[key] = true
			}
		}
		transactions = append(transactions, observation.Transactions...)
		cursor = observation.NextCursor
		if cursor == "" {
			if index != len(pages)-1 {
				return incomplete
			}
			return Report{Complete: true, Hypotheses: rules, Transactions: transactions}
		}
		if seen[cursor] && !progress {
			return incomplete
		}
		seen[cursor] = true
	}
	return incomplete
}
