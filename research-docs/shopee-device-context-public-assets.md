# Shopee device context: public asset inspection

Accessed: **2026-12-05 UTC** (inspection completed around 08:41 UTC).

## Conclusion

The official public login application contains a browser security-SDK initialization path and device-fingerprint/token plumbing. **This inspection did not establish an official, legitimate HTTP-only mechanism for generating a fresh per-device report.** Public availability of JavaScript is not a supported server-side integration contract or authorization to reproduce its telemetry. No production-readiness claim follows from these findings.

Under the present constraints, replacing Atlas's empty report with a valid automatically acquired report is **not demonstrated to be feasible**. Do not fabricate telemetry, reuse a shared fingerprint, or label an empty-report token as successful device-context acquisition. A provider-supported server integration would need confirmation from Shopee; a real owner-device integration would require a separately authorized design and may conflict with the strict HTTP-only requirement.

## Scope and method

Only eight public HTTPS GET requests were made, with explicit URL-by-URL redirect inspection, no cookie jar, no credentials, and bounded response size/time. Downloaded files were read as text, never executed. No login/OTP, risk-report/telemetry submission, browser automation, provider-session operation, or payment operation occurred. Local artifacts are under `/tmp/opencode/shopee-public-research/`; response headers are intentionally not reproduced because they may contain cookies.

## Primary-source evidence

Source labels below refer to the exact URLs in the network ledger.

1. **Official entry-point chain:** S1 redirects to S2, then S3, then S4. S4 returns the public Shopee Partner login HTML, identifying application version `tob-v0.173.0` and referencing the three public script URLs S5–S7. The CDN is treated as first-party here because the official login document directly supplies these URLs, not because of an independently verified ownership claim.
2. **Security wrapper initialization (S7):** the application obtains `initSecuritySdk`, `get`, and `post` from its security wrapper with configuration including `locale`, `isLiveEnv`, `grayUserId`, `headers`, and `allowShortDfp:!1`. Static request plumbing defaults `deviceFingerPrint.shouldWaitForDfpInit` to true when that configuration is present. These are observed internal integration options, **not documented public SDK guarantees**.
3. **Underlying SDK initialization (S5):** the wrapper loads chunk/module `1379`/`21379` via `Promise.all([r.e(4121),r.e(1379)]).then(r.bind(r,21379))`. S7's chunk filename mapping resolves chunk 1379 to S8. Chunk 4121 has no entry in the inspected filename hash mapping; no URL was guessed or requested for it.
4. **Relevant narrow static calls (S5):** `setSdkConfig` receives optional `region`/`env`, followed by `initSdk(ue.Dfp)`; the enum sets `Dfp=1`. Other wrapper paths call `getDegradedData()` and `getLongToken()`. The former rejects a non-string or non-ASCII return value; the latter returns a string or an empty string on failure. These names alone do not establish token validity or OTP delivery.
5. **Request construction (S5, S7):** S5 uses public string constants `device_sz_fingerprint`, `sz-token`, `af-ac-enc-sz-token`, and `x-sz-sdk-version`. It supports `deviceFingerPrint` options including `customDfp`, `useHeader`, `dataFormatter`, and `shouldWaitForDfpInit`; a POST wrapper merges formatted device data into the request body unless using the header/form-data path. S7 contains the narrow formatter `dataFormatter:e=>({security_device_fingerprint:e})` on third-party account-binding calls. This is evidence of field mapping, not evidence that every login operation has the same contract.
6. **Browser/native dependencies (S5, S7, S8):** S5 checks for a browser environment and contains event-collection paths using `document.addEventListener`, `performance.now()`, and `navigator.maxTouchPoints`; it also has fetch/XHR hooks. S7 exposes native bridge commands named `getDeviceFingerprint` and `getRiskToken`, with timeout/error handling. S8 contains heavily obfuscated SDK code and explicit bindings to `window`, `navigator`, `document`, `sessionStorage`, `localStorage`, and `location`. This supports a browser/native-client implementation, not an HTTP-only report generator.

### What remains unknown

