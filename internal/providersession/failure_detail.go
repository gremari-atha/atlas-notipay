package providersession

import "errors"

// Persist fixed stage/cause labels and an HTTP status, never upstream payloads.
func SafeFailureDetail(in *FailureDetail) *FailureDetail {
	if in == nil {
		return nil
	}
	out := *in
	switch out.Stage {
	case "verify_otp", "account_identity", "merchant_discovery":
	default:
		return nil
	}
	switch out.Cause {
	case "temporary_failure", "invalid_response", "provider_rejected", "unsafe_redirect", "reauth_required", "captcha_required", "no_merchant":
	default:
		return nil
	}
	if out.HTTPStatus < 100 || out.HTTPStatus > 599 {
		out.HTTPStatus = 0
	}
	return &out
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
func failureAtStage(stage string, err error, terminal bool) error {
	code := Code(err)
	d := FailureDetail{Stage: stage, Cause: code}
	var e *Error
	if errors.As(err, &e) && e.Detail != nil {
		d.HTTPStatus = e.Detail.HTTPStatus
	}
	if terminal {
		code = "recovery_required"
	}
	return &Error{Reason: code, Detail: SafeFailureDetail(&d)}
}
