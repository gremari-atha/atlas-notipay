# QRIS image fixtures

Synthetic, non-payable payloads; no customer images or provider credentials.
Regenerate from the repository root with:

```sh
go run web/tests/fixtures/qris/generate.go
```

The generator uses the existing Go barcode dependency, independently of the
browser ZXing decoder. The static payload is the literal in
`tests/onboarding_test.go`; its CRC `5A50` and the dynamic fixture's CRC `1AB9`
were calculated with Python `binascii.crc_hqx(..., 0xffff)`.

- `valid.png`, `valid.jpg`: static QRIS, original payload retained byte-for-byte.
- `invalid-crc.png`: readable QR symbol, QRIS CRC replaced with `0000`.
- `dynamic.png`: valid CRC but dynamic `01=12`, not a static configuration.
- `malformed.png`: readable QR symbol containing `not a QRIS payload`.
- `ambiguous.png`: static QRIS and non-QRIS side by side, requiring selection.
- `no-qr.png`: blank image.
- `oversized-dimensions.png`: compressed blank image, 4001 × 4000 (>16 MP).

These fixtures test decoding and local validation, not payment acceptance.