- The actual report serialization, cryptographic envelope, server validation, device ownership/binding, report freshness, and minimum accepted telemetry were not established.
- The literal risk report URL and a clear report-body schema were not found in the inspected text. SDK obfuscation means string-search absence is not proof of absence.
- No official public documentation for a server-side device-report generator, supported non-browser SDK, or third-party origin integration was encountered in this bounded asset chain. This is not an exhaustive search of all Shopee documentation.
- No SDK was run; no token was obtained; no request was tested against the risk issuer. Nothing here verifies token segment lengths, acceptance, or OTP behavior.
- `customDfp` is observed request injection plumbing, **not evidence that the SDK can legitimately synthesize a device fingerprint without its device environment**. Native bridge methods require the hosting application and are not HTTP endpoints.

## Atlas and secondary-source comparison

Local `internal/providersession/http.go` declares the risk issuer as `https://df.infra.sz.shopee.co.id/v2/shpsec/web/report`; **that URL was not accessed**. The existing empty-report behavior and degraded-token guard described in the task do not constitute automatic legitimate acquisition. This note changes no production code.

Pinned local secondary source `/tmp/opencode/merchantid-reference/docs/shopee/device-risk.mdx` says `deviceReport` should come from the owner's real browser, warns against its captured shared blob, and claims empty telemetry produces a degraded token with blocked OTP delivery. Those assertions are **secondary observations, not an official Shopee contract**; the network inspection did not validate them. In particular, S5's `getDegradedData()` method must not be assumed equivalent to MerchantID's particular degraded-token classification.

[ADR 0002](../docs/adr/0002-integrasi-qris-dan-sesi-multiprovider.md) requires HTTP-only login/recovery and prohibits browser automation/shared fingerprints. The inspected official path does not resolve that constraint. Any proposal relying on a real browser SDK needs explicit architectural discussion rather than silently claiming ADR compliance.

## Exact network ledger

All requests below used GET. No other network endpoint was accessed during this research. Query strings are public redirect parameters, not captured authentication material.

- **S1** `https://partner.shopee.co.id/` — HTTP 302, empty body.
- **S2** `https://partner.shopee.co.id/login` — HTTP 302, empty body.
- **S3** `https://partner.shopee.co.id/account/login?lang=id&client_id=1&next=https%3A%2F%2Fpartner.shopee.co.id%2Flogin%2Fauth&should_hide_back=true&state=https%3A%2F%2Fpartner.shopee.co.id` — HTTP 302, empty body.
- **S4** `https://partner.business.accounts.shopee.co.id/authenticate/login/?lang=id&should_hide_back=true&state=https%3A%2F%2Fpartner.shopee.co.id%2F%3Fbusiness_next%3Dhttps%253A%252F%252Fpartner.shopee.co.id%252Flogin%252Fauth%26business_state%3Dhttps%253A%252F%252Fpartner.shopee.co.id%26business_client_id%3D1&client_id=5&next=https%3A%2F%2Fpartner.shopee.co.id%2Faccount%2Flogin%2Fauth` — HTTP 200.
- **S5** `https://deo.shopeemobile.com/shopee/shopee-usertob-live-sg/shopee-partner/assets/sfu.d48bcd7504b399c6a74d.modern.js`
- **S6** `https://deo.shopeemobile.com/shopee/shopee-usertob-live-sg/shopee-partner/assets/vendor.161835672e42d8719850.modern.js`
- **S7** `https://deo.shopeemobile.com/shopee/shopee-usertob-live-sg/shopee-partner/assets/bundle.b1aaf664cd34da165ce3.modern.js`
- **S8** `https://deo.shopeemobile.com/shopee/shopee-usertob-live-sg/shopee-partner/assets/1379.d1cf1de602a2de816545.modern.js`

### SHA-256 of downloaded response bodies

| Source | Local file | SHA-256 |
| --- | --- | --- |
| S1–S3 | `partner.html`, `login.html`, `account.html` (empty) | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` |
| S4 | `passport.html` | `3709ff49f53bb2b403129f9103e038a146c8d1eda11db07d76928a58116b512d` |
| S5 | `sfu.js` | `21b2ac4e8c48f0dc0f53398de00ef8ff5168995b75b106a2f5e48892f2c29243` |
| S6 | `vendor.js` | `4a53817806448a6b0368cb68518875edc12a3034995afa4b07e02ed1c8ab25df` |
| S7 | `bundle.js` | `332565673552779d8a6da60d4bbfbdf64db314dfc3320a8d1c510b43c5c53f35` |
| S8 | `1379.js` | `b6138066ceeb3db73ad73044b83dde0c129d60ac1f3fb27ddd472034d6ed73e6` |

Hashes identify this observation only; public deployments can change. Source maps and additional chunks were not requested.
