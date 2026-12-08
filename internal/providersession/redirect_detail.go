package providersession

import "net/url"

func safeRedirectFailure(in *RedirectFailure) *RedirectFailure {
	if in == nil {
		return nil
	}
	switch in.Reason {
	case "invalid_location", "missing_location", "disallowed_origin", "disallowed_route", "fragment", "method", "hop_limit":
	default:
		return nil
	}
	switch in.Host {
	case "partner", "account", "partner_api", "pay", "risk", "gobiz", "other", "unknown":
	default:
		return nil
	}
	switch in.Route {
	case "root", "login", "account_login", "partner_auth", "account_auth", "account_tob_auth", "passport_login", "passport_token", "other", "unknown":
	default:
		return nil
	}
	if in.Hop < 1 || in.Hop > 8 {
		return nil
	}
	out := *in
	return &out
}

func rejectedRedirect(reason string, target *url.URL, status, hop int) error {
	d := &RedirectFailure{Reason: reason, Host: "unknown", Route: "unknown", Hop: hop}
	if target != nil {
		switch target.Host {
		case "partner.shopee.co.id":
			d.Host = "partner"
		case "partner.business.accounts.shopee.co.id":
			d.Host = "account"
		case "api.partner.shopee.co.id":
			d.Host = "partner_api"
		case "shopeepay.shopee.co.id":
			d.Host = "pay"
		case "df.infra.sz.shopee.co.id":
			d.Host = "risk"
		case "api.gobiz.co.id":
			d.Host = "gobiz"
		default:
			d.Host = "other"
		}
		d.Route = "other"
		if d.Host == "partner" || d.Host == "account" {
			switch target.Path {
			case "/":
				d.Route = "root"
			case "/login":
				d.Route = "login"
			case "/account/login":
				d.Route = "account_login"
			case "/login/auth":
				d.Route = "partner_auth"
			case "/account/login/auth":
				d.Route = "account_auth"
			case "/account/login/tob/auth":
				d.Route = "account_tob_auth"
			case "/authenticate/login/":
				d.Route = "passport_login"
			case "/authenticate/login/token/":
				d.Route = "passport_token"
			}
		}
	}
	return &Error{Reason: "unsafe_redirect", Detail: &FailureDetail{HTTPStatus: status, Redirect: d}}
}
