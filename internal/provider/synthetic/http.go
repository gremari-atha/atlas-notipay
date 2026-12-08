// Package synthetic is a TEST-ONLY normalized HTTP transport. Only test harness
// binaries import it. It is not a live provider adapter and is never wired into notipay.
package synthetic

import (
	"atlas-notipay/internal/provider"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
)

type HTTP struct {
	Endpoint string
	Client   *http.Client
}

func (h HTTP) Fetch(ctx context.Context, request provider.Request) (provider.Page, provider.Failure) {
	var page provider.Page
	body, err := json.Marshal(request)
	if err != nil {
		return page, provider.Incomplete
	}
	r, err := http.NewRequestWithContext(ctx, "POST", h.Endpoint, bytes.NewReader(body))
	if err != nil {
		return page, provider.Unclassified
	}
	r.Header.Set("Content-Type", "application/json")
	client := h.Client
	if client == nil {
		client = http.DefaultClient
	}
	res, err := client.Do(r)
	if err != nil {
		return page, provider.Temporary
	}
	defer res.Body.Close()
	if res.StatusCode == 401 {
		return page, provider.CredentialRejected
	} // Synthetic fixture contract only.
	if res.StatusCode == 408 || res.StatusCode == 429 || res.StatusCode >= 500 {
		return page, provider.Temporary
	}
	if res.StatusCode != 200 {
		return page, provider.Unclassified
	}
	body, err = io.ReadAll(io.LimitReader(res.Body, (1<<20)+1))
	if err != nil {
		return page, provider.Temporary
	}
	if len(body) > 1<<20 {
		return page, provider.Incomplete
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&page) != nil {
		return provider.Page{}, provider.Incomplete
	}
	var extra any
	if decoder.Decode(&extra) != io.EOF {
		return provider.Page{}, provider.Incomplete
	}
	for _, record := range page.Records {
		if record.Evidence.Kind != "synthetic" {
			return provider.Page{}, provider.Incomplete
		}
	}
	if page.Diagnostic != nil {
		page.Diagnostic.Source = "synthetic"
	}
	return page, ""
}
