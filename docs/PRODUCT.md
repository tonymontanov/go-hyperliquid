# Product: go-hyperliquid

Low-latency Go SDK for the Hyperliquid exchange (HyperCore L1, fully on-chain order book), built for HFT / market making. Sibling of `go-okx`, `go-bybit`, `go-kucoin`, `go-aster`.

- Module path: `github.com/tonymontanov/go-hyperliquid`
- Status (README): v1.0 Perpetuals (validator-operated perp dex) code complete; order path awaits live testnet confirmation. Spot, HIP-3 builder-deployed perps, HIP-4 outcome markets, TWAP, transfers, sub-accounts and vaults are planned.
- Project notes: [docs/API-NOTES.md](API-NOTES.md), [handoff.md](../handoff.md).
- Project specification: [docs/TS-SINGLE-EXCHANGE-SDK.md](TS-SINGLE-EXCHANGE-SDK.md).

## Who it is for

Go engineers building trading connectors and low-latency services on Hyperliquid; the desk's trading core and sibling tools.

## What it provides

- [Perpetuals](../perpetuals/) section client; [engine](../internal/engine/) coordinating actions, signing, transport and nonce allocation.
- Exact action encoding in [action](../internal/action/) and [signing](../internal/signing/); fixed-point price and size types; precision validation.

## Boundaries

- Single exchange; cross-exchange unification stays with the caller.
- Preserve nonce uniqueness across clients sharing a signer, individual action outcomes and unrecognized payloads.
- Live network access, publication, tagging, committing and pushing require authorization ([SECURITY.md](SECURITY.md)).

## Success

A change preserves exact encoding, key order, omitted fields, vault selection, signing domain, nonce uniqueness, fixed-point precision and individual outcomes, and passes a local contract test.
