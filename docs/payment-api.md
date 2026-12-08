# Payment API and safe retries

The pre-release `/api/v1` transaction contract now uses a flat, Midtrans-style
QRIS representation. It is **not** Midtrans SDK/Snap/notification compatibility:
Atlas retains Bearer keys, its request fields and its own signed webhooks.
Dashboard, public checkout, Merchant and Kredit endpoints retain their projections.

Keep API keys on your server and use HTTPS in production. Send
`Authorization: Bearer <API_KEY>`; cookies, query credentials and user/Admin
session tokens cannot authenticate these integration endpoints. Keys belonging
to one account have the same access. Never log keys or private metadata.

## Create either mode

```http
POST /api/v1/transactions
Authorization: Bearer <API_KEY>
Content-Type: application/json
Idempotency-Key: order-42-attempt-1

{
  "order_id": "order-42-attempt-1",
  "merchant_code": "my-shop",
  "amount": 25100,
  "mode": "payment_page",
  "callback_url": "https://shop.example/return?order=42",
  "reference_id": "order-42",
  "description": "Order 42",
  "metadata": {"internal_order": "42"}
}
```

`amount` is principal in integer IDR, not total. The server allocates the unique
code, caps total at Rp10,000,000 and computes the half-up service fee from
principal and the current tariff. Creation checks sufficient Kredit but does not
hold or deduct it. Both modes use the same atomic operation as the dashboard.

Each creation captures one consistent global configuration version:
`settings_version`, `payment_expiry_seconds`, exact `rate_percent`, and rounded
`fee` join the immutable QRIS/deadline snapshot. Later Admin changes affect only
new payments; identical retries keep the original configuration. Legacy payments
may omit the version/duration fields. See [global settings](global-settings.md).

- `payment_page` requires `callback_url`; redirect the payer to `redirect_url`.
- `qris_payload` does not require a callback. Display `qr_string` yourself
  only while `atlas.status=pending` and before `atlas.expires_at`. Use
  `atlas.expires_at` and `atlas.checking_ends_at` for Atlas deadlines; QRIS cannot
  be revoked at the provider.
- The shared private response includes the saved link and payload in both modes
  for history/dashboard access; neither is regenerated on retry.
- Optional `reference_id`: at most 128 Unicode characters, not unique. Several
  payment attempts may share it. `description`: at most 255 Unicode characters,
  public plain text. Do not put secrets in descriptions or callback URLs.
- Optional `metadata`: a JSON **object**, at most 4096 bytes after compact UTF-8
  JSON encoding (without HTML escaping). Omission is allowed; explicit `null`,
  arrays and strings are rejected. Metadata keys/values cannot contain NUL.
  Metadata is returned in private API reads/events, never the public projection.
- Callback URLs: absolute HTTP/HTTPS, at most 2048 bytes, valid query encoding,
  no credentials, control characters or fragments. Use HTTPS outside local tests.
  Bracketed hosts must be unscoped IPv6; ports must be in 0–65535. Numeric hosts
  must be valid browser IPv4 addresses rather than numeric-looking DNS names.

Creation returns a flat object with HTTP 201/`status_code="201"`; identical retry
returns HTTP 200/`"200"`. This operation code never proves payment. Required
`order_id` is 1–50 ASCII letters/digits or `-_.~`, unique per owner across attempts.
Another key with an already used order ID returns `409 order_id_conflict`.
`reference_id` remains nonunique. Historical records may omit order/provider IDs.

`transaction_id` identifies the payment; `merchant_id` identifies the Atlas Merchant,
not a provider MID. `gross_amount` is the exact **total including unique code**,
e.g. `"25123.00"`; `currency="IDR"`, `payment_type="qris"`. Core timestamps use
`YYYY-MM-DD HH:mm:ss` in WIB. `settlement_time` is durable Atlas confirmation time
from the success event, not provider payout time. `actions` exposes the existing
QR image URL only while still payable. Retained `qr_string` is historical after expiry.

`atlas` contains `status`, `status_version`, `kind`, `merchant_code`, `provider`,
`mode`, integer `principal_amount`, `unique_code`, `service_fee` (Kredit), exact
`rate_percent`, `reference_id`, private metadata and RFC 3339 UTC
`created_at`, `expires_at`, `checking_ends_at`, `server_now`. Snapshot name,
settings version/duration and associated normalized provider evidence may appear.
No provider credentials or callback/contact configuration is serialized here.

| Internal `atlas.status` | `transaction_status` | Meaning |
| --- | --- | --- |
| pending | pending | Display QR only before expiry. |
| verifying | pending | Hide QR, await recognition; no extra payment time. |
| success | settlement | Atlas recognized an on-time payment. |
| expired | expire | Unconfirmed within Atlas's window, not provider cancellation. |

## Idempotency and interrupted responses

1. Generate one nonempty, case-sensitive string key (at most 128 characters)
   **per intended payment attempt**. UUIDs are optional. Persist the key and body
   before sending the request.
2. After a network timeout, lost response or `503`, resend the same key and intent.
   Do not generate another key just because the response was lost.
3. JSON object property order, including nested metadata objects, does not change
   intent. All transaction inputs do: Merchant, amount, mode, callback, reference,
   description, metadata and integration `order_id`. Omitted dashboard mode means `payment_page`.
