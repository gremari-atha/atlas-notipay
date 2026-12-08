package providersession

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGoPayAuthDestinationAllowlistAndResponseBounds(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		_, _ = io.WriteString(w, strings.Repeat("x", (1<<20)+1))
	}))
	defer server.Close()
	b := (HTTP{TestBaseURL: server.URL}).transport()
	for _, endpoint := range []string{
		"http://api.gobiz.co.id/goid/token", "https://api.gobiz.co.id.evil.test/goid/token",
		"https://user:secret@api.gobiz.co.id/goid/token", "https://api.gobiz.co.id:443/goid/token",
		"https://untrusted.example.test/", "https://api.gobiz.co.id/goid/token#secret",
	} {
		if _, err := b.request(context.Background(), "POST", endpoint, nil, nil); Code(err) != "unsafe_redirect" {
			t.Fatal("unsafe auth destination accepted")
		}
	}
	if calls != 0 {
		t.Fatal("rejected destination made HTTP request")
	}
	if _, err := b.request(context.Background(), "POST", goPayAccount+"/goid/token", nil, nil); Code(err) != "temporary_failure" {
		t.Fatal("oversized response accepted")
	}
	if calls != 1 {
		t.Fatal("unexpected HTTP attempts")
	}
}
