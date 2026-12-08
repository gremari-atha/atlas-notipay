package providersession

import "errors"

// Only fixed stage/cause names, known provider error enums and HTTP status may
// leave the transport. Never retain provider messages, URLs, bodies or headers.
func SafeFailureDetail(in *FailureDetail) *FailureDetail {
	if in == nil {
		return nil
	}
	out := *in
	switch out.Stage {
	case "verify_otp", "authenticate_otp", "account_identity", "account_sso", "merchant_discovery":
	default:
		return nil
	}
	switch out.Cause {
	case "temporary_failure", "invalid_response", "provider_rejected", "unsafe_redirect", "reauth_required", "captcha_required", "no_merchant":
	default:
		return nil
	}
	out.ProviderCode = knownProviderCode(out.ProviderCode)
	if out.HTTPStatus < 100 || out.HTTPStatus > 599 {
		out.HTTPStatus = 0
	}
	out.Redirect = nil
	if out.Cause == "unsafe_redirect" {
		out.Redirect = safeRedirectFailure(in.Redirect)
	}
	return &out
}

func knownProviderCode(code string) string {
	switch code {
	case "10001", "10002", "48401004", "48401102", "48500102", "200020", "2010000":
		return code
	}
	return ""
}

func FailureDetailOf(err error) *FailureDetail {
	var e *Error
	if errors.As(err, &e) {
		return SafeFailureDetail(e.Detail)
	}
	return nil
}

func failedHTTP(reason string, status int) error {
	return &Error{Reason: reason, Detail: &FailureDetail{HTTPStatus: status}}
}

func failedProvider(reason, code string) error {
	return &Error{Reason: reason, Detail: &FailureDetail{ProviderCode: knownProviderCode(code)}}
}

func failureAtStage(stage string, err error, terminal bool) error {
	code := Code(err)
	d := FailureDetail{Stage: stage, Cause: code}
	var e *Error
	if errors.As(err, &e) && e.Detail != nil {
		d.ProviderCode, d.HTTPStatus = e.Detail.ProviderCode, e.Detail.HTTPStatus
		d.Redirect = e.Detail.Redirect
	}
	if terminal {
		code = "recovery_required"
	}
	return &Error{Reason: code, Detail: SafeFailureDetail(&d)}
}