4. Scope is **account + create_payment**, not API key. Retry with another active
   key of that account after rotation; concurrent retries yield one payment and
   one initial event. The dashboard and integration share the same scope.
5. A bound key with changed intent returns `409 idempotency_conflict`. Retrieve
   the existing result or use a new key for a genuinely new attempt. Bindings last
    as long as their payment records.
   A historical bound intent without `order_id` may be retried unchanged; missing
   `order_id` never permits a new integration payment or silently backfills an order.
6. Validation/business failure before creation, or a database rollback, does not
   consume the key. Correct the request and retry. A committed payment is returned
   even if balance, tariff, Merchant readiness or payment block later changes.
   Authentication, current key revocation, ownership and account freeze still apply.

Retry responses have the **latest** stored status/version and the **original**
amount, fee, payload, metadata and deadlines, including after expiry. They never
start a fresh payment window. A reused reference is not an idempotency mechanism.

## Read status and return to your application

`GET /api/v1/transactions/{id}` with the Bearer key returns the current owned
payment without contacting a provider. Missing and foreign IDs both return `404`.
`GET /api/v1/orders/{order_id}/status` returns the same projection by exact owned
order ID. List, detail and identical retries use the same confirmation timestamp.
Stop displaying a copied QRIS at expiry even if the last received status was
pending. `verifying` is extra checking for on-time payments, not extra time to pay.

Hosted checkout displays `success` or `expired` for five seconds, then navigates
to the saved callback. A **Kembali sekarang** link allows immediate return.
Pending/verifying never redirects; without callback the final result stays visible.
Atlas preserves existing query parameters and replaces `transaction_id` and
`status` with the payment ID and final status using URL encoding. No reference,
metadata, API key or provider credentials are appended. Use `Referrer-Policy:
no-referrer` when displaying private callback destinations.

**Callback query parameters are display hints, not payment evidence.** A browser
can edit them. Before fulfilling an order, your server must authenticate a status
read (or validate the signed webhook when delivery is available) and check the
owned transaction, amount/reference and final status. `expired` means unconfirmed
within Atlas's window, not proof that money did not reach the recipient.

## Search payment history

```http
GET /api/v1/transactions?merchant_code=my-shop&reference_id=order-42&status=expired&limit=25
Authorization: Bearer <API_KEY>
```

Response: `200 {"status_code":"200","status_message":"Success, transactions are found","items":[...],"next_cursor":"..."}`.
Each item is the flat representation above.
All nonempty filters combine with AND: `kind`, `merchant_code`, `status`, `id`,
`reference_id`, `created_from` (inclusive) and `created_before` (exclusive).
Times filter **creation**, accept RFC 3339 with a timezone, and must form a
nonempty interval. URL-encode references/timestamps. References match exactly,
are case-sensitive and may return several payment attempts.

`kind=payment` selects customer payments; `kind=credit_purchase` selects Kredit
purchases. Omit it to include both. `status=active` includes both `pending` and
`verifying`; it is a read filter, not a new stored payment status. Dashboard
summary links use `kind=payment&status=active` or `kind=payment&status=success`
so their results reconcile without counting purchases as customer revenue.

`limit` defaults to 50, allowed 1–100. Items sort by `(created_at,id)` descending.
Send the returned `next_cursor` unchanged with the same filters for continuation;
stop when it is empty. Limit may change. Cursor remains valid after restart or
status changes. Newer inserts do not shift the next page; this is not a frozen
status snapshot. Start again without cursor to see new activity. Unknown/repeated
parameters, invalid ranges/limits, malformed cursors, filter changes and cursors
whose anchor is absent or belongs to another account return `400 validation_error`.

Dashboard uses the same domain but retains its `data`/internal field projection at `GET /api/v1/dashboard/transactions`
with its user session. Payment block, insufficient Kredit and archived Merchant
do not prevent history access; account freeze and authentication still apply.
No history/detail read contacts the provider. Detail includes associated normalized
provider evidence when present, never provider credentials or full raw responses.
Missing evidence is distinct from a `503` read failure. Link/payload copying uses
the original snapshot, even after expiry, and never creates another payment or
extends its deadline. Private references, metadata and evidence stay out of public
checkout.

## Business errors

Transaction/order errors use `{"status_code":"409","status_message":"…","error_messages":["…"],"request_id":"…","atlas":{"error_code":"insufficient_credit","fields":null}}`; the identifier
matches `X-Request-ID`. All responses are `Cache-Control: no-store`.

| HTTP | Codes / handling |
| --- | --- |
| 400 | `validation_error`: correct the input; no key binding |
| 401 | `unauthenticated`: invalid/revoked/wrong-type key; `WWW-Authenticate: Bearer` |
| 403 | `account_frozen`, `email_unverified`, `onboarding_incomplete`, `payments_blocked` |
| 404 | `not_found`: missing/foreign Merchant or payment |
| 409 | `insufficient_credit`, `merchant_not_ready`, `amount_unavailable`, `idempotency_conflict` |
| 503 | `database_unavailable`: retry the same intent and key |

Integration creation does not require a browser `Origin` header. Dashboard
mutations still require the configured Origin and session; API keys do not bypass
those credential boundaries. No browser CORS access is enabled.
