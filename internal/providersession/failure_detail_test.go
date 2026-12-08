package providersession_test

import (
	"atlas-notipay/internal/providersession"
	"testing"
)

func TestSafeGoPayFailureDetailNeverAcceptsUpstreamText(t *testing.T) {
	for _, d := range []*providersession.FailureDetail{nil, {Stage: "raw URL secret", Cause: "temporary_failure"}, {Stage: "verify_otp", Cause: "raw provider message"}} {
		if providersession.SafeFailureDetail(d) != nil {
			t.Fatal("untrusted diagnosis accepted")
		}
	}
	d := &providersession.FailureDetail{Stage: "merchant_discovery", Cause: "unsafe_redirect", HTTPStatus: 999}
	safe := providersession.SafeFailureDetail(d)
	if safe == nil || safe.HTTPStatus != 0 || d.HTTPStatus != 999 {
		t.Fatal("diagnosis was not sanitized independently")
	}
}
