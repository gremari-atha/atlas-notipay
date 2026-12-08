package providersession

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestShopeeOwnerDeviceReportWireAndNonPersistence(t *testing.T) {
	report := strings.Repeat("synthetic-device-report", 1000)
	ua := "Mozilla/5.0 owner-fixture-browser"
	sends := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != ua {
			t.Error("owner browser user agent not preserved")
		}
		switch r.URL.Path {
		case "/login":
			fmt.Fprint(w, "ok")
		case "/v2/shpsec/web/report":
			body, _ := io.ReadAll(r.Body)
			if string(body) != report || r.Header.Get("Content-Type") != "text/plain;charset=UTF-8" || r.Header.Get("szdet") == "" {
				t.Error("device report must reach issuer unchanged as text")
			}
			fmt.Fprint(w, `{"code":0,"data":{"riskToken":"synthetic-risk-token"}}`)
		case "/api/v4/account/business/get_otp_settings":
			fmt.Fprint(w, `{"error":0,"data":{"default_channel":3,"available_channel_list":[3]}}`)
		case "/api/v4/account/business/send_otp":
			sends++
			fmt.Fprint(w, `{"error":0,"data":{}}`)
		default:
			fmt.Fprint(w, `{"error":0,"data":{}}`)
		}
	}))
	defer s.Close()
	out, err := (HTTP{TestBaseURL: s.URL}).Start(context.Background(), Input{Provider: "shopeepay", Phone: "081234567890", DeviceReport: report, DeviceReportAt: time.Now().UnixMilli(), DeviceUserAgent: ua})
	if err != nil || out.Stage != "awaiting_challenge" || sends != 1 || out.UserAgent != ua {
		t.Fatalf("owner device path incomplete: stage=%s sends=%d err=%v", out.Stage, sends, err)
	}
	if strings.Contains(Encode(out), report) {
		t.Fatal("raw device report persisted")
	}
}

func TestShopeeRejectsInvalidOwnerDeviceReportBeforeNetwork(t *testing.T) {
	valid := Input{Provider: "shopeepay", Phone: "081234567890", DeviceReport: "synthetic-report", DeviceReportAt: time.Now().UnixMilli(), DeviceUserAgent: "Mozilla/5.0 fixture"}
	for _, name := range []string{"missing-time", "expired", "future", "missing-agent", "header-injection", "oversized-agent", "empty-report", "control-report", "oversized-report", "orphan-metadata"} {
		t.Run(name, func(t *testing.T) {
			in := valid
			switch name {
			case "missing-time":
				in.DeviceReportAt = 0
			case "expired":
				in.DeviceReportAt -= 121000
			case "future":
				in.DeviceReportAt += 16000
			case "missing-agent":
				in.DeviceUserAgent = ""
			case "header-injection":
				in.DeviceUserAgent += "\r\nCookie: secret"
			case "oversized-agent":
				in.DeviceUserAgent = strings.Repeat("x", 513)
			case "empty-report":
				in.DeviceReport = "{}"
			case "control-report":
				in.DeviceReport += "\nsecret"
			case "oversized-report":
				in.DeviceReport = strings.Repeat("x", 256*1024+1)
			case "orphan-metadata":
				in.DeviceReport = ""
			}
			calls := 0
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls++; fmt.Fprint(w, `{"code":0,"data":{}}`) }))
			defer s.Close()
			_, err := (HTTP{TestBaseURL: s.URL}).Start(context.Background(), in)
			if calls != 0 || Code(err) != "device_context_required" {
				t.Fatalf("invalid context reached network: calls=%d code=%s", calls, Code(err))
			}
		})
	}
}
